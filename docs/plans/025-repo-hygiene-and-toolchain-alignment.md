# Plan 025: Restore Ignored Benchmark/Fixture Sources and Align Go/CI Toolchain

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- .gitignore go.mod package.json scripts/generate_golden_smo.py scripts/run_ci_checks.sh tests/test_ci_action.sh`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Blocker — unblocks `cargo test`, `make bench`, `verify_isomorphism.py`, and GitHub Actions CI)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: none
- **Category**: dx
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Currently, two overly broad patterns in `.gitignore` (`bench*` and `*.smo`) prevent critical source files (`runtime/rust/examples/bench.rs`, `runtime/core/tests/bench.c`, `runtime/js/test/bench.mjs`, `runtime/python/tests/bench.py`, `scripts/benchmark_runtimes.sh`) and the RTL test fixture (`testdata/fixtures/bidi.smo`) from being tracked in Git. Consequently, any clean clone, git worktree, or CI container fails immediately on `cargo test --manifest-path runtime/rust/Cargo.toml` (exit code 101: missing `examples/bench.rs`), `make -C runtime/core bench`, and `python3 tests/verify_isomorphism.py` (missing `bidi.smo`). Additionally, `go.mod` specifies `go 1.27.3` while `.github/workflows/ci.yml` installs `go-version: "1.22"`, and `scripts/run_ci_checks.sh` invokes `go build` after changing directory away from the Go module root without cleaning up `/tmp/verba_cli_*` binaries.

## Current state

- `.gitignore` (lines 26–29, 52–54):

  ```gitignore
  test_runtime
  runner
  bench*
  ...
  # Verba Binary & Cache Artifacts
  *.smo
  *.vmo
  ```

- `go.mod` (lines 1–4):

  ```go
  module github.com/MiloCasagrande/verba

  go 1.27.3
  ```

- `package.json` (lines 1–14):

  ```json
  {
    "name": "verba-dev-tools",
    "version": "1.0.0",
    "description": "Development tools for Verba",
    "private": true,
    "scripts": {
      "lint:md": "markdownlint-cli2 '**/*.md'",
      "format:md": "prettier --write '**/*.md'"
    },
    "devDependencies": {
      "markdownlint-cli2": "^0.24.0",
      "prettier": "^3.9.10"
    }
  }
  ```

- `scripts/generate_golden_smo.py` (lines 110–113, 333–342): `build_smo()` generates only `testdata/fixtures/minimal.smo` with `flags = 0`, and does not generate `testdata/fixtures/bidi.smo` (`flags = 0x0004`).
- `scripts/run_ci_checks.sh` (lines 12–28):

  ```bash
  cd "$TARGET_DIR"
  echo "==> Verba CI Verification: running in $(pwd)"
  ...
      echo "==> Building Verba CLI..."
      TEMP_CLI="$(mktemp /tmp/verba_cli_XXXXXX)"
      go build -o "$TEMP_CLI" "$REPO_ROOT/cmd/verba"
      CLI="$TEMP_CLI"
  ```

- `tests/test_ci_action.sh` (lines 15–17):

  ```bash
  echo "==> Compiling Verba CLI for CI test suite..."
  go build -o "$VERBA_BIN" "$REPO_ROOT/cmd/verba"
  ```

## Commands you will need

| Purpose                  | Command                                                                                 | Expected on success                         |
| :----------------------- | :-------------------------------------------------------------------------------------- | :------------------------------------------ |
| Generate golden fixtures | `python3 scripts/generate_golden_smo.py`                                                | exit 0, writes `minimal.smo` and `bidi.smo` |
| Run Go tests             | `go test -v ./...`                                                                      | exit 0, all pass                            |
| Run Rust tests           | `cargo test --manifest-path runtime/rust/Cargo.toml`                                    | exit 0, all pass                            |
| Run C tests & bench      | `make -C runtime/core test && make -C runtime/core bench && make -C runtime/core clean` | exit 0                                      |
| Run Action CI check      | `bash tests/test_ci_action.sh`                                                          | exit 0, 3 passed, 0 failed                  |
| Lint Markdown            | `npm run lint:md`                                                                       | exit 0, 0 errors                            |

## Scope

**In scope** (the only files you should modify or create):

- `.gitignore`
- `go.mod`
- `package.json`
- `scripts/generate_golden_smo.py`
- `testdata/fixtures/bidi.smo` (create/track)
- `runtime/core/tests/bench.c` (create/track)
- `runtime/rust/examples/bench.rs` (create/track)
- `runtime/js/test/bench.mjs` (create/track)
- `runtime/python/tests/bench.py` (create/track)
- `scripts/benchmark_runtimes.sh` (create/track)
- `scripts/run_ci_checks.sh`
- `tests/test_ci_action.sh`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- Any compiler or runtime implementation files (`internal/**`, `runtime/go/**`, `runtime/core/src/**`, `runtime/rust/src/**`, `runtime/js/src/**`, `runtime/python/verba/**`).

## Git workflow

- Branch: `advisor/025-repo-hygiene-and-toolchain`
- Commit message style: conventional commits (`fix(dx): restore ignored benchmark sources and align go.mod toolchain`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Fix `.gitignore` so benchmark sources and `testdata/fixtures/*.smo` are not ignored

In `.gitignore`, replace `bench*` on line 28 with `/runtime/core/bench` (the compiled C benchmark executable) and add `!testdata/fixtures/*.smo` after `*.smo`:

```gitignore
test_runtime
runner
/runtime/core/bench
```

and at the bottom of `.gitignore`:

```gitignore
# Verba Binary & Cache Artifacts
*.smo
!testdata/fixtures/*.smo
*.vmo
```

**Verify**: `git check-ignore runtime/rust/examples/bench.rs runtime/core/tests/bench.c testdata/fixtures/bidi.smo` $\rightarrow$ exits with code 1 (none of those paths are ignored).

### Step 2: Update `scripts/generate_golden_smo.py` to deterministically generate both `minimal.smo` and `bidi.smo`

In `scripts/generate_golden_smo.py`:

1. Change `def build_smo(flags: int = 0) -> bytes:` and pass `flags` as the 3rd field (`<4sHHHHIQQ`) in `struct.pack` (replacing hardcoded `0` at line 207).
2. In `main()`, write both `minimal.smo` (`build_smo(0)`) and `bidi.smo` (`build_smo(0x0004)`):

   ```python
   minimal_path = repo_root / "testdata" / "fixtures" / "minimal.smo"
   bidi_path = repo_root / "testdata" / "fixtures" / "bidi.smo"
   minimal_path.parent.mkdir(parents=True, exist_ok=True)

   minimal_bytes = build_smo(0)
   minimal_path.write_bytes(minimal_bytes)
   print(f"Generated golden sMO binary: {minimal_path} ({len(minimal_bytes)} bytes)")

   bidi_bytes = build_smo(0x0004)
   bidi_path.write_bytes(bidi_bytes)
   print(f"Generated golden BiDi sMO binary: {bidi_path} ({len(bidi_bytes)} bytes)")
   ```

Run `python3 scripts/generate_golden_smo.py`.

**Verify**: `python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo && python3 scripts/verify_smo_alignment.py testdata/fixtures/bidi.smo` $\rightarrow$ both exit 0 with `[SUCCESS]`.

### Step 3: Ensure all 5 benchmark files exist and are tracked

Create (if absent in worktree) and stage:

1. `runtime/core/tests/bench.c`: C benchmark measuring `verba_lookup` (10M iterations) and `verba_resolve` (2M iterations) against `../../testdata/fixtures/minimal.smo`.
2. `runtime/rust/examples/bench.rs`: Rust benchmark measuring `cat.lookup(None, "hello_world")` and `cat.resolve_str("items_count", Some("cart"), Some("count=5"))` against `testdata/fixtures/minimal.smo`.
3. `runtime/js/test/bench.mjs`: Node.js benchmark measuring `cat.lookup("", "hello_world")` and `cat.t("items_count", { count: 5 }, { context: "cart" })`.
4. `runtime/python/tests/bench.py`: Python benchmark measuring `cat.lookup("", "hello_world")` and `cat.t("items_count", {"count": 5}, context="cart")`.
5. `scripts/benchmark_runtimes.sh`: Executable bash script (`chmod +x`) running all 5 runtime benchmarks sequentially.

**Verify**: `cargo test --manifest-path runtime/rust/Cargo.toml` $\rightarrow$ exits 0 and runs all 8 Rust runtime integration tests.

### Step 4: Align `go.mod` version with CI and add `"workspaces"` to root `package.json`

1. In `go.mod`, change `go 1.27.3` to `go 1.22`.
2. In root `package.json`, add `"workspaces": ["runtime/js"]` so `npm install` at the repository root links `@verba/runtime` dependencies automatically.

**Verify**: `go mod verify && go test ./...` $\rightarrow$ exits 0.

### Step 5: Harden `scripts/run_ci_checks.sh` and `tests/test_ci_action.sh`

1. In `scripts/run_ci_checks.sh`:
   - Add a `TEMP_CLI=""` variable before step 1 and register `trap 'if [ -n "$TEMP_CLI" ]; then rm -f "$TEMP_CLI"; fi' EXIT` so temporary CLI binaries in `/tmp` are never leaked.
   - Change `go build -o "$TEMP_CLI" "$REPO_ROOT/cmd/verba"` to `(cd "$REPO_ROOT" && go build -o "$TEMP_CLI" ./cmd/verba)` so building works even after `cd "$TARGET_DIR"` has moved into an external directory.
2. In `tests/test_ci_action.sh`:
   - Change line 16 `go build -o "$VERBA_BIN" "$REPO_ROOT/cmd/verba"` to `(cd "$REPO_ROOT" && go build -o "$VERBA_BIN" ./cmd/verba)`.

**Verify**: `(repo=$PWD; cd /tmp && bash "$repo/tests/test_ci_action.sh")` $\rightarrow$ exits 0 with `Passed: 3, Failed: 0`.

## Test plan

- Run `cargo test --manifest-path runtime/rust/Cargo.toml` and confirm all 8 tests in `tests/test_runtime.rs` and unit tests in `src/cldr.rs` and `src/xxhash.rs` pass.
- Run `make -C runtime/core test && make -C runtime/core bench && make -C runtime/core clean` and confirm 23 C assertions pass and benchmark runs cleanly.
- Run `bash tests/test_ci_action.sh` from `/tmp` to confirm directory-independent execution and cleanup.

## Done criteria

- [ ] `git check-ignore runtime/rust/examples/bench.rs runtime/core/tests/bench.c runtime/js/test/bench.mjs runtime/python/tests/bench.py scripts/benchmark_runtimes.sh testdata/fixtures/bidi.smo` exits with code 1 (none ignored)
- [ ] `testdata/fixtures/bidi.smo` and all 5 benchmark files are tracked in git
- [ ] `grep "^go 1.22" go.mod` matches
- [ ] `cargo test --manifest-path runtime/rust/Cargo.toml` exits 0
- [ ] `bash tests/test_ci_action.sh` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if `go test ./...` fails after changing `go.mod` to `go 1.22`.
- Stop and report if `verify_smo_alignment.py` fails on either `minimal.smo` or `bidi.smo`.

## Maintenance notes

- Keep `.gitignore` binary rules scoped with leading slashes (e.g. `/verba`, `/runtime/core/bench`) so source files in subdirectories are never accidentally masked by binary ignore patterns.
