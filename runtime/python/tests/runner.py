#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: MPL-2.0

"""CLI test runner for Python Verba runtime."""

import json
import os
from pathlib import Path
import sys

# Ensure verba package is importable
repo_root = Path(__file__).resolve().parent.parent.parent.parent
sys.path.insert(0, str(repo_root / "runtime" / "python"))

from verba import Catalog


def main():
    if len(sys.argv) < 3:
        print("Usage: runner.py <smo_file> <cases_json>", file=sys.stderr)
        sys.exit(1)

    smo_path = sys.argv[1]
    cases_arg = sys.argv[2]

    # os.path.isfile returns False, not OSError, for long inline JSON.
    if os.path.isfile(cases_arg):
        cases = json.loads(Path(cases_arg).read_text(encoding="utf-8"))
    else:
        cases = json.loads(cases_arg)

    cat = Catalog.from_file(smo_path)
    results = []

    for c in cases:
        msgid = c["id"]
        ctx = c.get("context") or None
        args = c.get("args") or None
        res = cat.t(msgid, args, context=ctx)
        results.append(res)

    print(json.dumps(results, ensure_ascii=False))


if __name__ == "__main__":
    main()
