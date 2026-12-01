// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

//! Verba: High-precision, zero-parser localization runtime for sMO binaries.
//!
//! Words, everywhere.

pub mod cldr;
pub mod xxhash;

use std::borrow::Cow;
use std::collections::HashMap;
use std::fmt;
use std::fs;
use std::path::Path;

use cldr::{evaluate_category, CLDROperands};
use xxhash::hash_key;

pub const SMO_MAGIC: &[u8; 4] = b"VERB";

pub const ENTRY_TYPE_STATIC: u8 = 0x00;
pub const ENTRY_TYPE_PARAMETERIZED: u8 = 0x01;
pub const ENTRY_TYPE_DYNAMIC: u8 = 0x02;

pub const FLAG_LITTLE_ENDIAN: u16 = 0x0001;
pub const FLAG_COMPRESSED: u16 = 0x0002;
pub const FLAG_BIDI_AUTO: u16 = 0x0004;

pub const BIDI_FSI: &str = "\u{2068}"; // U+2068 First Strong Isolate
pub const BIDI_PDI: &str = "\u{2069}"; // U+2069 Pop Directional Isolate

const RTL_LANGUAGES: &[&str] = &["ar", "he", "fa", "ur", "yi", "ps", "sd", "ug"];

fn is_rtl_locale(locale: &str) -> bool {
    let norm = locale.trim().to_lowercase().replace('-', "_");
    let lang = norm.split('_').next().unwrap_or("");
    RTL_LANGUAGES.contains(&lang)
}

