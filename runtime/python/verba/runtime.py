# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: MPL-2.0

"""Zero-parser, zero-copy sMO binary localization runtime using memoryview."""

from __future__ import annotations

from dataclasses import dataclass
import enum
from pathlib import Path
import re
import struct
from typing import Any

from .cldr import (
    INSTRUCTION_SIZE,
    Category,
    evaluate_plural,
    hash_key,
    parse_operands,
)

SMO_MAGIC = b"VERB"
SMO_VERSION = 2

HEADER_SIZE = 32
LOCALE_ENTRY_SIZE = 40
INDEX_ENTRY_SIZE = 16
VARIANT_HEADER_SIZE = 4
SEGMENT_SIZE = 12
MATRIX_HEADER_SIZE = 40
EXACT_ENTRY_SIZE = 16
NO_FALLBACK = 0xFFFF
SEG_LITERAL = 0x00
SEG_VARIABLE = 0x01

_SEGMENT = struct.Struct("<BxxxII")

BIDI_FSI = "\u2068"  # First Strong Isolate
BIDI_PDI = "\u2069"  # Pop Directional Isolate

RTL_LANGUAGES = {"ar", "he", "fa", "ur", "yi", "ps", "sd", "ug"}

FALLBACK_RE = re.compile(r"\{\s*(\$?\w+)\s*\}")


class VerbaError(Exception):
    """Base error raised when sMO binary is corrupted, invalid, or unaligned."""


class EntryType(enum.IntEnum):
    STATIC = 0x00
    PARAMETERIZED = 0x01
    DYNAMIC = 0x02


class Flags(enum.IntFlag):
    LITTLE_ENDIAN = 0x0001
    COMPRESSED = 0x0002
    BIDI_AUTO = 0x0004


def is_rtl_locale(locale: str) -> bool:
    """Checks whether the given locale uses a Right-to-Left (RTL) script."""
    norm = locale.strip().lower().replace("-", "_")
    lang = norm.split("_")[0]
    return lang in RTL_LANGUAGES


def _format_arg_value(val: Any) -> str:
    if val is None:
        return ""
    if isinstance(val, str):
        return val
    if isinstance(val, (int, float, bool)):
        return str(val)
    return str(val)


def _lookup_arg(name: str, args: Any) -> tuple[Any, bool]:
    """Looks up a named argument; numeric names also index positional sequences."""
    if isinstance(args, dict):
        if name in args:
            return args[name], True
    elif isinstance(args, (list, tuple)) and name.isdigit():
        idx = int(name)
        if idx < len(args):
            return args[idx], True
    return None, False


def _interpolate_fallback(fallback: str, args: Any) -> str:
    if not args:
        return fallback

    def repl(m: re.Match) -> str:
        key = m.group(1)
        clean_key = key[1:] if key.startswith("$") else key
        if isinstance(args, (list, tuple)):
            if clean_key.isdigit():
                idx = int(clean_key)
                if 0 <= idx < len(args):
                    return _format_arg_value(args[idx])
        elif isinstance(args, dict):
            if clean_key in args:
                return _format_arg_value(args[clean_key])
            if key in args:
                return _format_arg_value(args[key])
        return m.group(0)

    return FALLBACK_RE.sub(repl, fallback)


