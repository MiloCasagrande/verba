#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

"""
verify_smo_alignment.py — Verifies sMO binary format and 8-byte alignment invariants.

Checks:
1. File size >= 32 bytes
2. Magic bytes == b"VERB"
3. Version == 1
4. Header size == 32 bytes
5. CLDR Table Offset % 8 == 0
6. Locale Directory Offset % 8 == 0
7. For each locale in directory, Index Table Offset % 8 == 0
8. All section offsets and table boundaries strictly within [0, file_size]
"""

from pathlib import Path
import struct
import sys


def verify_smo(path: Path) -> bool:
    print(f"Verifying sMO binary: {path}")

    data = path.read_bytes()
    file_size = len(data)
    print(f"  File size: {file_size} bytes")

    # 1. Minimum size
    if file_size < 32:
        print(f"  [FAIL] File size {file_size} < 32 bytes")
        return False
    print("  [PASS] File size >= 32 bytes")

    # 2. Header parsing
    magic, version, flags, locale_count, reserved, header_size, cldr_offset, locale_dir_offset = (
        struct.unpack_from("<4sHHHHIQQ", data, 0)
    )

    if magic != b"VERB":
        print(f"  [FAIL] Invalid magic: {magic!r} (expected b'VERB')")
        return False
    print(f"  [PASS] Magic: {magic!r}")

    if version != 1:
        print(f"  [FAIL] Invalid version: {version} (expected 1)")
        return False
    print(f"  [PASS] Version: {version}")

    if header_size != 32:
        print(f"  [FAIL] Invalid header size: {header_size} (expected 32)")
        return False
    print(f"  [PASS] Header size: {header_size} bytes")

    print(f"  Flags: 0x{flags:04x}, Locale count: {locale_count}, Reserved: 0x{reserved:04x}")

    # 3. Offsets within bounds and 8-byte alignment
    if cldr_offset % 8 != 0:
        print(f"  [FAIL] CLDR offset {cldr_offset} is not 8-byte aligned")
        return False
    if cldr_offset > file_size:
        print(f"  [FAIL] CLDR offset {cldr_offset} exceeds file size {file_size}")
        return False
    print(f"  [PASS] CLDR table offset: {cldr_offset} (aligned, in-bounds)")

    if locale_dir_offset % 8 != 0:
        print(f"  [FAIL] Locale directory offset {locale_dir_offset} is not 8-byte aligned")
        return False
    if locale_dir_offset > file_size:
        print(f"  [FAIL] Locale directory offset {locale_dir_offset} exceeds file size {file_size}")
        return False
    print(f"  [PASS] Locale directory offset: {locale_dir_offset} (aligned, in-bounds)")

    # 4. Locale Directory Entries
    loc_entry_size = 24
    expected_loc_dir_end = locale_dir_offset + locale_count * loc_entry_size
    if expected_loc_dir_end > file_size:
        print(
            f"  [FAIL] Locale directory extends to {expected_loc_dir_end}, exceeding file size {file_size}"
        )
        return False

    for i in range(locale_count):
        entry_pos = locale_dir_offset + i * loc_entry_size
        loc_id_raw, fallback_idx, msg_count, pad, index_table_offset = struct.unpack_from(
            "<8sHIHQ", data, entry_pos
        )
        loc_id = loc_id_raw.split(b"\x00", 1)[0].decode("ascii", errors="replace")
        print(
            f"  Locale [{i}]: id='{loc_id}', fallback=0x{fallback_idx:04x}, msg_count={msg_count}"
        )

        if index_table_offset % 8 != 0:
            print(f"    [FAIL] Index table offset {index_table_offset} is not 8-byte aligned")
            return False
        if index_table_offset > file_size:
            print(
                f"    [FAIL] Index table offset {index_table_offset} exceeds file size {file_size}"
            )
            return False
        print(f"    [PASS] Index table offset: {index_table_offset} (aligned, in-bounds)")

        index_table_size = msg_count * 16
        if index_table_offset + index_table_size > file_size:
            print(
                f"    [FAIL] Index table extends to {index_table_offset + index_table_size}, exceeding file size {file_size}"
            )
            return False

        # Check each entry in index table
        for m in range(msg_count):
            msg_pos = index_table_offset + m * 16
            msg_hash, entry_offset, entry_type = struct.unpack_from("<QIB", data, msg_pos)
            print(
                f"    Entry [{m}]: hash=0x{msg_hash:016x}, type=0x{entry_type:02x}, offset={entry_offset}"
            )
            if entry_offset > file_size:
                print(
                    f"      [FAIL] Message entry offset {entry_offset} exceeds file size {file_size}"
                )
                return False
            if entry_type not in (0x00, 0x01, 0x02):
                print(f"      [FAIL] Invalid entry type: 0x{entry_type:02x}")
                return False
            if entry_offset % 8 != 0:
                print(f"      [FAIL] Entry offset {entry_offset} is not 8-byte aligned")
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
