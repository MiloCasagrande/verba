# Plan 034: Support Plural (`_n`) & Contextual (`_p`) Marker Signatures, Call-Site `vars`, and Non-`$` Variable Checking

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/extractor/ internal/po/ internal/checker/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P2 (Toolchain Extraction & Contract Checker Accuracy)
- **Effort**: M
- **Risk**: LOW
- **Depends on**: `docs/plans/029-cli-io-error-propagation-and-path-security.md`
- **Category**: bug
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Three bugs in `internal/extractor`, `internal/po`, and `internal/checker` break extraction and validation for standard Gettext plurals (Mode A), contextual markers (`_p` / `tctx`), call-site latent variables, and non-`$` `{var}` placeholders:

1. **Missing `PluralID` and Inverted `_p(ctx, msg)` Arguments**: `extractor.Message` (`internal/extractor/message.go:4-11`) has no `PluralID` field. In `internal/extractor/extractor.go:270-289`, `extractGo` (as well as `extractJSTS` and `extractPython`) assumes `arg[0]` is `ID` and `arg[1]` is `Context`. Consequently:
   - Calling `_p("navigation", "Home")` or `tctx("navigation", "Home")` extracts `msgid "navigation"` with `msgctxt "Home"` (completely inverted!).
   - Calling `_n("{ $count } item", "{ $count } items", count)` extracts `msgid "{ $count } item"` with `msgctxt "{ $count } items"` instead of `msgid_plural "{ $count } items"`!
   - `po.GeneratePOT` (`internal/po/serializer.go:184-208`) and `po.MergeCatalog` (`internal/po/merger.go:324-334`) never populate `MsgIDPlural` from extracted messages.
2. **Ignored Call-Site `vars` Option**: `docs/specs/discovery_and_boundaries.md:61-68` specifies inline latent variable declarations via `{ vars: ["$actorGender"] }`, but `extractor.go:471-505` only parses `context` from the options object and ignores `vars`.
3. **False Warnings in `verba check` on `{var}` Placeholders**: `checker.extractDeclaredVariables` (`internal/checker/checker.go:87-91`) extracts both `{$name}` (`varRegex`) and `{name}` (`inlineBraceRegex`) from `msgid`, whereas `checker.ExtractVariables` (`internal/checker/checker.go:49-67`) only runs `varRegex` (`\$[a-zA-Z_]...`) on `msgstr`. Thus, a translation `msgstr "Ciao, {name}!"` for `msgid "Hello, {name}!"` triggers a false warning that `$name` is unused, and fails to catch undefined `{typo}` variables in `msgstr`!

## Current state

- `internal/extractor/message.go` (lines 1–11):

  ```go
  package extractor

  // Message represents a single extracted translatable string from source code.
  type Message struct {
   ID         string
   Context    string
   SourceFile string
   Line       int
   Comment    string
   LatentVars []string
  }
  ```

- `internal/extractor/extractor.go` (lines 270–289):

  ```go
    msgID, ok := extractGoStringLiteral(call.Args[0])
    if !ok || msgID == "" {
     return true
    }

    var msgContext string
    if len(call.Args) >= 2 {
     if ctxStr, ok := extractGoStringLiteral(call.Args[1]); ok {
      msgContext = ctxStr
     } else {
      msgContext = extractGoContextOption(call.Args[1:])
     }
    }
  ```

- `internal/checker/checker.go` (lines 48–67):

  ```go
  func ExtractVariables(text string) []string {
   matches := varRegex.FindAllStringSubmatch(text, -1)
  ```

## Commands you will need

