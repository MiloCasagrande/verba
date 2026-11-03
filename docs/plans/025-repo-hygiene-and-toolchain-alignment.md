# Plan 025: Restore Ignored Benchmark/Fixture Sources and Align Go/CI Toolchain

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Approved Spec**: [`docs/specs/025-repo-hygiene-and-toolchain-alignment.md`](../specs/025-repo-hygiene-and-toolchain-alignment.md)
>
> **Drift check (run first)**: `git diff --stat 42762dc..HEAD -- .gitignore .github/workflows/ci.yml scripts/generate_golden_smo.py scripts/run_ci_checks.sh tests/test_ci_action.sh`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Blocker — unblocks `cargo test`, `make bench`, `verify_isomorphism.py`, and GitHub Actions CI)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: none
- **Category**: dx
- **Planned at**: commit `42762dc`, 2026-11-03

## Overview & Architecture Decisions

1. **Scoped Binary Ignores (`.gitignore`)**: Replace `bench*` with `/runtime/core/bench` and add `!testdata/fixtures/*.smo` after `*.smo` so the 5 existing benchmark scripts (`bench.rs`, `bench.c`, `bench.mjs`, `bench.py`, `benchmark_runtimes.sh`) and `bidi.smo` are tracked by Git without rewriting any benchmark code (`ponytail: full`).
2. **Deterministic Golden Fixture Loop (`scripts/generate_golden_smo.py`)**: Parameterize `build_smo(flags: int = 0) -> bytes` and loop over `(("minimal.smo", 0x0000), ("bidi.smo", 0x0004))` in `main()`.
3. **Go 1.27 Alignment (`.github/workflows/ci.yml`)**: Bump `go-version: "1.22"` to `go-version: "1.27"` in `.github/workflows/ci.yml` to match `go.mod` (`go 1.27.3`). Skip modifying root `package.json` (no npm workspaces needed; YAGNI).
4. **Subshell Build & Cleanup Trap (`scripts/run_ci_checks.sh`, `tests/test_ci_action.sh`)**: Wrap `go build` in `(cd "$REPO_ROOT" && ...)` so execution succeeds regardless of working directory, and register `trap 'rm -f "$TEMP_CLI"' EXIT` to prevent `/tmp/verba_cli_*` leaks.

## Dependency Graph

```text
Task 1: .gitignore scoping & git staging of 5 benchmark files
  │
  ├──► Task 2: Golden fixture generator (minimal.smo + bidi.smo) & staging
  │
  └──► Task 3: Go 1.27 CI alignment & CI script cwd/trap hardening
```

---

## Task List

### Phase 1: Repository Ignore Rules & Golden Fixtures

## Task 1: Scope `.gitignore` and stage existing benchmark files

**Description:** Replace the wildcard `bench*` ignore rule with `/runtime/core/bench`, un-ignore `testdata/fixtures/*.smo`, and stage the 5 existing benchmark files (`runtime/core/tests/bench.c`, `runtime/rust/examples/bench.rs`, `runtime/js/test/bench.mjs`, `runtime/python/tests/bench.py`, `scripts/benchmark_runtimes.sh`) directly from disk without rewriting them.

**Acceptance criteria:**

- [x] `.gitignore` replaces `bench*` with `/runtime/core/bench` and adds `!testdata/fixtures/*.smo` under `*.smo`.
- [x] `git check-ignore runtime/rust/examples/bench.rs runtime/core/tests/bench.c runtime/js/test/bench.mjs runtime/python/tests/bench.py scripts/benchmark_runtimes.sh testdata/fixtures/minimal.smo testdata/fixtures/bidi.smo` exits with code `1` (none ignored).
- [x] `git check-ignore runtime/core/bench locales/en.smo` exits with code `0` (both ignored).
- [x] All 5 benchmark files are staged in Git (`git ls-files` lists all 5).

**Verification:**

- [x] Tests pass: `cargo test --manifest-path runtime/rust/Cargo.toml`
- [x] Build succeeds: `make -C runtime/core test && make -C runtime/core bench && make -C runtime/core clean`
- [x] Manual check: `git status -s` shows the 5 benchmark files staged.

**Dependencies:** None

**Files likely touched:**

- `.gitignore`
- `runtime/core/tests/bench.c`
- `runtime/rust/examples/bench.rs`
- `runtime/js/test/bench.mjs`
- `runtime/python/tests/bench.py`
- `scripts/benchmark_runtimes.sh`

**Estimated scope:** Medium (6 files; 1 edited, 5 existing files staged)

---

## Task 2: Parameterize `scripts/generate_golden_smo.py` to emit `minimal.smo` and `bidi.smo`

