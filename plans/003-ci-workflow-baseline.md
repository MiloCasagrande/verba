# Plan 003: Establish GitHub Actions CI Workflow Baseline

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify `.github/workflows` does not exist or has no conflicting workflows.

## Status

- **Priority**: P2
- **Effort**: S (30 minutes)
- **Risk**: LOW
- **Depends on**: plans/001-git-init-and-gitignore.md
- **Category**: dx
- **Planned at**: commit `uncommitted`, 2026-10-29

## Why this matters

Currently, all quality gates (markdown linting, formatting validation, and future Go tests) run only on the developer's local machine. Establishing a lightweight GitHub Actions workflow ensures that pull requests are automatically validated against Markdownlint, Prettier, and future build pipelines, preventing documentation or code regressions from entering the main branch.

## Current state

- Root contains `package.json` with scripts:
  - `lint:md`: `markdownlint-cli2 '**/*.md'`
  - `format:md`: `prettier --write '**/*.md'`
  - `prettify:md`: `prettier --write '**/*.md'`
- There is no `.github/` directory.

## Commands you will need

| Purpose          | Command                                         | Expected on success |
| :--------------- | :---------------------------------------------- | :------------------ |
| Create directory | `mkdir -p .github/workflows`                    | exit 0              |
| Validate YAML    | `npx prettier --check .github/workflows/ci.yml` | exit 0              |
| Run lint check   | `npm run lint:md`                               | exit 0              |

## Scope

**In scope**:

- `.github/workflows/ci.yml` (create)

**Out of scope**:

- Modifying Node.js or Go configuration files
- Changing existing documentation under `docs/`

## Git workflow

- Branch: `advisor/003-ci-baseline`
- Commit message: `ci: add GitHub Actions workflow for docs linting and verification`

## Steps

### Step 1: Create Workflow Directory

```bash
mkdir -p .github/workflows
```

**Verify**: `ls -d .github/workflows` $\rightarrow$ exits with code 0.

### Step 2: Create `.github/workflows/ci.yml`

Create `.github/workflows/ci.yml` with the following definition:

```yaml
name: CI

on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  lint-docs:
    name: Lint & Format Documentation
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Code
        uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: 20
          cache: npm

      - name: Install Dependencies
        run: npm ci

      - name: Check Formatting (Prettier)
        run: npx prettier --check "docs/**/*.md" "README.md"

      - name: Lint Markdown (markdownlint-cli2)
        run: npm run lint:md
```

**Verify**: `test -f .github/workflows/ci.yml` $\rightarrow$ exits with code 0.

### Step 3: Verify YAML Formatting

```bash
npx prettier --write .github/workflows/ci.yml
```

**Verify**: `npx prettier --check .github/workflows/ci.yml` $\rightarrow$ outputs `All matched files use Prettier code style!`.

## Test plan

- Validate that `npm run lint:md` still runs and exits with code 0.
- Verify `.github/workflows/ci.yml` has valid YAML syntax by parsing with `node -e "const fs = require('fs'); const yaml = require('yaml'); ..."` or prettier check.

## Done criteria

- [ ] `.github/workflows/ci.yml` exists with push and pull_request triggers on `main`.
- [ ] Workflow contains jobs for checking Prettier and running `npm run lint:md`.
- [ ] Working tree is clean and changes committed to `advisor/003-ci-baseline`.
- [ ] `plans/README.md` status row updated to DONE.

## STOP conditions

- If `.github/workflows/ci.yml` syntax fails Prettier parsing, stop and fix YAML formatting.
- Do not commit changes to files outside `.github/`.

## Maintenance notes

- In Plan 005 (Go scaffolding), an additional job (`test-go`) will be added to this workflow to run `go test ./...` and `go vet ./...`.
