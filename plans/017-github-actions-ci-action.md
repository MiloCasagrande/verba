# Plan 017: GitHub Actions CI Action (`verba-action`)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Create a turnkey, production-grade GitHub Action (`action.yml`) and CI verification workflow that automates extraction, catalog synchronization check, static contract validation (`verba check`), and AOT binary compilation in pull requests.

**Architecture:** A GitHub Composite Action (`action.yml`) encapsulating the Verba CLI lifecycle. Detects out-of-sync translation templates (`messages.pot`), missing/mismatched message variables, and corrupted or unaligned binary files before code can be merged into main branches.

**Tech Stack:** GitHub Actions (Composite Actions), Go, Bash, Python (alignment verification).

**Spec:** [`docs/specs/extraction_engine.md`](../docs/specs/extraction_engine.md), [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md).

---

## Global Constraints

- Action must run cleanly on both `ubuntu-latest` and `macos-latest` runners.
- Must provide clear, actionable error messages in GitHub Actions job summaries if variables are missing in PO files or if POT is out of date.
- Zero required third-party action dependencies beyond standard `actions/setup-go`.

---

## Status

- **Priority**: P1 (Roadmap Task 3.2)
- **Effort**: S (half-day)
- **Risk**: LOW
- **Depends on**: plans/005-go-cli-scaffolding-cross-compile.md, plans/010-static-contract-checker-cli.md
- **Category**: tooling
- **Planned at**: commit `d6ac6c8`, 2026-10-30

## Commands you will need

| Purpose         | Command                            | Expected on success    |
| :-------------- | :--------------------------------- | :--------------------- |
| Test action CLI | `go test -v ./internal/cli/...`    | all tests pass, exit 0 |
| Action dry-run  | `./scripts/test_action_locally.sh` | passes cleanly, exit 0 |
| Lint markdown   | `npm run lint:md`                  | exit 0, 0 issues       |

## Scope

**In scope**:

- `action.yml`: Composite GitHub Action definition with configurable inputs (`working-directory`, `check-strict`, `compile`).
- `scripts/run_ci_checks.sh`: Core execution script driving extract, check, and compile in CI.
- `tests/test_ci_action.sh`: Test script verifying that out-of-sync POT or contract violation fails the action with exit code 1.
- Updated `.github/workflows/ci.yml`: Integrating `verba-action` into the repository's own CI pipeline.

**Out of scope**:

- External marketplace branding graphics (Phase 4).

## Git workflow

- Branch: `advisor/017-github-actions-ci-action`
- Commit message: `feat(ci): implement verba-action GitHub Action for automated localization hygiene`

## Implementation Steps

### Step 1: RED — Write Action Local Test Script

Create `tests/test_ci_action.sh`:

- Generates a dummy project with a missing variable in a PO file.
- Runs `scripts/run_ci_checks.sh` and asserts it fails with exit code 1.
- Generates a valid project and asserts `scripts/run_ci_checks.sh` succeeds with exit code 0.

Run test:

```bash
bash tests/test_ci_action.sh
```

**Verify**: Fails because scripts do not exist yet.

### Step 2: GREEN — Implement `scripts/run_ci_checks.sh` and `action.yml`

Create `scripts/run_ci_checks.sh`:

1. Builds or locates `verba` binary.
2. Runs `verba extract`. If git diff detects uncommitted changes in POT and strict mode is on, exits with descriptive error.
3. Runs `verba check`. If contract checker reports error, exits with error.
4. Runs `verba compile`. Verifies all generated `.smo` files pass `scripts/verify_smo_alignment.py`.

Create `action.yml`:

- Exposes inputs: `working-directory`, `strict`, `compile`.
- Executes `scripts/run_ci_checks.sh`.

Run test:

```bash
bash tests/test_ci_action.sh
```

**Verify**: Tests PASS with exit code 0.

### Step 3: Integrate with `.github/workflows/ci.yml`

Update `.github/workflows/ci.yml` to include a `verba-check` job using the local action.

### Step 4: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [ ] `action.yml` defined and tested locally.
- [ ] Contract violations and out-of-sync POT detected accurately.
- [ ] Added to `.github/workflows/ci.yml`.
- [ ] `plans/README.md` status row updated to DONE.
