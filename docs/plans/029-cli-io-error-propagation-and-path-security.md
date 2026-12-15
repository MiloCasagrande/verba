# Plan 029: Propagate CLI File I/O Errors, Sanitize Locale Paths, and Support CLI Flags / Env Hierarchy

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/cli/ internal/config/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (CLI Reliability, Security & Spec Compliance)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `docs/plans/026-ci-pipeline-and-isomorphism-verification.md`
- **Category**: bug
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Three critical reliability and security flaws exist in `internal/cli/root.go` and `internal/config/config.go`:

1. **Swallowed I/O Errors**: In `extractCmd` (`internal/cli/root.go:67-72`), errors from `os.MkdirAll`, `po.GeneratePOT`, and `_ = os.WriteFile(...)` are silently discarded, so `verba extract` prints `extracted N messages` and exits `0` even when writing `messages.pot` fails completely. In `mergeCmd` (`internal/cli/root.go:221-225`), if reading an existing `.po` file fails for reasons other than `os.ErrNotExist`, `existingContent` defaults to `""` and `verba merge` overwrites the file, destroying existing translations.
2. **Path Traversal Vulnerability**: `initCmd` (`internal/cli/root.go:84,120`), `mergeCmd` (`internal/cli/root.go:186-202`), and `compileCmd` accept arbitrary `locale` arguments and `cfg.LocalesDir` paths without validating that `locale` is a valid BCP 47 identifier or that `localesDir` resolves inside the project root. Running `verba init ../../outside` writes files outside the repository.
3. **Config Schema & CLI Flag Drift**: `docs/specs/extraction_engine.md` (lines 43–63) and `docs/specs/discovery_and_boundaries.md` (lines 29–46) document snake_case keys (`source_locale`, `locales_dir`), marker objects, and a resolution hierarchy (`CLI Flags -> Env Vars -> verba.config.json -> Defaults`), whereas `internal/config/config.go` only parses camelCase JSON fields and `internal/cli/root.go` defines zero CLI flags.

## Current state

- `internal/cli/root.go` (lines 66–75):

  ```go
    localesDir := filepath.Join(root, cfg.LocalesDir)
    if err := os.MkdirAll(localesDir, 0755); err == nil {
     potContent, err := po.GeneratePOT(messages, cfg.SourceLocale)
     if err == nil {
      _ = os.WriteFile(filepath.Join(localesDir, "messages.pot"), []byte(potContent), 0644)
     }
    }

    cmd.Printf("verba: extracted %d messages across %d files\n", len(messages), len(files))
    return nil
  ```

- `internal/cli/root.go` (lines 220–226):

  ```go
    for _, file := range poFiles {
     var existingContent string
     if data, err := os.ReadFile(file); err == nil {
      existingContent = string(data)
     }
     merged, err := po.MergeCatalog(existingContent, messages)
  ```

- `internal/config/config.go` (lines 17–40):

  ```go
  type Config struct {
   SourceLocale  string   `json:"sourceLocale"`
   TargetLocales []string `json:"targetLocales"`
   LocalesDir    string   `json:"localesDir"`
   Markers       []string `json:"markers"`
   Ignore        []string `json:"ignore"`
   Include       []string `json:"include"`
  }
  ```

## Commands you will need

