# Spec: Repository Hygiene & Toolchain Alignment (Plan 025)

## Objective

Restore clean-checkout and git-worktree reproducibility across all five Verba runtimes (`Go`, `Rust`, `C`, `JS/TS`, `Python`) and CI scripts by fixing overly broad `.gitignore` rules, deterministically generating both golden `sMO` binary fixtures (`minimal.smo` and `bidi.smo`), tracking existing benchmark sources, aligning `.github/workflows/ci.yml` and `go.mod` on `Go 1.27`, and hardening CI shell scripts against working-directory changes and `/tmp` binary leaks.

## Tech Stack

- **Go**: `1.27` (`go.mod` and `.github/workflows/ci.yml` aligned to `1.27`; standard library + `cespare/xxhash/v2` and `spf13/cobra`)
- **Python**: `3.x` standard library (`struct`, `pathlib`) for `scripts/generate_golden_smo.py` and `scripts/verify_smo_alignment.py`
- **Rust**: Cargo (`edition = "2021"`, `runtime/rust/Cargo.toml`)
- **C**: C99 (`runtime/core/Makefile`)
- **Node.js / npm**: `prettier` `^3.9.10`, `markdownlint-cli2` `^0.24.0`
- **Shell**: POSIX/Bash (`scripts/run_ci_checks.sh`, `tests/test_ci_action.sh`, `scripts/benchmark_runtimes.sh`)

## Commands

```bash
# Generate and verify 8-byte alignment of golden sMO binary fixtures
python3 scripts/generate_golden_smo.py
python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo
python3 scripts/verify_smo_alignment.py testdata/fixtures/bidi.smo

# Verify no benchmark sources or golden fixtures are ignored by Git
! git check-ignore -q \
  runtime/rust/examples/bench.rs \
  runtime/core/tests/bench.c \
  runtime/js/test/bench.mjs \
  runtime/python/tests/bench.py \
  scripts/benchmark_runtimes.sh \
  testdata/fixtures/minimal.smo \
  testdata/fixtures/bidi.smo

# Run Go, Rust, and C test suites & benchmarks
go mod verify && go test -v ./...
cargo test --manifest-path runtime/rust/Cargo.toml
make -C runtime/core test && make -C runtime/core bench && make -C runtime/core clean

# Run CI Action verification from outside the repo root
(repo=$PWD; cd /tmp && bash "$repo/tests/test_ci_action.sh")

# Format and lint Markdown documentation
npm run format:md
npm run lint:md
```

## Project Structure

```text
.gitignore                         → Scoped binary ignores (bench_bin) and !testdata/fixtures/*.smo exception
.github/workflows/ci.yml           → GitHub Actions workflow aligned to go-version: "1.27"
go.mod                             → Go module definition (go 1.27.3)
scripts/
  generate_golden_smo.py           → Deterministic generator for minimal.smo (flags=0x0000) and bidi.smo (flags=0x0004)
  verify_smo_alignment.py          → 8-byte alignment & 32-byte header verifier
  run_ci_checks.sh                 → CI entrypoint script (subshell cd for go build + EXIT trap for temp binary)
  benchmark_runtimes.sh            → Cross-runtime benchmark runner (tracked in Git)
testdata/fixtures/
  minimal.smo                      → 288-byte golden fixture (flags=0x0000)
  bidi.smo                         → 288-byte golden BiDi fixture (flags=0x0004)
runtime/
  core/tests/bench.c               → C99 benchmark source (tracked in Git)
  rust/examples/bench.rs           → Cargo benchmark example (tracked in Git; required by Cargo.toml [[example]])
  js/test/bench.mjs                → Node.js benchmark script (tracked in Git)
  python/tests/bench.py            → Python benchmark script (tracked in Git)
tests/
  test_ci_action.sh                → Integration test for scripts/run_ci_checks.sh
```

## Code Style

Following **ponytail (`full`)** mode — build the minimum that works using standard library primitives, zero unrequested abstractions, and explicit `ponytail:` comments on intentional simplifications:

