#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

"""
verify_smo_alignment.py — Verifies sMO v2 binary layout and 8-byte alignment invariants.

Checks (see docs/specs/data_model_and_format.md):
1. Header: size >= 32, magic b"VERB", version 2, header size 32
2. Plural section and locale directory offsets are 8-byte aligned and in bounds
3. Per locale: index table and plural table aligned and in bounds, plural
   table a whole number of 16-byte instructions, index sorted by hash
4. Per entry: offset 8-byte aligned, known type, and every variant segment,
   string, and jump matrix slot within the file
"""

from pathlib import Path
import struct
import sys

HEADER_SIZE = 32
LOCALE_ENTRY_SIZE = 40
INDEX_ENTRY_SIZE = 16
VARIANT_HEADER_SIZE = 4
SEGMENT_SIZE = 12
MATRIX_HEADER_SIZE = 40
EXACT_ENTRY_SIZE = 16
INSTRUCTION_SIZE = 16
ENTRY_STATIC, ENTRY_PARAMETERIZED, ENTRY_DYNAMIC = 0x00, 0x01, 0x02


class LayoutError(Exception):
    pass


def check(cond: bool, msg: str) -> None:
    if not cond:
        raise LayoutError(msg)


def check_variant(data: bytes, off: int) -> None:
    size = len(data)
    check(off % 8 == 0, f"variant offset {off} is not 8-byte aligned")
    check(off + VARIANT_HEADER_SIZE <= size, f"variant at {off} truncated")
    (count,) = struct.unpack_from("<H", data, off)
    check(off + VARIANT_HEADER_SIZE + count * SEGMENT_SIZE <= size, f"variant at {off} segments out of bounds")
    for k in range(count):
        seg_type, _, _, s_off, s_len = struct.unpack_from("<BBHII", data, off + VARIANT_HEADER_SIZE + k * SEGMENT_SIZE)
        check(seg_type in (0, 1), f"variant at {off}: unknown segment type {seg_type}")
        check(s_off + s_len <= size, f"variant at {off}: segment string out of bounds")
        data[s_off:s_off + s_len].decode("utf-8")


def verify_smo(path: Path) -> bool:
    data = path.read_bytes()
    size = len(data)
    print(f"Verifying sMO binary: {path} ({size} bytes)")
    try:
        check(size >= HEADER_SIZE, f"file size {size} < {HEADER_SIZE} bytes")
        check(size % 8 == 0, f"file size {size} is not a multiple of 8")
        magic, version, flags, locale_count, _, header_size, plural_sec, dir_off = struct.unpack_from("<4sHHHHIQQ", data, 0)
        check(magic == b"VERB", f"invalid magic {magic!r}")
        check(version == 2, f"invalid version {version} (expected 2)")
        check(header_size == HEADER_SIZE, f"invalid header size {header_size}")
        check(locale_count > 0, "no locales")
        for name, off in (("plural section", plural_sec), ("locale directory", dir_off)):
            check(off % 8 == 0 and off <= size, f"{name} offset {off} misaligned or out of bounds")
        check(dir_off + locale_count * LOCALE_ENTRY_SIZE <= size, "locale directory out of bounds")
        print(f"  [PASS] Header: version {version}, flags 0x{flags:04x}, {locale_count} locale(s)")

        for i in range(locale_count):
            pos = dir_off + i * LOCALE_ENTRY_SIZE
            raw_id, fallback, _, count, index_off, plural_off, plural_size = struct.unpack_from("<16sHHIQII", data, pos)
            loc = raw_id.rstrip(b"\x00").decode("utf-8")
            check(fallback == 0xFFFF or fallback < locale_count, f"{loc}: fallback index {fallback} out of range")
            check(index_off % 8 == 0 and index_off + count * INDEX_ENTRY_SIZE <= size, f"{loc}: index table misaligned or out of bounds")
            check(plural_off % 8 == 0 and plural_size % INSTRUCTION_SIZE == 0 and plural_off + plural_size <= size, f"{loc}: plural table invalid")

            prev_hash = -1
            for m in range(count):
                h, entry_off, entry_type = struct.unpack_from("<QIB", data, index_off + m * INDEX_ENTRY_SIZE)
                check(h > prev_hash, f"{loc}: index not strictly sorted by hash at entry {m}")
                prev_hash = h
                check(entry_off % 8 == 0, f"{loc}: entry offset {entry_off} is not 8-byte aligned")
                if entry_type in (ENTRY_STATIC, ENTRY_PARAMETERIZED):
                    check_variant(data, entry_off)
                elif entry_type == ENTRY_DYNAMIC:
                    check(entry_off + MATRIX_HEADER_SIZE <= size, f"{loc}: jump matrix at {entry_off} truncated")
                    sel_off, sel_len = struct.unpack_from("<II", data, entry_off)
                    check(sel_off + sel_len <= size, f"{loc}: selector name out of bounds")
                    for slot in struct.unpack_from("<6I", data, entry_off + 8):
                        check_variant(data, slot)
                    (exact,) = struct.unpack_from("<I", data, entry_off + 32)
                    check(entry_off + MATRIX_HEADER_SIZE + exact * EXACT_ENTRY_SIZE <= size, f"{loc}: exact matches out of bounds")
                    for k in range(exact):
                        _, v_off = struct.unpack_from("<QI", data, entry_off + MATRIX_HEADER_SIZE + k * EXACT_ENTRY_SIZE)
                        check_variant(data, v_off)
                else:
                    raise LayoutError(f"{loc}: unknown entry type 0x{entry_type:02x}")
            print(f"  [PASS] Locale {loc!r}: {count} message(s), {plural_size // INSTRUCTION_SIZE} plural instruction(s)")
    except (LayoutError, struct.error, UnicodeDecodeError) as err:
        print(f"  [FAIL] {err}")
        return False

    print("  [SUCCESS] All sMO binary layout and 8-byte alignment invariants verified.")
    return True


def main() -> int:
    default_path = (
        Path(__file__).resolve().parent.parent / "testdata" / "fixtures" / "minimal.smo"
    )
    target = Path(sys.argv[1]) if len(sys.argv) > 1 else default_path

    if not target.is_file():
        print(f"Error: target file not found: {target}", file=sys.stderr)
        return 1

    ok = verify_smo(target)
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())
