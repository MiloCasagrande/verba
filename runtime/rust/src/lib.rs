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

use cldr::{evaluate_category, CLDROperands, Category};
use xxhash::hash_key;

pub const SMO_MAGIC: &[u8; 4] = b"VERB";
pub const SMO_VERSION: u16 = 2;

const HEADER_SIZE: usize = 32;
const LOCALE_ENTRY_SIZE: usize = 40;
const LOCALE_ID_SIZE: usize = 16;
const INDEX_ENTRY_SIZE: usize = 16;
const VARIANT_HEADER_SIZE: usize = 4;
const SEGMENT_SIZE: usize = 12;
const MATRIX_HEADER_SIZE: usize = 40;
const EXACT_ENTRY_SIZE: usize = 16;
const NO_FALLBACK: u16 = 0xFFFF;

const SEG_LITERAL: u8 = 0x00;
const SEG_VARIABLE: u8 = 0x01;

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
    pub plural_offset: u32,
    pub plural_size: u32,
    pub is_rtl: bool,
}

/// Zero-copy catalog referencing borrowed binary bytes.
#[derive(Debug, Clone)]
pub struct Catalog<'a> {
    data: &'a [u8],
    flags: u16,
    locales: Vec<LocaleEntry>,
}

fn read_u16(data: &[u8], pos: usize) -> u16 {
    u16::from_le_bytes([data[pos], data[pos + 1]])
}

fn read_u32(data: &[u8], pos: usize) -> u32 {
    u32::from_le_bytes(data[pos..pos + 4].try_into().unwrap())
}

fn read_u64(data: &[u8], pos: usize) -> u64 {
    u64::from_le_bytes(data[pos..pos + 8].try_into().unwrap())
}

