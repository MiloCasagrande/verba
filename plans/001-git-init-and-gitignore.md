# Plan 001: Initialize Git Repository and Baseline .gitignore

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify that `.git` does not exist yet via `ls -la .git`.

## Status

- **Priority**: P1 (Blocker for all other plans)
- **Effort**: S (15–30 minutes)
- **Risk**: LOW
- **Depends on**: none
- **Category**: dx
- **Planned at**: commit `uncommitted` (git uninitialized), 2026-10-29

## Why this matters

The repository currently lacks a `.git` version control baseline and a `.gitignore` file. Without Git initialized, executor agents cannot perform branch isolation, commit-level drift checking, or create isolated worktrees. Furthermore, without a `.gitignore`, temporary developer files (`node_modules/`, `.DS_Store`, build caches, binary test outputs) risk being permanently tracked in version control.

## Current state

The project root currently contains:

- `package.json` & `package-lock.json`
- `.markdownlint-cli2.jsonc` & `.markdownlint.json`
- `.prettierignore`
- `docs/` (containing all specifications, ADRs, intent, ideas, and roadmap)
- `README.md`
- Untracked `node_modules/` directory containing dependencies.

## Commands you will need

| Purpose         | Command               | Expected on success           |
| :-------------- | :-------------------- | :---------------------------- |
| Check status    | `git status`          | exit 0, reports active branch |
| Lint Markdown   | `npm run lint:md`     | exit 0, 0 issues found        |
| Format Markdown | `npm run prettify:md` | exit 0                        |

## Scope

**In scope**:

- `.gitignore` (create at root)
- `.git` directory (initialize via `git init`)
- Git initial commit tracking existing project files and documentation

**Out of scope**:

- Any modifications to files under `docs/`
- Any changes to `package.json`
- Pushing to remote repositories

## Git workflow

- Command: `git init -b main`
- Initial commit message: `chore: initial repository structure and documentation baseline`

## Steps

### Step 1: Create the comprehensive `.gitignore`

Create `.gitignore` at the repository root covering Node.js, Go, Rust, Python, and OS artifacts:

```gitignore
# Operating System
.DS_Store
Thumbs.db

# Node.js / Tooling
node_modules/
npm-debug.log*
yarn-debug.log*
yarn-error.log*
.pnpm-debug.log*

# Go / Binaries
bin/
dist/
*.exe
*.dll
*.so
*.dylib
*.test
*.out
verba
liblexi*
libverba*

# Rust / Target
target/
**/*.rs.bk
Cargo.lock.dist

# Python
__pycache__/
*.py[cod]
*$py.class
*.so
.Python
env/
venv/
.venv/

# IDE & Editors
.vscode/
.idea/
*.swp
*.swo
*~

# Verba Binary & Cache Artifacts
*.smo
*.vmo
```

**Verify**: `cat .gitignore | grep "node_modules/"` $\rightarrow$ output shows `node_modules/`.

### Step 2: Initialize Git and Configure Default Branch

Run:

```bash
git init -b main
```

**Verify**: `git status` $\rightarrow$ exits with code 0 and shows `On branch main`.

### Step 3: Stage Baseline Files and Verify Untracked Exclusions

Stage files while ensuring `node_modules/` is ignored:

```bash
git add .
git status
```

**Verify**: Confirm that `node_modules/` does NOT appear in `Changes to be committed`.

### Step 4: Create Initial Commit

```bash
git commit -m "chore: initial repository structure and documentation baseline"
```

**Verify**: `git log -1 --oneline` $\rightarrow$ shows the initial commit hash and message.

## Test plan

- Run `git status` to ensure working tree is clean (`nothing to commit, working tree clean`).
- Create a dummy test file `node_modules/test.txt` and run `git status` to verify it remains untracked.
- Remove the dummy file.

## Done criteria

- [ ] `.git` directory exists and default branch is `main`.
- [ ] `.gitignore` exists at repository root with all specified rules.
- [ ] Initial commit exists containing `README.md`, `package.json`, `docs/`, and config files.
- [ ] `node_modules/` is not tracked.
- [ ] `git status` reports working tree clean.
- [ ] `plans/README.md` status row updated to DONE.

## STOP conditions

- If `.git` already exists prior to running Step 2, stop and report.
- If staging includes `node_modules/` files, stop and verify `.gitignore` path before committing.

## Maintenance notes

- Future plans (such as Go scaffolding in Plan 005) will add binary build outputs that are already matched by the `bin/`, `dist/`, and `verba` rules in this `.gitignore`.