def _parse_args_and_options(
    args: Any = None,
    options: dict[str, Any] | None = None,
    *,
    context: str | None = None,
    locale: str | None = None,
    fallback: str | None = None,
    **kwargs: Any,
) -> tuple[Any, str, str | None, str | None]:
    resolved_context = ""
    resolved_locale = locale
    resolved_fallback = fallback
    resolved_args = args

    if context is not None:
        resolved_context = context
    elif isinstance(options, dict) and "context" in options:
        resolved_context = options["context"]

    if locale is not None:
        resolved_locale = locale
    elif isinstance(options, dict) and "locale" in options:
        resolved_locale = options["locale"]

    if fallback is not None:
        resolved_fallback = fallback
    elif isinstance(options, dict) and "fallback" in options:
        resolved_fallback = options["fallback"]

    if isinstance(resolved_args, dict) and options is None:
        keys = set(resolved_args.keys())
        if keys and keys.issubset({"context", "locale", "fallback"}):
            if "context" in resolved_args and context is None:
                resolved_context = resolved_args["context"]
            if "locale" in resolved_args and locale is None:
                resolved_locale = resolved_args["locale"]
            if "fallback" in resolved_args and fallback is None:
                resolved_fallback = resolved_args["fallback"]
            resolved_args = None

    if kwargs:
        if resolved_args is None:
            resolved_args = kwargs
        elif isinstance(resolved_args, dict):
            merged = dict(resolved_args)
            merged.update(kwargs)
            resolved_args = merged

    return resolved_args, resolved_context, resolved_locale, resolved_fallback


def _binary_search_entry(
    view: memoryview,
    index_table_offset: int,
    msg_count: int,
    target_hash: int,
) -> tuple[int, int] | None:
    low = 0
    high = msg_count - 1

    while low <= high:
        mid = (low + high) >> 1
        pos = index_table_offset + mid * 16
        entry_hash = struct.unpack_from("<Q", view, pos)[0]

        if entry_hash == target_hash:
            entry_offset, entry_type = struct.unpack_from("<IB", view, pos + 8)
            return entry_offset, entry_type
        elif entry_hash < target_hash:
            low = mid + 1
        else:
            high = mid - 1

    return None


@dataclass(slots=True)
class LocaleEntry:
    id: str
    fallback_idx: int
    message_count: int
    index_table_offset: int
    is_rtl: bool
    plural: memoryview


