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
    Category,
    evaluate_category,
    hash_key,
    parse_operands,
)

SMO_MAGIC = b"VERB"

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


def _resolve_variable(var_idx: int, args: Any) -> tuple[Any, bool]:
    if args is None:
        return None, False

    if isinstance(args, (list, tuple)):
        if 0 <= var_idx < len(args):
            return args[var_idx], True
        return None, False

    if isinstance(args, dict):
        idx_str = str(var_idx)
        if idx_str in args:
            return args[idx_str], True
        dollar_key = f"${idx_str}"
        if dollar_key in args:
            return args[dollar_key], True

        # If exactly 1 argument is present, index 0 resolves to it
        if len(args) == 1 and var_idx == 0:
            return next(iter(args.values())), True

        # Common semantic names for index 0
        if var_idx == 0:
            if "count" in args:
                return args["count"], True
            if "n" in args:
                return args["n"], True
            if "name" in args:
                return args["name"], True

        # Deterministic sorted key fallback
        sorted_keys = sorted(args.keys())
        if var_idx < len(sorted_keys):
            return args[sorted_keys[var_idx]], True

    return None, False


def _find_selector_value(args: Any) -> Any:
    if args is None:
        return None
    if isinstance(args, (list, tuple)):
        return args[0] if args else None
    if isinstance(args, dict):
        if "count" in args:
            return args["count"]
        if "n" in args:
            return args["n"]
        if "num" in args:
            return args["num"]
        if "0" in args:
            return args["0"]
        if len(args) == 1:
            return next(iter(args.values()))
        for v in args.values():
            if parse_operands(v) is not None:
                return v
    return None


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
        magic, version, flags, locale_count, reserved, header_size, cldr_offset, locale_dir_offset = (
            struct.unpack_from("<4sHHHHIQQ", view, 0)
        )

        if magic != SMO_MAGIC:
            raise VerbaError("invalid sMO header: magic mismatch")

        if version != 1:
            raise VerbaError(f"unsupported sMO version: expected 1, got {version}")

        self.flags = flags

        if locale_count == 0:
            raise VerbaError("no locales present in sMO binary")

        if header_size != 32:
            raise VerbaError(f"invalid header size: expected 32, got {header_size}")

        if cldr_offset % 8 != 0 or cldr_offset > file_size:
            raise VerbaError(
                f"sub-table offset violates 8-byte alignment: CLDR offset {cldr_offset}"
            )
        self.cldr_table_offset = cldr_offset

        if locale_dir_offset % 8 != 0 or locale_dir_offset > file_size:
            raise VerbaError(
                f"sub-table offset violates 8-byte alignment: locale directory offset {locale_dir_offset}"
            )

        cldr_size = 0
        if locale_dir_offset >= cldr_offset:
            cldr_size = locale_dir_offset - cldr_offset
        self.cldr_table_size = cldr_size
        self._cldr_bytecode = view[cldr_offset : cldr_offset + cldr_size]

        # 2. Parse Locale Directory
        loc_entry_size = 24
        if locale_dir_offset + locale_count * loc_entry_size > file_size:
            raise VerbaError("sMO binary data out of bounds or corrupted")

        self.locales: list[LocaleEntry] = []
        self.locale_map: dict[str, int] = {}
        self.default_locale_idx: int = 0

        for i in range(locale_count):
            pos = locale_dir_offset + i * loc_entry_size
            raw_id, fallback_idx, msg_count, padding, index_table_offset = (
                struct.unpack_from("<8sHIHQ", view, pos)
            )
            loc_id = raw_id.rstrip(b"\x00").decode("utf-8", errors="replace")

            if index_table_offset % 8 != 0 or index_table_offset > file_size:
                raise VerbaError(
                    f"sub-table offset violates 8-byte alignment: index table offset {index_table_offset} for locale {loc_id}"
                )

            index_table_size = msg_count * 16
            if index_table_offset + index_table_size > file_size:
                raise VerbaError("sMO binary data out of bounds or corrupted")

            for m in range(msg_count):
                msg_pos = index_table_offset + m * 16
                entry_offset = struct.unpack_from("<I", view, msg_pos + 8)[0]
                if entry_offset % 8 != 0 or entry_offset > file_size:
                    raise VerbaError(
                        f"sub-table offset violates 8-byte alignment: entry offset {entry_offset} in locale {loc_id}"
                    )

            entry = LocaleEntry(
                id=loc_id,
                fallback_idx=fallback_idx,
                message_count=msg_count,
                index_table_offset=index_table_offset,
                is_rtl=is_rtl_locale(loc_id),
            )
            self.locales.append(entry)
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
        return str(self._view[offset:end], "utf-8")

    def interpolate_variant(
        self,
        var_offset: int,
        args: Any = None,
        is_rtl: bool = False,
    ) -> str:
        """Interpolates pre-sliced template segments with parameters."""
        view = self._view
        if var_offset + 2 > len(view):
            return ""

        segment_count = struct.unpack_from("<H", view, var_offset)[0]
        pos = var_offset + 2
        parts: list[str] = []

        for _ in range(segment_count):
            if pos + 5 > len(view):
                break
            seg_type, str_offset, str_len = struct.unpack_from("<BHH", view, pos)
            pos += 5

            if seg_type == EntryType.STATIC:
                parts.append(self.decode_string(str_offset, str_len))
            elif seg_type in (EntryType.PARAMETERIZED, 0x02):
                value, found = _resolve_variable(str_offset, args)
                param_str = _format_arg_value(value) if found else f"{{{str_offset}}}"
                if is_rtl:
                    parts.append(f"{BIDI_FSI}{param_str}{BIDI_PDI}")
                else:
                    parts.append(param_str)

        return "".join(parts)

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
                str_offset, str_len = struct.unpack_from(
                    "<HH", self._view, match[0] + 3
                )
                return self.decode_string(str_offset, str_len)
            if (
                loc_entry.fallback_idx == 0xFFFF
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
                    str_offset, str_len = struct.unpack_from(
                        "<HH", self._view, entry_offset + 3
                    )
                    return self.decode_string(str_offset, str_len)
                elif entry_type == EntryType.PARAMETERIZED:
                    return self.interpolate_variant(entry_offset, args, is_rtl=is_rtl)
                elif entry_type == EntryType.DYNAMIC:
                    sel_val = _find_selector_value(args)
                    category = evaluate_category(
                        loc_entry.id, self._cldr_bytecode, sel_val
                    )
                    var_offset = struct.unpack_from(
                        "<H", self._view, entry_offset + int(category) * 2
                    )[0]
                    return self.interpolate_variant(var_offset, args, is_rtl=is_rtl)

            if (
                loc_entry.fallback_idx == 0xFFFF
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