| Purpose            | Command                                                     | Expected on success |
| :----------------- | :---------------------------------------------------------- | :------------------ |
| Test CLI & Config  | `go test -v -race ./internal/cli/... ./internal/config/...` | exit 0              |
| Test full Go suite | `go test -v -race ./...`                                    | exit 0              |
| Lint Markdown      | `npm run lint:md`                                           | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `internal/cli/root.go`
- `internal/cli/root_test.go`
- `internal/config/config.go`
- `internal/config/config_test.go`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/extractor/**`, `internal/compiler/**`, `runtime/**`

## Git workflow

- Branch: `advisor/029-cli-io-security-and-config`
- Commit message style: conventional commits (`fix(cli): propagate file I/O errors, prevent path traversal, and support config flags/env`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Support both camelCase and snake_case / structured markers in `internal/config/config.go`, plus `_`, `_p`, `_n` defaults

1. In `internal/config/config.go`:
   - Keep `"_"`, `"_p"`, `"_n"` and `"_c"` out of the default `Markers` until plan 034 adds signature-aware extraction; they remain valid as custom markers. Marker objects accept only `name` (an `args` signature is rejected).
   - Implement custom `UnmarshalJSON` (or an auxiliary struct in `LoadFile`) on `Config` that accepts both camelCase (`sourceLocale`, `targetLocales`, `localesDir`, `include`, `ignore`) and snake_case (`source_locale`, `target_locales`, `locales_dir`, `include_patterns`, `exclude_patterns`), and accepts `markers` items as either strings (`"t"`) or objects (`{"name": "_"}`).
   - Add `ApplyEnvOverrides()` on `*Config` checking `VERBA_SOURCE_LOCALE` and `VERBA_LOCALES_DIR`.

**Verify**: `go test -v ./internal/config/...` $\rightarrow$ exits 0.

### Step 2: Add locale identifier validation and workspace boundary validation in `internal/cli/root.go`

In `internal/cli/root.go`:

1. Add helper `validateLocaleTag(locale string) error` matching `^[a-zA-Z0-9]{2,8}([-_][a-zA-Z0-9]{1,8})*$` and rejecting any `..`, `/`, or `\`.
2. Add helper `resolveLocalesDir(root, localesDir string) (string, error)` that resolves `absRoot` and `absLocales := filepath.Join(absRoot, localesDir)` (rejecting absolute paths or paths where `filepath.Rel(absRoot, absLocales)` starts with `".."`).
3. Call `validateLocaleTag` on `args[0]` in `initCmd`, `mergeCmd`, and `compileCmd`, and call `resolveLocalesDir` in all 5 subcommands.

**Verify**: `go test -v ./internal/cli/...` $\rightarrow$ exits 0.

### Step 3: Propagate all file I/O errors and add persistent CLI flags (`--config`, `--locales-dir`, `--source-locale`)

1. In `internal/cli/root.go`:
   - Register persistent flags on `rootCmd`: `--config` (`-c`), `--locales-dir`, and `--source-locale`.
   - Create a shared helper `loadProjectConfig(cmd *cobra.Command)` that discovers `root` (or uses the directory of `--config`), loads the config file (if `--config` is explicitly provided and fails to load, return the error instead of silently falling back to defaults!), applies `ApplyEnvOverrides()`, and applies any set CLI flags.
   - In `extractCmd`: return errors from `os.MkdirAll`, `po.GeneratePOT`, and `os.WriteFile`.
   - In `mergeCmd`: when reading `file` with `os.ReadFile(file)`, if `err != nil && !os.IsNotExist(err)`, return `fmt.Errorf("reading PO file %s: %w", file, err)` instead of proceeding with empty content.

**Verify**: `go test -v ./internal/cli/...` $\rightarrow$ exits 0.

### Step 4: Add unit tests for path traversal rejection, snake_case config, and CLI flags

1. In `internal/config/config_test.go`, add `TestLoadConfigFile_SnakeCaseAndMarkerObjects` and `TestConfigEnvOverrides`.
2. In `internal/cli/root_test.go`, add `TestRejectPathTraversalLocale` (verifying `verba init ../evil` and `localesDir: "../../evil"` return an error) and `TestCLIFlagsOverrideConfig`.

**Verify**: `go test -v -race ./internal/cli/... ./internal/config/...` $\rightarrow$ all pass.

## Test plan

- `TestLoadConfigFile_SnakeCaseAndMarkerObjects` in `internal/config/config_test.go`
- `TestConfigEnvOverrides` in `internal/config/config_test.go`
- `TestRejectPathTraversalLocale` and `TestCLIFlagsOverrideConfig` in `internal/cli/root_test.go`

## Done criteria

- [ ] `go test -v -race ./internal/cli/... ./internal/config/...` exits 0
- [ ] `verba init ../outside` returns a non-zero error
- [ ] `extractCmd` has zero ignored `_ = os.WriteFile` calls (`grep "_ = os.WriteFile" internal/cli/root.go` returns no matches)
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if any existing CLI test in `internal/cli/root_test.go` or `tests/test_ci_action.sh` breaks.

## Post-implementation review notes

A review of the implementing commit changed these points:

- Default `Markers` stay `["t", "translate", "msg", "verba.T"]`. Plan 034 re-adds `_`, `_p`, `_n` and `_c`, because the extractor reads every marker as `(msgid, context)`.
- A marker object accepts only `name`. An `args` signature or any other key is a load error until Plan 034 implements signatures.
- Locale identifiers match `^[a-zA-Z0-9]{2,8}([-_][a-zA-Z0-9]{1,8})*(@[a-zA-Z0-9]+)?$`, so gettext modifiers such as `sr@latin` are valid. The source locale is validated after flag, env and config are merged.
- `discoverPOFiles` returns `poCatalog{path, locale}`. The locale comes from the layout: `<locale>.po` or `<locale>/LC_MESSAGES/messages.po`.
- Symlinked `.po` files and symlinked locale directories are errors in `check`, `compile` and `merge`. Symlinks to other files are ignored.
- `--config` makes the config file's directory the project root, which also sets the extraction scope.

## Maintenance notes

- All future CLI subcommands must use `loadProjectConfig(cmd)` and `resolveLocalesDir(root, cfg.LocalesDir)` rather than calling `filepath.Join` directly on untrusted paths.