class Catalog:
    """Represents a loaded, zero-copy sMO binary catalog."""

    def __init__(
        self,
        data: bytes | bytearray | memoryview | str | Path,
    ) -> None:
        if isinstance(data, (str, Path)):
            with open(data, "rb") as f:
                raw_bytes = f.read()
            self._view = memoryview(raw_bytes)
        elif isinstance(data, memoryview):
            self._view = data
        elif isinstance(data, (bytes, bytearray)):
            self._view = memoryview(data)
        else:
            raise TypeError(f"unsupported data type: {type(data)}")

        view = self._view
        file_size = len(view)
        if file_size < 32:
            raise VerbaError("sMO binary data out of bounds or corrupted")

        # 1. Validate Primary Header (32 bytes)
        magic, version, flags, locale_count, reserved, header_size, plural_section, locale_dir_offset = (
            struct.unpack_from("<4sHHHHIQQ", view, 0)
        )

        if magic != SMO_MAGIC:
            raise VerbaError("invalid sMO header: magic mismatch")

        if version != SMO_VERSION:
            raise VerbaError(f"unsupported sMO version: expected {SMO_VERSION}, got {version}")

        self.flags = flags

        if locale_count == 0:
            raise VerbaError("no locales present in sMO binary")

        if header_size != HEADER_SIZE:
            raise VerbaError(f"invalid header size: expected {HEADER_SIZE}, got {header_size}")

        if plural_section % 8 != 0 or plural_section > file_size:
            raise VerbaError(
                f"sub-table offset violates 8-byte alignment: plural table offset {plural_section}"
            )

        if locale_dir_offset % 8 != 0 or locale_dir_offset > file_size:
            raise VerbaError(
                f"sub-table offset violates 8-byte alignment: locale directory offset {locale_dir_offset}"
            )
        if locale_dir_offset + locale_count * LOCALE_ENTRY_SIZE > file_size:
            raise VerbaError("sMO binary data out of bounds or corrupted")

        self.locales: list[LocaleEntry] = []
        self.locale_map: dict[str, int] = {}
        self.default_locale_idx: int = 0

        for i in range(locale_count):
            pos = locale_dir_offset + i * LOCALE_ENTRY_SIZE
            raw_id, fallback_idx, msg_count, index_table_offset, plural_offset, plural_size = (
                struct.unpack_from("<16sHxxIQII", view, pos)
            )
            loc_id = raw_id.rstrip(b"\x00").decode("utf-8", errors="replace")

            if index_table_offset % 8 != 0 or index_table_offset + msg_count * INDEX_ENTRY_SIZE > file_size:
                raise VerbaError(
                    f"sub-table offset violates 8-byte alignment or bounds: index table for locale {loc_id}"
                )
            if plural_offset % 8 != 0 or plural_size % INSTRUCTION_SIZE != 0 or plural_offset + plural_size > file_size:
                raise VerbaError(f"sMO binary data out of bounds or corrupted: plural table for locale {loc_id}")

            # Verify alignment, type, and minimum size of every indexed entry
            for m in range(msg_count):
                entry_offset, entry_type = struct.unpack_from("<IB", view, index_table_offset + m * INDEX_ENTRY_SIZE + 8)
                if entry_offset % 8 != 0:
                    raise VerbaError(
                        f"sub-table offset violates 8-byte alignment: entry offset {entry_offset} in locale {loc_id}"
                    )
                if entry_type in (EntryType.STATIC, EntryType.PARAMETERIZED):
                    min_size = VARIANT_HEADER_SIZE
                elif entry_type == EntryType.DYNAMIC:
                    min_size = MATRIX_HEADER_SIZE
                else:
                    raise VerbaError(f"sMO binary data out of bounds or corrupted: unknown entry type {entry_type}")
                if entry_offset + min_size > file_size:
                    raise VerbaError(f"sMO binary data out of bounds or corrupted: entry at {entry_offset} truncated")

            self.locales.append(
                LocaleEntry(
                    id=loc_id,
                    fallback_idx=fallback_idx,
                    message_count=msg_count,
                    index_table_offset=index_table_offset,
                    is_rtl=is_rtl_locale(loc_id),
                    plural=view[plural_offset : plural_offset + plural_size],
                )
            )
            self.locale_map[loc_id] = i

    @classmethod
    def from_bytes(cls, data: bytes | bytearray | memoryview) -> Catalog:
        return cls(data)

    @classmethod
    def from_file(cls, path: str | Path) -> Catalog:
        return cls(path)

    def decode_string(self, offset: int, length: int) -> str:
        """Decodes UTF-8 string directly from zero-copy memoryview slice."""
        end = offset + length
        if end > len(self._view):
            return ""
        return str(self._view[offset:end], "utf-8", errors="replace")

    def interpolate_variant(
        self,
        var_offset: int,
        args: Any = None,
        is_rtl: bool = False,
    ) -> str:
        """Assembles a variant's segments; a missing argument renders as {name}."""
        view = self._view
        if var_offset + VARIANT_HEADER_SIZE > len(view):
            return ""

        (count,) = struct.unpack_from("<H", view, var_offset)
        parts: list[str] = []
        for k in range(count):
            pos = var_offset + VARIANT_HEADER_SIZE + k * SEGMENT_SIZE
            if pos + SEGMENT_SIZE > len(view):
                break
            seg_type, off, length = _SEGMENT.unpack_from(view, pos)
            if off + length > len(view):
                continue
            text = self.decode_string(off, length)

            if seg_type == SEG_LITERAL:
                parts.append(text)
            elif seg_type == SEG_VARIABLE:
                value, found = _lookup_arg(text, args)
                param_str = _format_arg_value(value) if found else f"{{{text}}}"
                parts.append(f"{BIDI_FSI}{param_str}{BIDI_PDI}" if is_rtl else param_str)

        return "".join(parts)

    def _static_string(self, var_offset: int) -> str | None:
        """Returns a static variant's text: no segments or one literal segment."""
        view = self._view
        if var_offset + VARIANT_HEADER_SIZE > len(view):
            return None
        (count,) = struct.unpack_from("<H", view, var_offset)
        if count == 0:
            return ""
        pos = var_offset + VARIANT_HEADER_SIZE
        if count != 1 or pos + SEGMENT_SIZE > len(view):
            return None
        seg_type, off, length = _SEGMENT.unpack_from(view, pos)
        if seg_type != SEG_LITERAL or off + length > len(view):
            return None
        return self.decode_string(off, length)

    def _select_variant(self, loc: LocaleEntry, base: int, args: Any) -> int | None:
        """Picks a jump matrix variant: an exact integer match first, then the plural category."""
        view = self._view
        if base + MATRIX_HEADER_SIZE > len(view):
            return None
        (exact_count,) = struct.unpack_from("<I", view, base + 32)
        if base + MATRIX_HEADER_SIZE + exact_count * EXACT_ENTRY_SIZE > len(view):
            return None

        category = Category.OTHER
        sel_off, sel_len = struct.unpack_from("<II", view, base)
        if sel_off + sel_len <= len(view):
            value, found = _lookup_arg(self.decode_string(sel_off, sel_len), args)
            ops = parse_operands(value) if found else None
            if ops is not None:
                if not ops.fraction and ops.v == 0:
                    for k in range(exact_count):
                        exact_value, var_offset = struct.unpack_from("<QI", view, base + MATRIX_HEADER_SIZE + k * EXACT_ENTRY_SIZE)
                        if exact_value == ops.i:
                            return var_offset
                category = evaluate_plural(loc.plural, ops)
        return struct.unpack_from("<I", view, base + 8 + int(category) * 4)[0]

    def lookup(self, context: str, id_: str) -> str | None:
        """Fast static string resolution following the bounded fallback chain."""
        if not self.locales:
            return None
        h = hash_key(context, id_)
        current_idx = self.default_locale_idx
        for _ in range(len(self.locales)):
            if not (0 <= current_idx < len(self.locales)):
                break
            loc_entry = self.locales[current_idx]
            match = _binary_search_entry(
                self._view,
                loc_entry.index_table_offset,
                loc_entry.message_count,
                h,
            )
            if match is not None:
                if match[1] != EntryType.STATIC:
                    return None
                return self._static_string(match[0])
            if (
                loc_entry.fallback_idx == NO_FALLBACK
                or loc_entry.fallback_idx >= len(self.locales)
                or loc_entry.fallback_idx == current_idx
            ):
                break
            current_idx = loc_entry.fallback_idx
        return None

    def t(
        self,
        id_: str,
        arg1: Any = None,
        arg2: Any = None,
        *,
        context: str | None = None,
        locale: str | None = None,
        fallback: str | None = None,
        **kwargs: Any,
    ) -> str:
        """Resolves message by id with arguments, context, and 3-tier fallback."""
        args, ctx, loc, fb = _parse_args_and_options(
            arg1, arg2, context=context, locale=locale, fallback=fallback, **kwargs
        )
        target_locale = loc
        current_locale_idx = self.default_locale_idx
        if target_locale and target_locale in self.locale_map:
            current_locale_idx = self.locale_map[target_locale]

        h = hash_key(ctx, id_)
        current_idx = current_locale_idx

        for _ in range(len(self.locales)):
            if not (0 <= current_idx < len(self.locales)):
                break
            loc_entry = self.locales[current_idx]
            match = _binary_search_entry(
                self._view,
                loc_entry.index_table_offset,
                loc_entry.message_count,
                h,
            )
            if match is not None:
                entry_offset, entry_type = match
                is_rtl = loc_entry.is_rtl or bool(self.flags & Flags.BIDI_AUTO)
                if entry_type == EntryType.STATIC:
                    static = self._static_string(entry_offset)
                    if static is not None:
                        return static
                    return self.interpolate_variant(entry_offset, args, is_rtl=is_rtl)
                if entry_type == EntryType.PARAMETERIZED:
                    return self.interpolate_variant(entry_offset, args, is_rtl=is_rtl)
                var_offset = self._select_variant(loc_entry, entry_offset, args)
                if var_offset is None:
                    return ""
                return self.interpolate_variant(var_offset, args, is_rtl=is_rtl)

            if (
                loc_entry.fallback_idx == NO_FALLBACK
                or loc_entry.fallback_idx >= len(self.locales)
                or loc_entry.fallback_idx == current_idx
            ):
                break
            current_idx = loc_entry.fallback_idx

        if fb is not None:
            return _interpolate_fallback(fb, args)
        return id_

    def T(
        self,
        id_: str,
        arg1: Any = None,
        arg2: Any = None,
        *,
        context: str | None = None,
        locale: str | None = None,
        fallback: str | None = None,
        **kwargs: Any,
    ) -> str:
        return self.t(
            id_,
            arg1,
            arg2,
            context=context,
            locale=locale,
            fallback=fallback,
            **kwargs,
        )