| Purpose                     | Command                                                                              | Expected on success |
| :-------------------------- | :----------------------------------------------------------------------------------- | :------------------ |
| Test extractor, po, checker | `go test -v -race ./internal/extractor/... ./internal/po/... ./internal/checker/...` | exit 0              |
| Full Go test suite          | `go test -v -race ./...`                                                             | exit 0              |
| Lint Markdown               | `npm run lint:md`                                                                    | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `internal/extractor/message.go`
- `internal/extractor/extractor.go`
- `internal/extractor/extractor_test.go`
- `internal/po/serializer.go`
- `internal/po/merger.go`
- `internal/po/po_test.go`
- `internal/checker/checker.go`
- `internal/checker/checker_test.go`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/compiler/**`, `runtime/**`

## Git workflow

- Branch: `advisor/034-extractor-plurals-context-and-checker`
- Commit message style: conventional commits (`fix(extractor,po,checker): support _n/_p marker signatures, call-site vars, and brace variables`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Add `PluralID` to `extractor.Message` and Propagate into `po.GeneratePOT` and `po.MergeCatalog`

1. In `internal/extractor/message.go`, add `PluralID string` to `Message`.
2. In `internal/po/serializer.go` (`GeneratePOT`, lines 184–208):
   - When `msg.PluralID != ""` and `e.MsgIDPlural == ""`, set `e.MsgIDPlural = msg.PluralID`.
   - Note: Only add `"mf2-format"` flag if `len(msg.LatentVars) > 0` or `isMF2String(msg.ID)` or `isMF2String(msg.PluralID)` (Mode A plurals using standard `{count}` without `$` remain standard Mode A, while Mode A plurals with `{$count}` still serialize `msgid_plural` and `msgstr[0]` / `msgstr[1]`).
3. In `internal/po/merger.go` (`MergeCatalog`, lines 260–335):
   - Add `PluralID string` to `templateEntry`, populate it from `msg.PluralID`, and set `oldEntry.MsgIDPlural = te.PluralID` / `newE.MsgIDPlural = te.PluralID`.

**Verify**: `go test -v ./internal/po/...` $\rightarrow$ exits 0.

### Step 2: Support `_p` / `tctx` (context-first), `_n` (singular + plural), and `{ vars: [...] }` in `internal/extractor/extractor.go`

In `internal/extractor/extractor.go`:

1. Classify marker call semantics by base function name:
   - **Context-first markers** (`_p`, `pgettext`, `tctx`, `npgettext`): `arg[0]` is `Context`, `arg[1]` is `ID` (and for `npgettext`, `arg[2]` is `PluralID`).
   - **Plural markers** (`_n`, `ngettext`, `resolvePlural`): `arg[0]` is `ID`, `arg[1]` is `PluralID`, and optional options object in remaining args provides `Context` / `LatentVars` (plus implicit `"count"` variable).
   - **Standard markers** (`_`, `_c`, `t`, `T`, `translate`, `msg`): `arg[0]` is `ID`; if `arg[1]` is a string literal and `arg[2]` is numeric/expression or marker is 3-arg plural, treat `arg[1]` as `Context` (for 2 string args) or parse `{ context: "...", vars: [...] }` from options in `arg[1:]`.
2. Add `varsRegex = regexp.MustCompile(`vars\s*:\s*\[([^\]]*)\]`)` (and Python `"vars"\s*:\s*\[([^\]]*)\]`) to extract call-site `vars: ["$gender", "$case"]` from options objects in JS/TS and Python, merging them into `msg.LatentVars`.

3. Re-add `"_"`, `"_p"`, `"_n"` and `"_c"` to `DefaultConfig().Markers` in `internal/config/config.go`. Plan 029 removed them because the extractor read every marker as `(msgid, context)`. Do this only once the signature handling above lands.
4. In `decodeMarkerEntry` (`internal/config/config.go`), accept the `args` signature of marker objects (see `docs/specs/discovery_and_boundaries.md` §1.2). It is currently rejected with an error.
5. In `extractJSTS` and `extractPython`, match the marker against the called member (the last segment), as `extractGo` does. Today the first segment is used, so `_.startCase("x")` matches the `_` marker.

**Verify**: `go test -v ./internal/extractor/... ./internal/config/...` $\rightarrow$ exits 0.

### Step 3: Update `checker.ExtractVariables` to Match Both `$var` and `{var}` Placeholders Symmetrically

In `internal/checker/checker.go`:

1. In `ExtractVariables(text string)` (lines 49–67):
   - Strip `.match` selector headers or extract `$var` via `varRegex` AND single-brace `{var}` placeholders via `inlineBraceRegex` (ignoring double-brace `{{...}}` pattern delimiters in MF2 by first replacing `{{` and `}}` with spaces before running `inlineBraceRegex`, and ignoring pure numeric indices like `{0}`).
   - Also in `ValidateContract` (lines 118–135), include variables from `cs.PluralID` in `extractDeclaredVariables(cs)` (and if `cs.PluralID != ""` or `entry.MsgIDPlural != ""`, automatically include `"count"` in `declaredVars`).

**Verify**: `go test -v ./internal/checker/...` $\rightarrow$ exits 0.

### Step 4: Add Comprehensive Unit Tests in `extractor_test.go`, `po_test.go`, and `checker_test.go`

1. In `internal/extractor/extractor_test.go`, add `TestExtractPluralAndContextMarkersAndCallSiteVars` testing `_p("nav", "Home")`, `_n("{ $count } item", "{ $count } items", count)`, and `_("Updated tasks", { context: "board", vars: ["$gender"] })` across Go, TS, and Python.
2. In `internal/po/po_test.go`, add `TestGenerateAndMergeModeAPluralPOT` verifying `msgid_plural` and `msgstr[0]`/`msgstr[1]` generation and merge preservation.
3. In `internal/checker/checker_test.go`, add `TestCheckerBraceVariablesWithoutDollarPrefix` verifying that `msgid "Hello, {name}!"` with `msgstr "Ciao, {name}!"` produces 0 warnings, while `msgstr "Ciao, {typo}!"` produces an `ERROR` for undefined variable `typo`.

**Verify**: `go test -v -race ./...` $\rightarrow$ all pass.

## Test plan

- `TestExtractPluralAndContextMarkersAndCallSiteVars` in `internal/extractor/extractor_test.go`
- `TestGenerateAndMergeModeAPluralPOT` in `internal/po/po_test.go`
- `TestCheckerBraceVariablesWithoutDollarPrefix` in `internal/checker/checker_test.go`

## Done criteria

- [ ] `go test -v -race ./internal/extractor/... ./internal/po/... ./internal/checker/...` exits 0
- [ ] `_p("ctx", "msg")` extracts `Context: "ctx", ID: "msg"`
- [ ] `_n("1 item", "{ $count } items", n)` extracts `ID: "1 item", PluralID: "{ $count } items"` and generates `msgid_plural` in `messages.pot`
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if `TestNeverEmitMsgstrZeroWithoutPlural` in `internal/po/po_test.go` fails (Invariant 4: never emit `msgstr[0]` without `msgid_plural`).

## Maintenance notes

- Keep `ExtractVariables` and `extractDeclaredVariables` in `internal/checker/checker.go` sharing the exact same regex helper so call-site declarations and PO translations never diverge in placeholder syntax support.
