# Plan 040: Upgrade JS/TS and Python Extraction Engine to Structured Lexical/AST Token Parsers (`DIR-03`)

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/extractor/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P2 (Direction `DIR-03` — Extraction Accuracy & Multi-Language Extensibility)
- **Effort**: L
- **Risk**: MED
- **Depends on**: `docs/plans/034-extractor-plural-context-markers-and-checker.md`
- **Category**: direction
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

While Go source files in `internal/extractor/extractor.go` (`extractGo`, lines 206–306) are parsed with Go's standard `go/ast` and `go/parser`, JavaScript/TypeScript (`extractJSTS`, lines 308–559) and Python (`extractPython`, lines 561–812) currently rely on ad-hoc byte loops and regexes (`jsContextRegex`, `pyContextRegex`). As documented in [ADR-003](../decisions/0003-tree-sitter-extraction-configurable-markers.md), naive byte scanning fails on real-world JS/TS/JSX and Python code containing:

- Regex literals in JS/TS (e.g. `const re = /"([^"]+)"/; t("hello")`) where an unescaped `"` inside `/.../` tricks `extractJSTS` into treating the rest of the file as inside a string literal!
- Template literals containing nested `${...}` expressions (e.g. `` `${prefix}` `` before `t("msg")`).
- String concatenation across lines (`"Hello " + "world"` in JS or implicit adjacent string literal concatenation `("Hello "\n"world")` in Python).
- JSX/TSX component attributes (`<T id="welcome_user" context="header" fallback="Welcome!" />`).
- Nested function calls inside marker arguments (`t("items_count", formatArgs({ count: getCount() }), { context: "cart" })`) where the first `)` of `getCount()` prematurely terminates `findMatchingParen` if not properly tokenized!

By replacing the naive byte scanners in `internal/extractor/` with a dedicated, state-machine token/AST parser for JS/TS/JSX and Python (while keeping 100% pure Go with zero CGO dependencies so `verba` cross-compiles cleanly everywhere), Verba achieves full AST-grade extraction accuracy across Go, JS/TS/JSX, and Python.

## Current state

- `internal/extractor/extractor.go` (lines 308–559): `extractJSTS` scans raw bytes without recognizing regex literals `/.../`, `${...}` template expression nesting, JSX `<T id="..." />` elements, or adjacent string literal concatenation.
- `internal/extractor/extractor.go` (lines 561–812): `extractPython` scans raw bytes without handling implicit adjacent string literal concatenation (`_("part 1 "\n"part 2")`), raw/f-string prefixes (`r"..."`, `f"..."` which should be skipped if dynamic), or keyword arguments (`_("msg", context="nav")`).

## Commands you will need

| Purpose             | Command                                     | Expected on success |
| :------------------ | :------------------------------------------ | :------------------ |
| Run extractor tests | `go test -v -race ./internal/extractor/...` | exit 0              |
| Full Go test suite  | `go test -v -race ./...`                    | exit 0              |
| Lint Markdown       | `npm run lint:md`                           | exit 0              |

## Scope

**In scope** (the only files you should modify or create):

- `internal/extractor/js_parser.go` (create)
- `internal/extractor/py_parser.go` (create)
- `internal/extractor/extractor.go`
- `internal/extractor/extractor_test.go`
- `docs/decisions/0003-tree-sitter-extraction-configurable-markers.md`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `runtime/**`, `internal/compiler/**`

## Git workflow

