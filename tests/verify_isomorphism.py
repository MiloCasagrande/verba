#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

"""
verify_isomorphism.py — Automated Cross-Runtime Isomorphism Verification Suite.

Executes identical test vectors against all five zero-parser Verba runtimes:
  1. Go
  2. JavaScript (Node.js ESM)
  3. Python
  4. Rust
  5. C (C99 Native Core)

Asserts 100% bit-for-bit UTF-8 identity across all language implementations.
"""

import json
import os
from pathlib import Path
import shlex
import subprocess
import sys
import tempfile


REPO_ROOT = Path(__file__).resolve().parent.parent


def run_command(cmd, cwd=REPO_ROOT):
    if isinstance(cmd, list):
        cmd = " ".join(shlex.quote(str(arg)) for arg in cmd)
    res = subprocess.run(cmd, shell=True, cwd=cwd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    if res.returncode != 0:
        print(f"Command failed: {cmd}\nStderr: {res.stderr}\nStdout: {res.stdout}", file=sys.stderr)
        sys.exit(1)
    return res.stdout.strip()


def build_prerequisites():
    print("[1/4] Building runtime runners and prerequisites...")
    # Build Verba CLI compiler
    run_command("go build -o bin/verba ./cmd/verba")
    # Build C runner
    run_command("make -C runtime/core runner")
    # Build Rust runner example
    run_command("cargo build --manifest-path runtime/rust/Cargo.toml --example runner --quiet")
    # Build JS runtime dist if missing
    if not (REPO_ROOT / "runtime" / "js" / "dist" / "index.js").exists():
        run_command("npm run --prefix runtime/js build")
    print("      All runners compiled successfully.")


def run_runtime(runner_type, smo_path, cases_json_str):
    if runner_type == "Python":
        cmd = ["python3", str(REPO_ROOT / "runtime" / "python" / "tests" / "runner.py"), str(smo_path), cases_json_str]
    elif runner_type == "JavaScript":
        cmd = ["node", str(REPO_ROOT / "runtime" / "js" / "test" / "runner.mjs"), str(smo_path), cases_json_str]
    elif runner_type == "Go":
        cmd = ["go", "run", str(REPO_ROOT / "runtime" / "go" / "cmd" / "testrunner" / "main.go"), str(smo_path), cases_json_str]
    elif runner_type == "Rust":
        cmd = [str(REPO_ROOT / "runtime" / "rust" / "target" / "debug" / "examples" / "runner"), str(smo_path), cases_json_str]
    elif runner_type == "C":
        cmd = [str(REPO_ROOT / "runtime" / "core" / "runner"), str(smo_path), cases_json_str]
    else:
        raise ValueError(f"Unknown runner: {runner_type}")

    proc = subprocess.run(cmd, stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True)
    if proc.returncode != 0:
        print(f"Error running {runner_type} runner:\n{proc.stderr}", file=sys.stderr)
        sys.exit(1)

    try:
        return json.loads(proc.stdout.strip())
    except json.JSONDecodeError as err:
        print(f"Invalid JSON output from {runner_type} runner:\n{proc.stdout}\nError: {err}", file=sys.stderr)
        sys.exit(1)


def main():
    print("=" * 60)
    print(" Verba Cross-Runtime Isomorphism Verification Suite")
    print("=" * 60)

    verba_bin = REPO_ROOT / "bin" / "verba"
    total_assertions = 0
    runtimes = ["Go", "JavaScript", "Python", "Rust", "C"]

    try:
        build_prerequisites()

        vectors_path = REPO_ROOT / "tests" / "isomorphism" / "vectors.json"
        if not vectors_path.exists():
            print(f"Missing vectors file: {vectors_path}", file=sys.stderr)
            sys.exit(1)

        with open(vectors_path, "r", encoding="utf-8") as f:
            vectors_data = json.load(f)

        print(f"\n[2/4] Executing test vectors across {len(runtimes)} runtimes: {', '.join(runtimes)}")

        for suite in vectors_data["suites"]:
            suite_name = suite["name"]
            smo_file = REPO_ROOT / suite["smo"]
            cases = suite["cases"]
            cases_json_str = json.dumps(cases)

            print(f"\n  Suite: '{suite_name}' ({len(cases)} cases) -> {smo_file.name}")

            runtime_outputs = {}
            for rt in runtimes:
                runtime_outputs[rt] = run_runtime(rt, smo_file, cases_json_str)

            # Verify bit-for-bit parity
            for i, case in enumerate(cases):
                expected = case["expected"]
                case_id = case["id"]
                case_args = case.get("args", {})
                desc = f"{case_id} (args: {case_args})"

                for rt in runtimes:
                    got = runtime_outputs[rt][i]
                    if got != expected:
                        print(f"\n[FAIL] Isomorphism mismatch in suite '{suite_name}', case '{desc}'!", file=sys.stderr)
                        print(f"  Runtime:  {rt}", file=sys.stderr)
                        print(f"  Expected: {expected!r} (bytes: {expected.encode('utf-8')})", file=sys.stderr)
                        print(f"  Got:      {got!r} (bytes: {got.encode('utf-8')})", file=sys.stderr)
                        sys.exit(1)
                    total_assertions += 1

                print(f"    [OK] {desc:<45} -> {expected!r}")

        print("\n[2b/4] Verifying Compiler-Generated sMO Isomorphism (PO -> verba compile -> 5 Runtimes)")
        with tempfile.TemporaryDirectory() as tmpdir:
            tmp_path = Path(tmpdir)
            locales_dir = tmp_path / "locales"
            locales_dir.mkdir(parents=True, exist_ok=True)

            (tmp_path / "verba.config.json").write_text(
                json.dumps({
                    "sourceLocale": "en",
                    "targetLocales": ["en"],
                    "localesDir": "locales",
                }),
                encoding="utf-8",
            )

            po_content = '''msgid ""
msgstr ""
"Language: en\\n"
"Content-Type: text/plain; charset=UTF-8\\n"
"Plural-Forms: nplurals=2; plural=(n != 1);\\n"

msgid "nav_home"
msgstr "Home Page"

msgctxt "menu"
msgid "open"
msgstr "Open File"

msgid "greeting"
msgstr "Hello, { $user }!"

msgid "files_count"
msgid_plural "files_count_plural"
msgstr[0] "One file"
msgstr[1] "{ $count } files"

#, mf2-format
msgid "tasks_status"
msgstr ""
".match $count\\n"
"0 {{No tasks}}\\n"
"one {{1 task}}\\n"
"* {{{ $count } tasks}}"
'''
            (locales_dir / "en.po").write_text(po_content, encoding="utf-8")


            # Plural rules, named variables, and exact matches across locales
            extra_catalogs = {
                "ru": ('''msgid ""
msgstr ""
"Language: ru\\n"
"Plural-Forms: nplurals=3; plural=(n%10==1 && n%100!=11 ? 0 : n%10>=2 && n%10<=4 && (n%100<10 || n%100>=20) ? 1 : 2);\\n"

msgid "file_count"
msgid_plural "file_count_plural"
msgstr[0] "{count} файл"
msgstr[1] "{count} файла"
msgstr[2] "{count} файлов"
''', [
                    {"id": "file_count", "context": "", "args": {"count": n}, "expected": want}
                    for n, want in (("1", "1 файл"), ("3", "3 файла"), ("5", "5 файлов"), ("11", "11 файлов"), ("21", "21 файл"), ("22", "22 файла"))
                ]),
                "pl": ('''msgid ""
msgstr ""
"Language: pl\\n"

#, mf2-format
msgid "file_count"
msgstr ""
".match $count\\n"
"0 {{Brak plików}}\\n"
"one {{{$count} plik}}\\n"
"few {{{$count} pliki}}\\n"
"many {{{$count} plików}}\\n"
"* {{{$count} pliku}}"

msgid "transfer"
msgstr "{user} wysłał {item} do {target}"
''', [
                    {"id": "file_count", "context": "", "args": {"count": n}, "expected": want}
                    for n, want in (("0", "Brak plików"), ("1", "1 plik"), ("3", "3 pliki"), ("5", "5 plików"), ("12", "12 plików"), ("22", "22 pliki"), ("1.5", "1.5 pliku"))
                ] + [
                    {"id": "transfer", "context": "", "args": {"user": "Ann", "item": "book", "target": "Bob"}, "expected": "Ann wysłał book do Bob"},
                ]),
                "ar": ('''msgid ""
msgstr ""
"Language: ar\\n"

#, mf2-format
msgid "file_count"
msgstr ""
".match $count\\n"
"zero {{zero}}\\n"
"one {{one}}\\n"
"two {{two}}\\n"
"few {{few {$count}}}\\n"
"many {{many {$count}}}\\n"
"* {{other {$count}}}"
''', [
                    {"id": "file_count", "context": "", "args": {"count": n}, "expected": want}
                    for n, want in (("0", "zero"), ("1", "one"), ("2", "two"), ("3", "few \u20683\u2069"), ("11", "many \u206811\u2069"), ("100", "other \u2068100\u2069"))
                ]),
            }
            for loc, (po_text, _) in extra_catalogs.items():
                (locales_dir / f"{loc}.po").write_text(po_text, encoding="utf-8")
            run_command([str(verba_bin), "compile"], cwd=tmp_path)

            compiled_smo = locales_dir / "en.smo"
            run_command([sys.executable, str(REPO_ROOT / "scripts" / "verify_smo_alignment.py"), str(compiled_smo)])

            # ponytail: use brace-free msgid ("files_count") because runtime/core/tests/runner.c
            # uses strchr(cur, '}') until Plan 035 (BUG-08) upgrades its JSON brace parser.
            compiled_cases = [
                {"id": "nav_home", "context": "", "args": {}, "expected": "Home Page"},
                {"id": "open", "context": "menu", "args": {}, "expected": "Open File"},
                {"id": "greeting", "context": "", "args": {"user": "Ada"}, "expected": "Hello, Ada!"},
                {"id": "files_count", "context": "", "args": {"count": "1"}, "expected": "One file"},
                {"id": "files_count", "context": "", "args": {"count": "4"}, "expected": "4 files"},
                {"id": "tasks_status", "context": "", "args": {"count": "1"}, "expected": "1 task"},
                {"id": "tasks_status", "context": "", "args": {"count": "7"}, "expected": "7 tasks"},
            ]
            compiled_cases_json = json.dumps(compiled_cases)

            compiled_outputs = {}
            for rt in runtimes:
                compiled_outputs[rt] = run_runtime(rt, compiled_smo, compiled_cases_json)

            for i, case in enumerate(compiled_cases):
                expected = case["expected"]
                desc = f"{case['id']} (args: {case.get('args', {})})"
                for rt in runtimes:
                    got = compiled_outputs[rt][i]
                    if got != expected:
                        print(f"\n[FAIL] Compiler-generated sMO mismatch in {rt} for '{desc}': expected {expected!r}, got {got!r}", file=sys.stderr)
                        sys.exit(1)
                    total_assertions += 1
                print(f"    [OK] [compiled] {desc:<38} -> {expected!r}")

            for loc, (_, loc_cases) in extra_catalogs.items():
                loc_smo = locales_dir / f"{loc}.smo"
                run_command([sys.executable, str(REPO_ROOT / "scripts" / "verify_smo_alignment.py"), str(loc_smo)])
                loc_outputs = {rt: run_runtime(rt, loc_smo, json.dumps(loc_cases)) for rt in runtimes}
                for i, case in enumerate(loc_cases):
                    desc = f"{loc} {case['id']} (args: {case['args']})"
                    for rt in runtimes:
                        got = loc_outputs[rt][i]
                        if got != case["expected"]:
                            print(f"\n[FAIL] Compiler-generated sMO mismatch in {rt} for '{desc}': expected {case['expected']!r}, got {got!r}", file=sys.stderr)
                            sys.exit(1)
                        total_assertions += 1
                    print(f"    [OK] [compiled] {desc:<38} -> {case['expected']!r}")
    finally:
        print("\n[3/4] Cleaning build artifacts...")
        run_command("make -C runtime/core clean")
        if verba_bin.exists():
            verba_bin.unlink()

    print("\n[4/4] Summary")
    print(f"  Total test assertions: {total_assertions}")
    print(f"  Runtimes verified:     {len(runtimes)} (Go, JavaScript, Python, Rust, C)")
    print(f"  Result:                100% BIT-FOR-BIT ISOMORPHISM CONFIRMED.")
    print("=" * 60)
    return 0


if __name__ == "__main__":
    sys.exit(main())