```python
# scripts/generate_golden_smo.py
def build_smo(flags: int = 0) -> bytes:
    ...
    header = struct.pack(
        "<4sHHHHIQQ",
        b"VERB",
        1,
        flags,
        1,
        0,
        32,
        cldr_table_offset,
        locale_dir_offset,
    )
    ...

def main() -> int:
    fixtures_dir = Path(__file__).resolve().parent.parent / "testdata" / "fixtures"
    fixtures_dir.mkdir(parents=True, exist_ok=True)

    # ponytail: loop over (filename, flags) pairs instead of duplicating file-write boilerplate
    for name, flags in (("minimal.smo", 0x0000), ("bidi.smo", 0x0004)):
        out = fixtures_dir / name
        data = build_smo(flags)
        out.write_bytes(data)
        print(f"Generated golden sMO binary: {out} ({len(data)} bytes)")
    return 0
```

```bash
# scripts/run_ci_checks.sh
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
```

## Testing Strategy

- **Golden Fixture Verification**: `python3 scripts/verify_smo_alignment.py` validates the 32-byte `VERB` header, Little-Endian fields, and `offset % 8 == 0` alignment on both `minimal.smo` and `bidi.smo`, plus byte-level equality (`len == 288`, `minimal.smo[6] == 0x00`, `bidi.smo[6] == 0x04`).
- **Git Ignore Regression Check**: `git check-ignore` confirms none of the 5 benchmark files or `testdata/fixtures/*.smo` are ignored, while `runtime/core/bench_bin` (compiled C binary) and arbitrary `locales/*.smo` remain ignored.
- **Rust & C Target Compilation**: `cargo test --manifest-path runtime/rust/Cargo.toml` verifies `examples/bench.rs` resolves and all 8 integration tests + unit tests pass; `make -C runtime/core test && make -C runtime/core bench && make -C runtime/core clean` verifies C compilation and cleanup.
- **Directory-Independent CI Execution & Leak Check**: Run `tests/test_ci_action.sh` from `/tmp` and verify zero leftover `/tmp/verba_cli_*` files remain after completion.
- **Markdown Gate**: `npm run format:md` and `npm run lint:md` must exit `0` with `0` errors.

## Boundaries

- **Always do:**
  - Run `python3 scripts/verify_smo_alignment.py` on generated `.smo` fixtures.
  - Run `npm run format:md`, `npm run lint:md`, and `go test -v ./...` before concluding.
  - Stage existing benchmark files on disk (`bench.c`, `bench.rs`, `bench.mjs`, `bench.py`, `benchmark_runtimes.sh`) directly rather than rewriting them.
- **Ask first:**
  - Adding new jobs to `.github/workflows/ci.yml` (deferred to Plan 026; Plan 025 only bumps `go-version` to `"1.27"`).
- **Never do:**
  - Touch compiler (`internal/**`) or runtime library source code (`runtime/*/src/**`, `runtime/go/*.go`, `runtime/python/verba/**`) in this plan.
  - Modify root `package.json` to add npm workspaces (rejected as YAGNI).
  - Leave temporary `/tmp/verba_cli_*` binaries behind after running CI scripts.

## Success Criteria

1. `git check-ignore runtime/rust/examples/bench.rs runtime/core/tests/bench.c runtime/js/test/bench.mjs runtime/python/tests/bench.py scripts/benchmark_runtimes.sh testdata/fixtures/minimal.smo testdata/fixtures/bidi.smo` exits with code `1` (none ignored), while `git check-ignore runtime/core/bench_bin locales/en.smo` exits with code `0` (both ignored).
2. `python3 scripts/generate_golden_smo.py` deterministically writes both `testdata/fixtures/minimal.smo` (288 bytes, `flags=0x0000`) and `testdata/fixtures/bidi.smo` (288 bytes, `flags=0x0004`), and both pass `scripts/verify_smo_alignment.py`.
3. `git ls-files` includes `testdata/fixtures/bidi.smo`, `runtime/core/tests/bench.c`, `runtime/rust/examples/bench.rs`, `runtime/js/test/bench.mjs`, `runtime/python/tests/bench.py`, and `scripts/benchmark_runtimes.sh`.
4. `.github/workflows/ci.yml` specifies `go-version: "1.27"` matching local `go 1.27.3` in `go.mod`, and `go test -v ./...` passes.
5. `cargo test --manifest-path runtime/rust/Cargo.toml` exits `0` (all tests and `bench` example target compile cleanly).
6. `(repo=$PWD; cd /tmp && bash "$repo/tests/test_ci_action.sh")` exits `0` (`Passed: 3, Failed: 0`) and leaves zero new `/tmp/verba_cli_*` files behind.
7. `npm run format:md && npm run lint:md` exits `0` with `0` errors.

## Open Questions

None — resolved (`go-version` bumped to `1.27`, `package.json` workspaces omitted per YAGNI).