class Verba:
    """Verba localization runtime managing catalogs and locale resolution."""

    def __init__(
        self,
        catalog_or_buffer: (
            Catalog | bytes | bytearray | memoryview | str | Path | None
        ) = None,
    ) -> None:
        self._catalogs: dict[str, Catalog] = {}
        self._primary: Catalog | None = None
        self._current_locale: str = ""

        if catalog_or_buffer is not None:
            if isinstance(catalog_or_buffer, Catalog):
                self.load_catalog(catalog_or_buffer)
            else:
                self.load_bytes(catalog_or_buffer)

    def load_catalog(self, catalog: Catalog) -> None:
        """Loads and indexes a Catalog instance."""
        for loc in catalog.locales:
            self._catalogs[loc.id] = catalog
        if self._primary is None:
            self._primary = catalog
            self._current_locale = catalog.locales[0].id if catalog.locales else ""

    def load_bytes(
        self, data: bytes | bytearray | memoryview | str | Path
    ) -> Catalog:
        """Parses sMO binary and loads catalog."""
        catalog = Catalog(data)
        self.load_catalog(catalog)
        return catalog

    def load_file(self, path: str | Path) -> Catalog:
        """Loads sMO binary from file path."""
        return self.load_bytes(path)

    def set_locale(self, locale: str) -> None:
        """Sets the active runtime locale."""
        self._current_locale = locale

    def get_locale(self) -> str:
        """Gets the active runtime locale."""
        return self._current_locale

    @property
    def locale(self) -> str:
        return self._current_locale

    @locale.setter
    def locale(self, value: str) -> None:
        self._current_locale = value

    def t(
        self,
        id_: str,
        arg1: Any = None,
        arg2: Any = None,
        *,
        context: str | None = None,
        locale: str | None = None,
        fallback: str | None = None,
        **kwargs: Any,
    ) -> str:
        """Resolves message by id with arguments, context, and 3-tier fallback."""
        args, ctx, loc, fb = _parse_args_and_options(
            arg1, arg2, context=context, locale=locale, fallback=fallback, **kwargs
        )
        effective_locale = loc if loc is not None else self._current_locale

        if self._primary is None:
            if fb is not None:
                return _interpolate_fallback(fb, args)
            return id_

        catalog = self._catalogs.get(effective_locale, self._primary)
        return catalog.t(
            id_,
            args,
            context=ctx,
            locale=effective_locale,
            fallback=fb,
        )

    def T(
        self,
        id_: str,
        arg1: Any = None,
        arg2: Any = None,
        *,
        context: str | None = None,
        locale: str | None = None,
        fallback: str | None = None,
        **kwargs: Any,
    ) -> str:
        return self.t(
            id_,
            arg1,
            arg2,
            context=context,
            locale=locale,
            fallback=fallback,
            **kwargs,
        )

    def lookup(self, context: str, id_: str) -> str | None:
        """Fast O(1) static string lookup in primary catalog."""
        if self._primary is None:
            return None
        return self._primary.lookup(context, id_)


VerbaRuntime = Verba