#[derive(Debug)]
pub enum VerbaError {
    InvalidHeader,
    UnsupportedVersion(u16),
    UnalignedTable(&'static str, u64),
    CorruptedBinary(&'static str),
    NoLocales,
    Io(std::io::Error),
}

impl fmt::Display for VerbaError {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result {
        match self {
            VerbaError::InvalidHeader => write!(f, "invalid sMO header magic"),
            VerbaError::UnsupportedVersion(v) => {
                write!(f, "unsupported sMO version: expected 1, got {v}")
            }
            VerbaError::UnalignedTable(name, off) => {
                write!(f, "sub-table {name} offset {off} violates 8-byte alignment")
            }
            VerbaError::CorruptedBinary(msg) => write!(f, "sMO binary corrupted: {msg}"),
            VerbaError::NoLocales => write!(f, "sMO binary contains no locales"),
            VerbaError::Io(e) => write!(f, "IO error: {e}"),
        }
    }
}

impl std::error::Error for VerbaError {}

impl From<std::io::Error> for VerbaError {
    fn from(e: std::io::Error) -> Self {
        VerbaError::Io(e)
    }
}

#[derive(Debug, Clone)]
pub struct LocaleEntry {
    pub id: String,
    pub fallback_idx: u16,
    pub message_count: u32,
    pub index_table_offset: u64,
    pub is_rtl: bool,
}

/// Zero-copy catalog referencing borrowed binary bytes.
#[derive(Debug, Clone)]
pub struct Catalog<'a> {
    data: &'a [u8],
    flags: u16,
    cldr_table_offset: u64,
    cldr_table_size: usize,
    locales: Vec<LocaleEntry>,
}

/// Arguments map for dynamic message interpolation.
pub type Args = HashMap<String, String>;

impl<'a> Catalog<'a> {
    /// Parses and validates an sMO binary buffer without heap copying.
    pub fn from_bytes(data: &'a [u8]) -> Result<Self, VerbaError> {
        let file_size = data.len();
        if file_size < 32 {
            return Err(VerbaError::CorruptedBinary("binary too short for header"));
        }

        // 1. Primary Header Validation
        if &data[0..4] != SMO_MAGIC {
            return Err(VerbaError::InvalidHeader);
        }

        let version = u16::from_le_bytes(data[4..6].try_into().unwrap());
        if version != 1 {
            return Err(VerbaError::UnsupportedVersion(version));
        }

        let flags = u16::from_le_bytes(data[6..8].try_into().unwrap());
        let locale_count = u16::from_le_bytes(data[8..10].try_into().unwrap());
        if locale_count == 0 {
            return Err(VerbaError::NoLocales);
        }

        let header_size = u32::from_le_bytes(data[12..16].try_into().unwrap());
        if header_size != 32 {
            return Err(VerbaError::CorruptedBinary("header size must be 32"));
        }

        let cldr_offset = u64::from_le_bytes(data[16..24].try_into().unwrap());
        if cldr_offset % 8 != 0 || cldr_offset > file_size as u64 {
            return Err(VerbaError::UnalignedTable("CLDR table", cldr_offset));
        }

        let locale_dir_offset = u64::from_le_bytes(data[24..32].try_into().unwrap());
        if locale_dir_offset % 8 != 0 || locale_dir_offset > file_size as u64 {
            return Err(VerbaError::UnalignedTable(
                "locale directory",
                locale_dir_offset,
            ));
        }

        let cldr_size = if locale_dir_offset >= cldr_offset {
            (locale_dir_offset - cldr_offset) as usize
        } else {
            0
        };

        // 2. Locale Directory Validation
        let loc_entry_size = 24u64;
        let loc_dir_size = (locale_count as u64) * loc_entry_size;
        if locale_dir_offset
            .checked_add(loc_dir_size)
            .map_or(true, |end| end > file_size as u64)
        {
            return Err(VerbaError::CorruptedBinary(
                "locale directory out of bounds",
            ));
        }

        let mut locales = Vec::with_capacity(locale_count as usize);

        for i in 0..locale_count as usize {
            let pos = locale_dir_offset as usize + i * (loc_entry_size as usize);
            let raw_id = &data[pos..pos + 8];
            let id = String::from_utf8_lossy(raw_id)
                .trim_end_matches('\0')
                .to_string();

            let fallback_idx = u16::from_le_bytes(data[pos + 8..pos + 10].try_into().unwrap());
            let message_count = u32::from_le_bytes(data[pos + 10..pos + 14].try_into().unwrap());
            let index_table_offset =
                u64::from_le_bytes(data[pos + 16..pos + 24].try_into().unwrap());

            if index_table_offset % 8 != 0 || index_table_offset > file_size as u64 {
                return Err(VerbaError::UnalignedTable(
                    "index table",
                    index_table_offset,
                ));
            }

            let index_table_size = (message_count as u64) * 16;
            if index_table_offset
                .checked_add(index_table_size)
                .map_or(true, |end| end > file_size as u64)
            {
                return Err(VerbaError::CorruptedBinary("index table out of bounds"));
            }

            // Verify alignment and bounds of all entries in index table
            for m in 0..message_count as usize {
                let msg_pos = index_table_offset as usize + m * 16;
                let entry_offset =
                    u32::from_le_bytes(data[msg_pos + 8..msg_pos + 12].try_into().unwrap());
                if entry_offset % 8 != 0 || (entry_offset as usize) > file_size {
                    return Err(VerbaError::UnalignedTable(
                        "entry descriptor",
                        entry_offset as u64,
                    ));
                }
                let entry_type = data[msg_pos + 12];
                let min_size = match entry_type {
                    ENTRY_TYPE_STATIC => 7usize,
                    ENTRY_TYPE_PARAMETERIZED => 2usize,
                    ENTRY_TYPE_DYNAMIC => 12usize,
                    _ => {
                        return Err(VerbaError::CorruptedBinary("unknown entry type"));
                    }
                };
                if (entry_offset as usize)
                    .checked_add(min_size)
                    .map_or(true, |end| end > file_size)
                {
                    return Err(VerbaError::CorruptedBinary("entry offset out of bounds"));
                }
            }

            let is_rtl = is_rtl_locale(&id);
            locales.push(LocaleEntry {
                id,
                fallback_idx,
                message_count,
                index_table_offset,
                is_rtl,
            });
        }

        Ok(Self {
            data,
            flags,
            cldr_table_offset: cldr_offset,
            cldr_table_size: cldr_size,
            locales,
        })
    }

    /// Looks up a static string with zero allocations.
    /// Returns borrowed slice directly from binary data.
    pub fn lookup(&self, context: Option<&str>, msgid: &str) -> Option<&'a str> {
        if self.locales.is_empty() {
            return None;
        }
        let target_hash = hash_key(context, msgid);
        let mut current_idx = 0usize;
        let mut found = None;

        for _ in 0..self.locales.len() {
            if current_idx >= self.locales.len() {
                break;
            }
            let loc = &self.locales[current_idx];
            if let Some((entry_offset, entry_type)) = self.binary_search_entry(loc, target_hash) {
                found = Some((entry_offset, entry_type));
                break;
            }
            let next_idx = loc.fallback_idx as usize;
            if loc.fallback_idx == 0xFFFF || next_idx >= self.locales.len() || next_idx == current_idx {
                break;
            }
            current_idx = next_idx;
        }

        let (entry_offset, entry_type) = found?;

        if entry_type != ENTRY_TYPE_STATIC {
            return None;
        }