- Branch: `advisor/040-ast-lexer-extraction-engine`
- Commit message style: conventional commits (`feat(extractor): implement structured JS/TS/JSX and Python AST token parsers`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Implement Structured JS/TS/JSX Lexer & Call-Expression Parser in `internal/extractor/js_parser.go`

Create `internal/extractor/js_parser.go` providing a full lexical tokenizer and recursive argument-list parser for JS/TS/JSX/TSX:

1. **Lexer tokens**:
   - Line comments (`//...`) and block comments (`/*...*/`), recording line numbers for `#.` translator comments and `verba:vars` directives.
   - String literals (`'...'`, `"..."`) and static template literals (`` `...` ``), handling `${...}` interpolation braces with a nested brace stack so `${fn("inner")}` never corrupts the outer token stream.
   - Regex literals (`/pattern/flags`) disambiguated by preceding token type (after `=`, `(`, `,`, `[`, `!`, `&`, `|`, `?`, `:`, `;`, `{`, `}`, `return`, `case`) so quotes or `//` inside regex literals (e.g. `/https?:\/\/"test"/`) never corrupt string or comment state!
   - Identifiers, member expressions (`verba.T`, `i18n.t`), parentheses `(`, `)`, braces `{`, `}`, brackets `[`, `]`, commas `,`, colons `:`, and `+` (supporting static string literal concatenation `"Part 1 " + "Part 2"`).
2. **JSX `<T ... />` Component Extraction**:
   - Recognize `<T id="..." context="..." fallback="..." />` (when `"T"` or `"<T>"` is enabled or by default for `.jsx`/`.tsx` files), extracting the `id` attribute as `Message.ID` and `context` attribute as `Message.Context`!
3. **Structured Call Argument AST**:
   - Parse call arguments separated by top-level commas `,` (ignoring commas inside nested `fn(a, b)`, `[a, b]`, or `{a: 1, b: 2}`), and parse object literal properties `{ context: "...", vars: ["..."] }` regardless of argument nesting depth.

**Verify**: `go test -v ./internal/extractor/...` $\rightarrow$ exits 0.

### Step 2: Implement Structured Python Lexer & Call-Expression Parser in `internal/extractor/py_parser.go`

Create `internal/extractor/py_parser.go` providing a full lexical tokenizer and call-expression parser for Python:

1. **Lexer tokens**:
   - `#` comments, tracking line numbers for translator comments and `verba:vars`.
   - Single/double/triple-quoted strings (`'...'`, `"..."`, `'''...'''`, `"""..."""`), handling string prefixes (`r`, `u`, `b`, `f`):
     - Properly skip dynamic Python `f"..."` strings that contain arbitrary Python expressions unless they are valid static literals.
     - Support Python's implicit adjacent string literal concatenation across whitespace/newlines: `_("First line "\n  "Second line")` $\rightarrow$ `"First line Second line"`.
   - Support Python keyword arguments in marker calls: `_("Welcome", context="header")` and `_n("1 item", "{count} items", n, context="cart")` in addition to dictionary options `{"context": "header", "vars": ["$gender"]}`.

**Verify**: `go test -v ./internal/extractor/...` $\rightarrow$ exits 0.

### Step 3: Wire `js_parser.go` and `py_parser.go` into `internal/extractor/extractor.go` and Update ADR-003

1. Replace the ad-hoc byte scanners in `extractJSTS` and `extractPython` (`internal/extractor/extractor.go`) with the structured parsers from `js_parser.go` and `py_parser.go`.
2. Update `docs/decisions/0003-tree-sitter-extraction-configurable-markers.md` with an implementation note explaining that Go uses `go/ast` while JS/TS/JSX and Python use dedicated zero-CGO lexical/AST parsers in `internal/extractor` to preserve single-binary cross-compilation without Cgo toolchain complexity.

**Verify**: `go test -v -race ./internal/extractor/...` $\rightarrow$ exits 0.

### Step 4: Add Edge-Case Regression Tests in `internal/extractor/extractor_test.go`

Add tests in `internal/extractor/extractor_test.go` covering:

1. **JS/TS Regex & Nested Template Literals**: A `.tsx` file containing `const urlRe = /https?:\/\/"quoted"/g;` and ``const x = `${format("inner")}`;`` before `t("after_regex", { count: getItems(1, 2) }, { context: "cart", vars: ["$gender"] })` and JSX `<T id="jsx_greeting" context="hero" />`.
2. **JS Static String Concatenation**: `t("Hello " + "world!")` $\rightarrow$ `"Hello world!"`.
3. **Python Implicit String Concatenation & Keyword Arguments**: `_("Multi-line "\n"concatenated string", context="dialog")`.

**Verify**: `go test -v -race ./... && npm run format:md && npm run lint:md` $\rightarrow$ all pass.

## Test plan

- `TestExtractJSTSRegexNestedCallsAndJSX` in `internal/extractor/extractor_test.go`
- `TestExtractPythonImplicitConcatAndKwargs` in `internal/extractor/extractor_test.go`

## Done criteria

- [ ] `go test -v -race ./internal/extractor/...` exits 0 with all new JS/TS/JSX and Python edge-case tests passing
- [ ] Regex literals containing quotes (`/...".../`) before `t("msg")` no longer break JS/TS extraction
- [ ] Python implicit multi-line string concatenation and `context="..."` keyword arguments extract accurately
- [ ] JSX `<T id="..." context="..." />` extracts accurately in `.jsx`/`.tsx` files
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if any existing extraction test in `internal/extractor/extractor_test.go` regresses.

## Maintenance notes

- New source languages (such as Android XML in Plan 023 or Rust/Kotlin source files) should follow the same modular `<lang>_parser.go` structure under `internal/extractor/`.