/// Whether `[offset, offset + len)` lies within a buffer of `size` bytes.
fn in_bounds(offset: u64, len: u64, size: usize) -> bool {
    offset.checked_add(len).map_or(false, |end| end <= size as u64)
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

        let version = read_u16(data, 4);
        if version != SMO_VERSION {
            return Err(VerbaError::UnsupportedVersion(version));
        }

        let flags = read_u16(data, 6);
        let locale_count = read_u16(data, 8) as usize;
        if locale_count == 0 {
            return Err(VerbaError::NoLocales);
        }

        if read_u32(data, 12) as usize != HEADER_SIZE {
            return Err(VerbaError::CorruptedBinary("header size must be 32"));
        }

        let plural_section = read_u64(data, 16);
        if plural_section % 8 != 0 || plural_section > file_size as u64 {
            return Err(VerbaError::UnalignedTable("plural table", plural_section));
        }

        let locale_dir_offset = read_u64(data, 24);
        if locale_dir_offset % 8 != 0 || locale_dir_offset > file_size as u64 {
            return Err(VerbaError::UnalignedTable("locale directory", locale_dir_offset));
        }
        if !in_bounds(locale_dir_offset, (locale_count * LOCALE_ENTRY_SIZE) as u64, file_size) {
            return Err(VerbaError::CorruptedBinary("locale directory out of bounds"));
        }

        let mut locales = Vec::with_capacity(locale_count);

        for i in 0..locale_count {
            let pos = locale_dir_offset as usize + i * LOCALE_ENTRY_SIZE;
            let id = String::from_utf8_lossy(&data[pos..pos + LOCALE_ID_SIZE])
                .trim_end_matches('\0')
                .to_string();
            let loc = LocaleEntry {
                is_rtl: is_rtl_locale(&id),
                id,
                fallback_idx: read_u16(data, pos + 16),
                message_count: read_u32(data, pos + 20),
                index_table_offset: read_u64(data, pos + 24),
                plural_offset: read_u32(data, pos + 32),
                plural_size: read_u32(data, pos + 36),
            };

            if loc.index_table_offset % 8 != 0 {
                return Err(VerbaError::UnalignedTable("index table", loc.index_table_offset));
            }
            let index_size = loc.message_count as u64 * INDEX_ENTRY_SIZE as u64;
            if !in_bounds(loc.index_table_offset, index_size, file_size) {
                return Err(VerbaError::CorruptedBinary("index table out of bounds"));
            }
            if loc.plural_offset % 8 != 0
                || loc.plural_size as usize % cldr::INSTRUCTION_SIZE != 0
                || !in_bounds(loc.plural_offset as u64, loc.plural_size as u64, file_size)
            {
                return Err(VerbaError::CorruptedBinary("plural table out of bounds"));
            }

            // Verify alignment, type, and minimum size of every indexed entry
            for m in 0..loc.message_count as usize {
                let msg_pos = loc.index_table_offset as usize + m * INDEX_ENTRY_SIZE;
                let entry_offset = read_u32(data, msg_pos + 8) as u64;
                if entry_offset % 8 != 0 {
                    return Err(VerbaError::UnalignedTable("entry descriptor", entry_offset));
                }
                let min_size = match data[msg_pos + 12] {
                    ENTRY_TYPE_STATIC | ENTRY_TYPE_PARAMETERIZED => VARIANT_HEADER_SIZE,
                    ENTRY_TYPE_DYNAMIC => MATRIX_HEADER_SIZE,
                    _ => return Err(VerbaError::CorruptedBinary("unknown entry type")),
                };
                if !in_bounds(entry_offset, min_size as u64, file_size) {
                    return Err(VerbaError::CorruptedBinary("entry offset out of bounds"));
                }
            }

            locales.push(loc);
        }

        Ok(Self {
            data,
            flags,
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
            if loc.fallback_idx == NO_FALLBACK || next_idx >= self.locales.len() || next_idx == current_idx {
                break;
            }
            current_idx = next_idx;
        }

        let (entry_offset, entry_type) = found?;

        if entry_type != ENTRY_TYPE_STATIC {
            return None;
        }
        self.static_str(entry_offset)
    }

    /// Returns a static variant's text in place: no segments or one literal.
    fn static_str(&self, var_offset: usize) -> Option<&'a str> {
        let data = self.data;
        if !in_bounds(var_offset as u64, VARIANT_HEADER_SIZE as u64, data.len()) {
            return None;
        }
        match read_u16(data, var_offset) {
            0 => Some(""),
            1 => {
                let pos = var_offset + VARIANT_HEADER_SIZE;
                if !in_bounds(pos as u64, SEGMENT_SIZE as u64, data.len()) || data[pos] != SEG_LITERAL {
                    return None;
                }
                let (off, len) = (read_u32(data, pos + 4) as u64, read_u32(data, pos + 8) as u64);
                if !in_bounds(off, len, data.len()) {
                    return None;
                }
                std::str::from_utf8(&data[off as usize..(off + len) as usize]).ok()
            }
            _ => None,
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
            if cand.fallback_idx == NO_FALLBACK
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
            ENTRY_TYPE_STATIC => match self.static_str(entry_offset) {
                Some(s) => Cow::Borrowed(s),
                None => Cow::Owned(self.interpolate_variant(entry_offset, args_map, is_rtl)),
            },
            ENTRY_TYPE_PARAMETERIZED => {
                Cow::Owned(self.interpolate_variant(entry_offset, args_map, is_rtl))
            }
            ENTRY_TYPE_DYNAMIC => match self.select_variant(loc, entry_offset, args_map) {
                Some(var_offset) => Cow::Owned(self.interpolate_variant(var_offset, args_map, is_rtl)),
                None => Cow::Borrowed(""),
            },
            _ => Cow::Borrowed(msgid),
        }
    }

    /// Picks the variant of a jump matrix for the selector argument: an
    /// exact integer match first, then the plural category.
    fn select_variant(&self, loc: &LocaleEntry, base: usize, args: &Args) -> Option<usize> {
        let data = self.data;
        if !in_bounds(base as u64, MATRIX_HEADER_SIZE as u64, data.len()) {
            return None;
        }
        let exact_count = read_u32(data, base + 32) as u64;
        if !in_bounds(base as u64, MATRIX_HEADER_SIZE as u64 + exact_count * EXACT_ENTRY_SIZE as u64, data.len()) {
            return None;
        }

        let (sel_off, sel_len) = (read_u32(data, base) as u64, read_u32(data, base + 4) as u64);
        let ops = if in_bounds(sel_off, sel_len, data.len()) {
            std::str::from_utf8(&data[sel_off as usize..(sel_off + sel_len) as usize])
                .ok()
                .and_then(|name| args.get(name))
                .and_then(|val| CLDROperands::parse_str(val))
        } else {
            None
        };

        let mut cat = Category::Other;
        if let Some(ops) = ops {
            if !ops.fraction && ops.v == 0 {
                for k in 0..exact_count as usize {
                    let pos = base + MATRIX_HEADER_SIZE + k * EXACT_ENTRY_SIZE;
                    if read_u64(data, pos) == ops.i {
                        return Some(read_u32(data, pos + 8) as usize);
                    }
                }
            }
            let start = loc.plural_offset as usize;
            cat = evaluate_category(&data[start..start + loc.plural_size as usize], &ops);
        }
        Some(read_u32(data, base + 8 + cat as usize * 4) as usize)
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
            let pos = loc.index_table_offset as usize + (mid as usize) * INDEX_ENTRY_SIZE;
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
        let data = self.data;
        let mut out = String::new();
        if !in_bounds(var_offset as u64, VARIANT_HEADER_SIZE as u64, data.len()) {
            return out;
        }
        let count = read_u16(data, var_offset) as usize;

        for k in 0..count {
            let pos = var_offset + VARIANT_HEADER_SIZE + k * SEGMENT_SIZE;
            if !in_bounds(pos as u64, SEGMENT_SIZE as u64, data.len()) {
                break;
            }
            let (off, len) = (read_u32(data, pos + 4) as u64, read_u32(data, pos + 8) as u64);
            if !in_bounds(off, len, data.len()) {
                continue;
            }
            let Ok(text) = std::str::from_utf8(&data[off as usize..(off + len) as usize]) else {
                continue;
            };

            match data[pos] {
                SEG_LITERAL => out.push_str(text),
                SEG_VARIABLE => {
                    if is_rtl {
                        out.push_str(BIDI_FSI);
                    }
                    match args.get(text) {
                        Some(val) => out.push_str(val),
                        None => {
                            out.push('{');
                            out.push_str(text);
                            out.push('}');
                        }
                    }
                    if is_rtl {
                        out.push_str(BIDI_PDI);
                    }
                }
                _ => {}
            }
        }
        out
    }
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
