# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: MPL-2.0

import json
from pathlib import Path
import struct
import sys
import unittest

# Ensure verba package is importable from runtime/python
sys.path.insert(0, str(Path(__file__).resolve().parent.parent))

from verba import (
    Catalog,
    Category,
    Flags,
    Verba,
    VerbaError,
    evaluate_category,
    hash_key,
    xxhash64,
)

FIXTURES_DIR = Path(__file__).resolve().parents[3] / "testdata" / "fixtures"
SMO_PATH = FIXTURES_DIR / "minimal.smo"
JSON_PATH = FIXTURES_DIR / "minimal.json"


class TestVerbaRuntime(unittest.TestCase):
    def setUp(self):
        self.smo_bytes = SMO_PATH.read_bytes()
        with open(JSON_PATH, "r", encoding="utf-8") as f:
            self.fixture_def = json.load(f)

    def test_golden_minimal_smo_matches_minimal_json(self):
        verba = Verba(self.smo_bytes)
        catalog = Catalog(self.smo_bytes)

        # 1. Static: hello_world
        self.assertEqual(verba.t("hello_world"), "Hello, World!")
        self.assertEqual(catalog.t("hello_world"), "Hello, World!")

        # 2. Parameterized: welcome_user
        self.assertEqual(
            verba.t("welcome_user", {"name": "Alice"}),
            "Welcome back, Alice!",
        )
        self.assertEqual(
            catalog.t("welcome_user", {"name": "Alice"}),
            "Welcome back, Alice!",
        )

        # 3. Dynamic singular: items_count (count: 1) with context "cart"
        self.assertEqual(
            verba.t("items_count", {"count": 1}, context="cart"),
            "You have 1 item in your cart.",
        )
        self.assertEqual(
            catalog.t("items_count", {"count": 1}, context="cart"),
            "You have 1 item in your cart.",
        )

        # 4. Dynamic plural: items_count (count: 5) with context "cart"
        self.assertEqual(
            verba.t("items_count", {"count": 5}, context="cart"),
            "You have 5 items in your cart.",
        )
        self.assertEqual(
            catalog.t("items_count", {"count": 5}, context="cart"),
            "You have 5 items in your cart.",
        )

        # Loop through all test cases from minimal.json
        for tc in self.fixture_def["cases"]:
            actual = verba.t(tc["id"], tc["args"], context=tc["context"])
            self.assertEqual(
                actual,
                tc["expected"],
                f"Case {tc['id']} with args {tc['args']} failed",
            )

    def test_fallback_resolution(self):
        verba = Verba(self.smo_bytes)

        # Missing id without fallback returns the id itself
        self.assertEqual(verba.t("unknown_id"), "unknown_id")

        # Missing id with fallback returns the fallback string
        self.assertEqual(
            verba.t("unknown_id", fallback="In-code fallback string"),
            "In-code fallback string",
        )

        # Missing id with fallback and argument interpolation
        self.assertEqual(
            verba.t("unknown_id", {"name": "Bob"}, fallback="Hello, {name}!"),
            "Hello, Bob!",
        )

    def test_header_validation_and_alignment(self):
        # 1. Bad magic
        bad_magic = bytearray(self.smo_bytes)
        bad_magic[0:4] = b"BADM"
        with self.assertRaises(VerbaError) as ctx:
            Catalog(bad_magic)
        self.assertIn("magic mismatch", str(ctx.exception))

        # 2. Unsupported version
        bad_ver = bytearray(self.smo_bytes)
        struct.pack_into("<H", bad_ver, 4, 1)
        with self.assertRaises(VerbaError) as ctx:
            Catalog(bad_ver)
        self.assertIn("unsupported sMO version", str(ctx.exception))

        # 3. Unaligned CLDR offset
        unaligned_cldr = bytearray(self.smo_bytes)
        struct.pack_into("<Q", unaligned_cldr, 16, 33)
        with self.assertRaises(VerbaError) as ctx:
            Catalog(unaligned_cldr)
        self.assertIn("alignment", str(ctx.exception))

        # 4. Unaligned Locale directory offset
        unaligned_loc_dir = bytearray(self.smo_bytes)
        struct.pack_into("<Q", unaligned_loc_dir, 24, 49)
        with self.assertRaises(VerbaError) as ctx:
            Catalog(unaligned_loc_dir)
        self.assertIn("alignment", str(ctx.exception))

        # 5. Short/truncated buffer
        with self.assertRaises(VerbaError) as ctx:
            Catalog(b"\x00" * 16)
        self.assertIn("corrupted", str(ctx.exception))

    def test_cldr_evaluator_logic(self):
        def inst(op, arg, mod, lo, hi):
            return struct.pack("<BBxxIII", op, arg, mod, lo, hi)

        cat_, or_, in_, not_in, range_ = 1, 2, 3, 4, 5
        n, i, v = 0, 1, 2
        # en: one: i = 1 and v = 0
        en = inst(cat_, 1, 0, 0, 0) + inst(in_, i, 0, 1, 1) + inst(in_, v, 0, 0, 0)
        self.assertEqual(evaluate_category(en, 1), Category.ONE)
        self.assertEqual(evaluate_category(en, 0), Category.OTHER)
        self.assertEqual(evaluate_category(en, "1.0"), Category.OTHER)
        self.assertEqual(evaluate_category(en, 1.0), Category.ONE)
        self.assertEqual(evaluate_category(en, "abc"), Category.OTHER)

        # pl: one: i = 1 and v = 0; few: v = 0 and i % 10 = 2..4 and i % 100 != 12..14;
        # many: v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 12..14
        pl = (
            inst(cat_, 1, 0, 0, 0) + inst(in_, i, 0, 1, 1) + inst(in_, v, 0, 0, 0)
            + inst(cat_, 3, 0, 0, 0) + inst(in_, v, 0, 0, 0) + inst(in_, i, 10, 2, 4) + inst(not_in, i, 100, 12, 14)
            + inst(cat_, 4, 0, 0, 0) + inst(in_, v, 0, 0, 0) + inst(in_, i, 10, 5, 9)
            + inst(or_, 0, 0, 0, 0) + inst(in_, v, 0, 0, 0) + inst(in_, i, 100, 12, 14)
        )
        for num, want in ((1, Category.ONE), (22, Category.FEW), (5, Category.MANY), (12, Category.MANY), ("1.5", Category.OTHER)):
            self.assertEqual(evaluate_category(pl, num), want, num)

        # fr: one: i = 0,1 (two ranges in one relation); ar: few: n % 100 = 3..10
        fr = inst(cat_, 1, 0, 0, 0) + inst(in_, i, 0, 0, 0) + inst(range_, i, 0, 1, 1)
        self.assertEqual(evaluate_category(fr, 0), Category.ONE)
        self.assertEqual(evaluate_category(fr, 2), Category.OTHER)
        ar = inst(cat_, 3, 0, 0, 0) + inst(in_, n, 100, 3, 10)
        self.assertEqual(evaluate_category(ar, 103), Category.FEW)
        self.assertEqual(evaluate_category(ar, 3.5), Category.OTHER)

    def test_xxhash64_bit_for_bit_parity(self):
        hello_hash = hash_key("", "hello_world")
        welcome_hash = hash_key("", "welcome_user")
        items_hash = hash_key("cart", "items_count")

        self.assertEqual(hello_hash, 0xFC8C54DFEA0CFE49)
        self.assertEqual(welcome_hash, 0xB02CE3D0247271AB)
        self.assertEqual(items_hash, 0x56D06FA4421DBC71)

    def test_bidi_parameter_isolation(self):
        # 1. With FlagBiDiAuto set (bit 2 = 0x0004)
        bidi_buf = bytearray(self.smo_bytes)
        flags = struct.unpack_from("<H", bidi_buf, 6)[0]
        struct.pack_into("<H", bidi_buf, 6, flags | Flags.BIDI_AUTO)

        bidi_catalog = Catalog(bidi_buf)
        res = bidi_catalog.t("welcome_user", {"name": "Alice"})
        self.assertEqual(res, "Welcome back, \u2068Alice\u2069!")

        # 2. Direct interpolate_variant with is_rtl=True
        isolated = bidi_catalog.interpolate_variant(224, {"name": "Bob"}, is_rtl=True)
        self.assertEqual(isolated, "Welcome back, \u2068Bob\u2069!")

    def test_lookup_static(self):
        cat = Catalog(self.smo_bytes)
        verba = Verba(cat)

        self.assertEqual(cat.lookup("", "hello_world"), "Hello, World!")
        self.assertEqual(verba.lookup("", "hello_world"), "Hello, World!")
        self.assertIsNone(cat.lookup("", "welcome_user"))
        self.assertIsNone(cat.lookup("", "unknown"))

    def test_from_file_and_load_file(self):
        cat = Catalog.from_file(SMO_PATH)
        self.assertEqual(cat.t("hello_world"), "Hello, World!")

        v = Verba()
        v.load_file(SMO_PATH)
        self.assertEqual(v.t("hello_world"), "Hello, World!")
        self.assertEqual(v.get_locale(), "en_US")
        self.assertEqual(v.locale, "en_US")
        v.locale = "fr_FR"
        self.assertEqual(v.locale, "fr_FR")

    def test_kwargs_and_options(self):
        v = Verba(self.smo_bytes)
        # Kwargs for args
        self.assertEqual(
            v.t("welcome_user", name="Alice"),
            "Welcome back, Alice!",
        )
        # Options in second positional arg
        self.assertEqual(
            v.t("items_count", {"count": 1}, {"context": "cart"}),
            "You have 1 item in your cart.",
        )
        # Kwargs count and context
        self.assertEqual(
            v.t("items_count", count=5, context="cart"),
            "You have 5 items in your cart.",
        )

    def test_cyclic_fallback_terminates(self):
        cyclic_buf = bytearray(self.smo_bytes)
        # Mutate fallback_idx of locale 0 (bytes 56..58) from 0xFFFF to 0x0000
        struct.pack_into("<H", cyclic_buf, 48, 0x0000)
        cat = Catalog(bytes(cyclic_buf))
        self.assertEqual(cat.t("missing_key"), "missing_key")


if __name__ == "__main__":
    unittest.main()
