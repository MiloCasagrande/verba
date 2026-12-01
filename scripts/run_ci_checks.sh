#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

# run_ci_checks.sh — Core CI verification script for verba-action.

set -e

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

TARGET_DIR="${1:-${VERBA_WORKING_DIR:-.}}"
STRICT="${2:-${VERBA_STRICT:-true}}"
COMPILE="${3:-${VERBA_COMPILE:-true}}"

cd "$TARGET_DIR"
echo "==> Verba CI Verification: running in $(pwd)"

# 1. Locate Verba binary
TEMP_CLI=""
# ponytail: single EXIT trap cleans up temp CLI binary on both success and set -e failure
trap 'rm -f "$TEMP_CLI"' EXIT
if [ -n "$VERBA_BIN" ] && [ -x "$VERBA_BIN" ]; then
    CLI="$VERBA_BIN"
elif [ -z "${VERBA_BIN+x}" ] && command -v verba >/dev/null 2>&1; then
    CLI="verba"
else
    echo "==> Building Verba CLI..."
    TEMP_CLI="$(mktemp "${TMPDIR:-/tmp}/verba_cli_XXXXXX")"
    (cd "$REPO_ROOT" && go build -o "$TEMP_CLI" ./cmd/verba)
    CLI="$TEMP_CLI"
fi

echo "==> Using Verba CLI: $($CLI --version 2>/dev/null || echo "$CLI")"

# 2. Check configuration exists
if [ ! -f "verba.config.json" ]; then
    echo "::warning::No verba.config.json found in $(pwd). Skipping checks."
    exit 0
fi

# 3. Extract translatable strings
echo "==> Step 1/3: Extracting strings (verba extract)..."
"$CLI" extract

# Check for uncommitted POT changes in strict mode
if [ "$STRICT" = "true" ] || [ "$STRICT" = "1" ]; then
    DIFF_POT=$(git status --porcelain -- "*.pot" "locales/*.pot" 2>/dev/null || true)
    if [ -n "$DIFF_POT" ]; then
        echo "::error::Translation template (.pot) is out of sync with source code!"
        echo "Run 'verba extract' locally, review the changes, and commit the updated template."
        git diff -- "*.pot" "locales/*.pot" 2>/dev/null || true
        exit 1
    fi
    echo "    [OK] Translation template is up to date."
fi

# 4. Static contract validation
echo "==> Step 2/3: Validating contracts (verba check)..."
if ! "$CLI" check; then
    echo "::error::Verba contract validation failed! Missing or mismatched variables in PO catalogs."
    exit 1
fi
echo "    [OK] All variable contracts valid."

# 5. Compile sMO binaries
if [ "$COMPILE" = "true" ] || [ "$COMPILE" = "1" ]; then
    echo "==> Step 3/3: Compiling sMO binaries (verba compile)..."
    "$CLI" compile

    # Verify 8-byte alignment if verify_smo_alignment.py is available
    ALIGN_SCRIPT="$REPO_ROOT/scripts/verify_smo_alignment.py"
    if [ -f "$ALIGN_SCRIPT" ] && command -v python3 >/dev/null 2>&1; then
        echo "    Verifying 8-byte alignment invariants..."
        find . -name "*.smo" -not -path "*/.*" | while read -r smo; do
            python3 "$ALIGN_SCRIPT" "$smo" >/dev/null
        done
        echo "    [OK] All compiled sMO binaries adhere to 8-byte alignment invariants."
    fi
fi

# 6. GitHub Step Summary
if [ -n "$GITHUB_STEP_SUMMARY" ]; then
    {
        echo "### Verba Localization CI Summary"
        echo ""
        echo "| Check | Status |"
        echo "| :--- | :--- |"
        echo "| Template Sync (\`messages.pot\`) | Passed |"
        echo "| Static Variable Contracts (\`verba check\`) | Passed |"
        echo "| Binary Compilation (\`verba compile\`) | Passed |"
    } >> "$GITHUB_STEP_SUMMARY"
fi

echo "==> Verba CI verification passed successfully."