        if entry_offset
            .checked_add(7)
            .map_or(true, |end| end > self.data.len())
        {
            return None;
        }

        let str_offset = u16::from_le_bytes(
            self.data[entry_offset + 3..entry_offset + 5]
                .try_into()
                .unwrap(),
        ) as usize;
        let str_len = u16::from_le_bytes(
            self.data[entry_offset + 5..entry_offset + 7]
                .try_into()
                .unwrap(),
        ) as usize;

        if str_offset + str_len <= self.data.len() {
            std::str::from_utf8(&self.data[str_offset..str_offset + str_len]).ok()
        } else {
            None
        }
    }

    /// Resolves and interpolates a message string from the catalog.
    pub fn resolve(
        &self,
        msgid: &'a str,
        context: Option<&str>,
        args: Option<&Args>,
    ) -> Cow<'a, str> {
        let empty_map = HashMap::new();
        let args_map = args.unwrap_or(&empty_map);

        if self.locales.is_empty() {
            return Cow::Borrowed(msgid);
        }

        let target_hash = hash_key(context, msgid);
        let mut current_idx = 0usize;
        let mut found = None;

        for _ in 0..self.locales.len() {
            if current_idx >= self.locales.len() {
                break;
            }
            let cand = &self.locales[current_idx];
            if let Some((entry_offset, entry_type)) = self.binary_search_entry(cand, target_hash) {
                found = Some((cand, entry_offset, entry_type));
                break;
            }
            let next_idx = cand.fallback_idx as usize;
            if cand.fallback_idx == 0xFFFF
                || next_idx >= self.locales.len()
                || next_idx == current_idx
            {
                break;
            }
            current_idx = next_idx;
        }

        let Some((loc, entry_offset, entry_type)) = found else {
            return Cow::Borrowed(msgid);
        };

        let is_rtl = loc.is_rtl || (self.flags & FLAG_BIDI_AUTO != 0);

        match entry_type {
            ENTRY_TYPE_STATIC => {
                if entry_offset
                    .checked_add(7)
                    .map_or(true, |end| end > self.data.len())
                {
                    return Cow::Borrowed(msgid);
                }
                let str_offset = u16::from_le_bytes(
                    self.data[entry_offset + 3..entry_offset + 5]
                        .try_into()
                        .unwrap(),
                ) as usize;
                let str_len = u16::from_le_bytes(
                    self.data[entry_offset + 5..entry_offset + 7]
                        .try_into()
                        .unwrap(),
                ) as usize;
                if str_offset + str_len <= self.data.len() {
                    if let Ok(s) = std::str::from_utf8(&self.data[str_offset..str_offset + str_len])
                    {
                        return Cow::Borrowed(s);
                    }
                }
                Cow::Borrowed(msgid)
            }
            ENTRY_TYPE_PARAMETERIZED => {
                Cow::Owned(self.interpolate_variant(entry_offset, args_map, is_rtl))
            }
            ENTRY_TYPE_DYNAMIC => {
                let num_str = args_map
                    .get("count")
                    .or_else(|| args_map.get("n"))
                    .or_else(|| args_map.get("num"))
                    .or_else(|| args_map.get("0"))
                    .or_else(|| {
                        if args_map.len() == 1 {
                            args_map.values().next()
                        } else {
                            None
                        }
                    });

                let ops = num_str
                    .and_then(|s| CLDROperands::parse_str(s))
                    .unwrap_or_default();
                let cldr_data = &self.data[self.cldr_table_offset as usize
                    ..self.cldr_table_offset as usize + self.cldr_table_size];
                let cat = evaluate_category(&loc.id, cldr_data, &ops);

                let cat_idx = cat as usize;
                let jump_slot = entry_offset
                    .checked_add(cat_idx * 2)
                    .filter(|&slot| slot.checked_add(2).map_or(false, |end| end <= self.data.len()));
                if let Some(jump_slot) = jump_slot {
                    let var_offset =
                        u16::from_le_bytes(self.data[jump_slot..jump_slot + 2].try_into().unwrap())
                            as usize;
                    Cow::Owned(self.interpolate_variant(var_offset, args_map, is_rtl))
                } else {
                    Cow::Borrowed(msgid)
                }
            }
            _ => Cow::Borrowed(msgid),
        }
    }

    /// Resolves with string arguments formatted like `"count=5,name=Alice"`.
    pub fn resolve_str(
        &self,
        msgid: &'a str,
        context: Option<&str>,
        args_str: Option<&str>,
    ) -> Cow<'a, str> {
        let args = args_str.map(parse_args_string);
        self.resolve(msgid, context, args.as_ref())
    }

    fn binary_search_entry(&self, loc: &LocaleEntry, target_hash: u64) -> Option<(usize, u8)> {
        let mut low = 0isize;
        let mut high = (loc.message_count as isize) - 1;

        while low <= high {
            let mid = low + (high - low) / 2;
            let pos = loc.index_table_offset as usize + (mid as usize) * 16;
            let entry_hash = u64::from_le_bytes(self.data[pos..pos + 8].try_into().unwrap());

            if entry_hash == target_hash {
                let entry_offset =
                    u32::from_le_bytes(self.data[pos + 8..pos + 12].try_into().unwrap()) as usize;
                let entry_type = self.data[pos + 12];
                return Some((entry_offset, entry_type));
            }
            if entry_hash < target_hash {
                low = mid + 1;
            } else {
                high = mid - 1;
            }
        }

        None
    }

    fn interpolate_variant(&self, var_offset: usize, args: &Args, is_rtl: bool) -> String {
        if var_offset
            .checked_add(2)
            .map_or(true, |end| end > self.data.len())
        {
            return String::new();
        }

        let segment_count =
            u16::from_le_bytes(self.data[var_offset..var_offset + 2].try_into().unwrap()) as usize;
        let mut pos = var_offset + 2;
        let mut out = String::new();

        for _ in 0..segment_count {
            if pos.checked_add(5).map_or(true, |end| end > self.data.len()) {
                break;
            }
            let seg_type = self.data[pos];
            let str_offset = u16::from_le_bytes(self.data[pos + 1..pos + 3].try_into().unwrap());
            let str_len =
                u16::from_le_bytes(self.data[pos + 3..pos + 5].try_into().unwrap()) as usize;
            pos += 5;

            match seg_type {
                0x00 => {
                    let start = str_offset as usize;
                    let end = start + str_len;
                    if end <= self.data.len() {
                        if let Ok(s) = std::str::from_utf8(&self.data[start..end]) {
                            out.push_str(s);
                        }
                    }
                }
                0x01 | 0x02 => {
                    let val = resolve_variable(str_offset, args);
                    let param_str = val.unwrap_or_else(|| format!("{{{str_offset}}}"));
                    if is_rtl {
                        out.push_str(BIDI_FSI);
                        out.push_str(&param_str);
                        out.push_str(BIDI_PDI);
                    } else {
                        out.push_str(&param_str);
                    }
                }
                _ => {}
            }
        }

        out
    }
}

