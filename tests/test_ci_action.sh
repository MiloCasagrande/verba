#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

# test_ci_action.sh — Tests the verba-action CI verification script locally.

set -e

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d /tmp/verba_ci_test_XXXXXX)"
VERBA_BIN="$TMP_DIR/verba"

cleanup() {
    rm -rf "$TMP_DIR"
}
trap cleanup EXIT

echo "=== Building Verba CLI for action tests ==="
(cd "$REPO_ROOT" && go build -o "$VERBA_BIN" ./cmd/verba)

echo "=== 1. Testing Valid Project ==="
VALID_DIR="$TMP_DIR/valid_project"
mkdir -p "$VALID_DIR/src" "$VALID_DIR/locales"

# Setup git repo for tracking
git -C "$VALID_DIR" init --quiet
git -C "$VALID_DIR" config user.email "test@example.com"
git -C "$VALID_DIR" config user.name "Tester"

cat << 'EOF' > "$VALID_DIR/verba.config.json"
{
  "sourceLocale": "en",
  "targetLocales": ["en"],
  "localesDir": "locales",
  "markers": ["_", "t"]
}
EOF

cat << 'EOF' > "$VALID_DIR/src/main.go"
package main

import "fmt"

func _(msg string) string { return msg }

func main() {
    fmt.Println(_("Hello, Action!"))
}
EOF

# Initial extraction and commit
(
    cd "$VALID_DIR"
    "$VERBA_BIN" extract
    "$VERBA_BIN" init en
    git add .
    git commit -m "initial commit" --quiet
)

# ponytail: pass VERBA_BIN="" in Test 1 to force run_ci_checks.sh fallback build + TEMP_CLI trap even if verba is on PATH
echo "Running CI checks on clean project..."
BEFORE_TEMP_COUNT=$(find "${TMPDIR:-/tmp}/" -maxdepth 1 -name 'verba_cli_*' 2>/dev/null | wc -l | tr -d ' ')
VERBA_BIN="" bash "$REPO_ROOT/scripts/run_ci_checks.sh" "$VALID_DIR" "true" "true"
AFTER_TEMP_COUNT=$(find "${TMPDIR:-/tmp}/" -maxdepth 1 -name 'verba_cli_*' 2>/dev/null | wc -l | tr -d ' ')
if [ "$BEFORE_TEMP_COUNT" -ne "$AFTER_TEMP_COUNT" ]; then
    echo "[FAIL] run_ci_checks.sh leaked a temporary /tmp/verba_cli_* binary!"
    exit 1
fi
echo "[PASS] Valid project passed CI checks."

export VERBA_BIN
export PATH="$(dirname "$VERBA_BIN"):$PATH"

echo "=== 2. Testing Out-of-Sync POT (Strict Mode) ==="
# Add a new string to source code without extracting
cat << 'EOF' >> "$VALID_DIR/src/main.go"
func another() {
    _("New untranslated string")
}
EOF
git -C "$VALID_DIR" add src/main.go
git -C "$VALID_DIR" commit -m "add string without extract" --quiet

# Now run CI checks with strict mode, expecting failure
set +e
bash "$REPO_ROOT/scripts/run_ci_checks.sh" "$VALID_DIR" "true" "true" > "$TMP_DIR/out_sync.log" 2>&1
STATUS=$?
set -e

if [ $STATUS -eq 0 ]; then
    echo "[FAIL] Expected CI checks to fail on out-of-sync POT, but it succeeded!"
    cat "$TMP_DIR/out_sync.log"
    exit 1
fi
echo "[PASS] Successfully detected out-of-sync POT in strict mode."

echo "=== 3. Testing Missing Variable Contract Violation ==="
CONTRACT_DIR="$TMP_DIR/contract_project"
mkdir -p "$CONTRACT_DIR/src" "$CONTRACT_DIR/locales"

git -C "$CONTRACT_DIR" init --quiet
git -C "$CONTRACT_DIR" config user.email "test@example.com"
git -C "$CONTRACT_DIR" config user.name "Tester"

cat << 'EOF' > "$CONTRACT_DIR/verba.config.json"
{
  "sourceLocale": "en",
  "targetLocales": ["en"],
  "localesDir": "locales",
  "markers": ["_", "t"]
}
EOF

cat << 'EOF' > "$CONTRACT_DIR/src/main.go"
package main

func _(msg string, args ...any) string { return msg }

func main() {
    // Call-site provides count and user
    _("Welcome {user}, count: {count}")
}
EOF

(
    cd "$CONTRACT_DIR"
    "$VERBA_BIN" extract
    # Create invalid PO where translation references undefined variable {$nonexistent}
    cat << 'PO' > locales/en.po
msgid ""
msgstr ""
"Content-Type: text/plain; charset=UTF-8\n"
"Language: en\n"

#, mf2-format
msgid "Welcome {user}, count: {count}"
msgstr "Welcome back, {$nonexistent}!"
PO
    git add .
    git commit -m "contract test" --quiet
)

set +e
bash "$REPO_ROOT/scripts/run_ci_checks.sh" "$CONTRACT_DIR" "false" "true" > "$TMP_DIR/contract.log" 2>&1
CONTRACT_STATUS=$?
set -e

if [ $CONTRACT_STATUS -eq 0 ]; then
    echo "[FAIL] Expected CI checks to fail on missing variable contract, but it succeeded!"
    cat "$TMP_DIR/contract.log"
    exit 1
fi
echo "[PASS] Successfully detected missing variable contract failure."

echo "=== ALL VERBA-ACTION LOCAL TESTS PASSED ==="