**Description:** Update `build_smo(flags: int = 0) -> bytes` in `scripts/generate_golden_smo.py` to pack `flags` into header offset 6 (`<4sHHHHIQQ`), loop over `(("minimal.smo", 0x0000), ("bidi.smo", 0x0004))` in `main()`, regenerate both fixtures, and stage `testdata/fixtures/bidi.smo`.

**Acceptance criteria:**

- [x] `build_smo(flags: int = 0) -> bytes` passes `flags` to `struct.pack("<4sHHHHIQQ", ...)`.
- [x] `python3 scripts/generate_golden_smo.py` writes both `testdata/fixtures/minimal.smo` (288 bytes, byte 6 = `0x00`) and `testdata/fixtures/bidi.smo` (288 bytes, byte 6 = `0x04`).
- [x] `testdata/fixtures/bidi.smo` is staged in Git.

**Verification:**

- [x] Tests pass: `python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo && python3 scripts/verify_smo_alignment.py testdata/fixtures/bidi.smo`
- [x] Build succeeds: `go test -v ./runtime/go/...`
- [x] Manual check: `git ls-files testdata/fixtures/bidi.smo` outputs `testdata/fixtures/bidi.smo`.

**Dependencies:** Task 1

**Files likely touched:**

- `scripts/generate_golden_smo.py`
- `testdata/fixtures/bidi.smo`

**Estimated scope:** Small (2 files)

---

### Checkpoint: After Tasks 1–2

- [x] All 5 benchmark files and `testdata/fixtures/bidi.smo` are tracked in Git
- [x] `cargo test --manifest-path runtime/rust/Cargo.toml` passes all 8 integration tests and unit tests
- [x] Both `minimal.smo` and `bidi.smo` pass `scripts/verify_smo_alignment.py`

---

### Phase 2: Toolchain Alignment & CI Script Hardening

## Task 3: Bump `.github/workflows/ci.yml` to Go 1.27 and harden CI shell scripts

**Description:** Update `.github/workflows/ci.yml` `go-version` from `"1.22"` to `"1.27"` (matching `go.mod`), wrap `go build` in `(cd "$REPO_ROOT" && go build ... ./cmd/verba)` in both `scripts/run_ci_checks.sh` and `tests/test_ci_action.sh`, register `trap 'rm -f "$TEMP_CLI"' EXIT` in `scripts/run_ci_checks.sh`, and mark Plan 025 `DONE` in `docs/plans/README.md`.

**Acceptance criteria:**

- [x] `.github/workflows/ci.yml` uses `go-version: "1.27"` in both `test-go` and `verba-action-check`.
- [x] `scripts/run_ci_checks.sh` registers `trap 'rm -f "$TEMP_CLI"' EXIT` and builds `./cmd/verba` inside `(cd "$REPO_ROOT" && ...)`.
- [x] `tests/test_ci_action.sh` builds `./cmd/verba` inside `(cd "$REPO_ROOT" && ...)` and passes when invoked from `/tmp`.
- [x] `docs/plans/README.md` status row for Plan `025` is updated to `DONE`.

**Verification:**

- [x] Tests pass: `(repo=$PWD; cd /tmp && bash "$repo/tests/test_ci_action.sh")` exits `0` (`Passed: 3, Failed: 0`)
- [x] Build succeeds: `go test -v ./...`
- [x] Manual check: `npm run format:md && npm run lint:md` exits `0` with `0` errors.

**Dependencies:** Task 1, Task 2

**Files likely touched:**

- `.github/workflows/ci.yml`
- `scripts/run_ci_checks.sh`
- `tests/test_ci_action.sh`
- `docs/plans/README.md`

**Estimated scope:** Medium (4 files)

---

### Checkpoint: Complete

- [x] All acceptance criteria across Tasks 1–3 met
- [x] `npm run format:md && npm run lint:md` exits `0`
- [x] Ready for review

## Risks and Mitigations

| Risk                                                                         | Impact | Mitigation                                                                                        |
| :--------------------------------------------------------------------------- | :----- | :------------------------------------------------------------------------------------------------ |
| `make -C runtime/core bench` leaves compiled `runtime/core/bench` binary     | Low    | Scoped `/runtime/core/bench` rule in `.gitignore` + always run `make -C runtime/core clean`.      |
| `set -e` in `scripts/run_ci_checks.sh` exits early on negative CI test cases | Med    | `trap 'rm -f "$TEMP_CLI"' EXIT` runs unconditionally on shell exit, preventing `/tmp` file leaks. |

## STOP conditions

- Stop and report if `verify_smo_alignment.py` fails on either `minimal.smo` or `bidi.smo`.
- Stop and report if `cargo test --manifest-path runtime/rust/Cargo.toml` or `go test -v ./...` fails.