fn resolve_variable(var_idx: u16, args: &Args) -> Option<String> {
    if args.is_empty() {
        return None;
    }

    let idx_str = var_idx.to_string();
    if let Some(v) = args.get(&idx_str) {
        return Some(v.clone());
    }

    let dollar_str = format!("${idx_str}");
    if let Some(v) = args.get(&dollar_str) {
        return Some(v.clone());
    }

    if args.len() == 1 && var_idx == 0 {
        return args.values().next().cloned();
    }

    if var_idx == 0 {
        if let Some(v) = args.get("count") {
            return Some(v.clone());
        }
        if let Some(v) = args.get("n") {
            return Some(v.clone());
        }
        if let Some(v) = args.get("name") {
            return Some(v.clone());
        }
    }

    let mut keys: Vec<&String> = args.keys().collect();
    keys.sort();

    if (var_idx as usize) < keys.len() {
        return args.get(keys[var_idx as usize]).cloned();
    }

    None
}

fn parse_args_string(s: &str) -> Args {
    let mut map = HashMap::new();
    for item in s.split(&[',', ';'][..]) {
        let item = item.trim();
        if item.is_empty() {
            continue;
        }
        if let Some((k, v)) = item.split_once('=') {
            map.insert(k.trim().to_string(), v.trim().to_string());
        } else if item.parse::<f64>().is_ok() {
            map.insert("count".to_string(), item.to_string());
        } else {
            map.insert("0".to_string(), item.to_string());
        }
    }
    map
}

/// Owned catalog holding memory for an sMO binary.
pub struct OwnedCatalog {
    bytes: Vec<u8>,
}

impl OwnedCatalog {
    pub fn from_file(path: impl AsRef<Path>) -> Result<Self, VerbaError> {
        let bytes = fs::read(path)?;
        // Validate header
        Catalog::from_bytes(&bytes)?;
        Ok(Self { bytes })
    }

    pub fn catalog(&self) -> Catalog<'_> {
        Catalog::from_bytes(&self.bytes).expect("already validated")
    }
}
