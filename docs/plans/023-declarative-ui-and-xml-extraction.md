# Plan 023: Android Declarative UI and XML Extraction Bridge

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Provide an Android XML extraction and export bridge in the Verba Go CLI, supporting bi-directional conversion between Android resource files (`res/values/strings.xml`) and PO catalogs, while enforcing a strict compile-time rejection gate for unsupported Mode B MF2 messages.

**Architecture:** While desktop UI frameworks (GNOME GtkBuilder, KDE/Qt) use standard `xgettext` and `meson i18n` toolchains, mobile development on Android lacks native PO catalog integration. Verba bridges this gap via `internal/extractor/android.go` (inbound extraction of strings and plurals to PO) and `internal/exporter/android.go` (outbound compilation from PO to Android XML). Crucially, Android AAPT2 XML is strictly 1D and cannot represent multidimensional MF2 expressions (`.match $var`); therefore, outbound export enforces the `E_UNSUPPORTED_MF2` rejection gate, steering developers with complex messages toward the zero-parser native Kotlin runtime (`runtime/kotlin`).

**Tech Stack:** Go 1.22+, `encoding/xml`, `internal/po`, `cmd/verba`.

**Spec:** [`docs/designs/website_ecosystem_and_gettext_migration.md`](../designs/website_ecosystem_and_gettext_migration.md), [`docs/specs/discovery_and_boundaries.md`](../specs/discovery_and_boundaries.md), and [`AGENTS.md`](../../AGENTS.md).

---

## Global Constraints

- **Mode B Rejection Gate (Invariant 4)**: Outbound export to Android XML MUST fail compilation with error code `E_UNSUPPORTED_MF2` if any PO entry contains the `#, mf2-format` flag. Never attempt lossy degradation or partial flattening of multidimensional MF2 trees into XML.
- **Android Resource Semantics**: Correctly parse and serialize Android string properties:
  - Support `translatable="false"` filtering.
  - Preserve standard Android placeholder formats (`%1$s`, `%2$d`).
  - Escape XML entities (`&amp;`, `&lt;`, `&gt;`) and quotes (`\'`, `\"`).
- **Plural Quantities**: Map Android `<item quantity="one|few|many|other|zero|two">` to standard PO plural forms according to CLDR rules.
- **Zero Allocations on CLI Hot Paths**: Streaming XML decoding and encoding where feasible; reuse byte buffers for message generation.

---

## Status

- **Priority**: P1 (Core Tooling)
- **Effort**: M (2–3 days)
- **Risk**: LOW
- **Depends on**: `docs/plans/008-dual-mode-po-envelope-sync.md`, `docs/plans/009-cldr-bytecode-and-smo-compiler.md`
- **Category**: cli
- **Planned at**: 2026-11-03

## Commands you will need

| Purpose                     | Command                                          | Expected on success                             |
| :-------------------------- | :----------------------------------------------- | :---------------------------------------------- |
| Run all Go tests            | `go test -v ./...`                               | all tests pass, exit 0                          |
| Run Android extractor tests | `go test -v ./internal/extractor/...`            | all tests pass, exit 0                          |
| Run Android exporter tests  | `go test -v ./internal/exporter/...`             | all tests pass, exit 0                          |
| Test Android CLI export     | `go run ./cmd/verba export --target android ...` | generates XML or fails with `E_UNSUPPORTED_MF2` |
| Lint markdown docs          | `npm run lint:md`                                | exit 0, 0 issues                                |

---

## Scope

**In scope**:

- `internal/extractor/android.go`:
  - XML data structs for `<resources>`, `<string>`, `<plurals>`, and `<item>`.
  - Inbound parsing of `strings.xml` and `plurals.xml` into `po.Catalog`.
  - Skipping untranslatable entries (`translatable="false"`).
  - Normalization of Android string formatting (`%s` to `%s`, `\n` to newlines).
- `internal/exporter/android.go`:
  - Transformation of `po.Catalog` to Android `<resources>` XML structure.
  - Mode B detection: checks for `#, mf2-format` header/entry flags and emits `E_UNSUPPORTED_MF2`.
  - Mode A generation: `<string name="...">` for standard strings and `<plurals name="...">` with `<item quantity="...">` for plural forms.
- `cmd/verba/export.go`:
  - CLI subcommand: `verba export --target android [options] <po-files...>`.
  - Support `--output-dir` targeting Android project structure (e.g. `app/src/main/res/values-{lang}/strings.xml`).
- Unit tests & golden fixtures:
  - `testdata/android/strings_in.xml` -> `testdata/android/expected.pot`.
  - `testdata/android/valid_mode_a.po` -> `testdata/android/expected_strings.xml`.
  - `testdata/android/invalid_mode_b.po` -> asserts `E_UNSUPPORTED_MF2` error diagnostic.

**Out of scope**:

- Parsing Android layout XML (`layout/*.xml` or View binding files). Android declarative layouts reference string resources via `@string/name`, which `res/values/strings.xml` defines.
- Custom XML parsers for desktop GtkBuilder/Glade or Qt QML (handled by `meson i18n` and `xgettext`).

---

## Implementation Steps

### Step 1: Inbound Android XML Extractor (`internal/extractor/android.go`)

- [ ] Define XML structs for Android resources:

  ```go
  type XMLResources struct {
      XMLName xml.Name      `xml:"resources"`
      Strings []XMLString   `xml:"string"`
      Plurals []XMLPlurals  `xml:"plurals"`
  }
  type XMLString struct {
      Name         string `xml:"name,attr"`
      Translatable string `xml:"translatable,attr,omitempty"`
      Value        string `xml:",chardata"`
  }
  type XMLPlurals struct {
      Name  string    `xml:"name,attr"`
      Items []XMLItem `xml:"item"`
  }
  type XMLItem struct {
      Quantity string `xml:"quantity,attr"`
      Value    string `xml:",chardata"`
  }
  ```

- [ ] Implement `ExtractAndroidXML(reader io.Reader) (*po.Catalog, error)`:
  - Decodes XML stream into `XMLResources`.
  - Filters out strings where `Translatable == "false"`.
  - Unescapes XML entities and apostrophes (`\'` -> `'`, `\"` -> `"`).
  - Creates PO entries with `msgid` set to the Android resource name and `msgstr` set to content.
  - For `<plurals>`, maps `one` to `msgid` and `other` to `msgid_plural`, populating `msgstr[N]` entries based on target locale CLDR plural map.

### Step 2: Outbound Android Exporter & Mode B Rejection Gate (`internal/exporter/android.go`)

- [ ] Define export error type:

  ```go
  var ErrUnsupportedMF2 = errors.New("E_UNSUPPORTED_MF2: Mode B multidimensional MF2 messages cannot be exported to Android XML; use runtime/kotlin with sMO binaries")
  ```

- [ ] Implement `ExportAndroidXML(catalog *po.Catalog, writer io.Writer) error`:
  - Scan catalog entries:
    - If entry has `EntryType == po.EntryModeB` or has flag `mf2-format`, return `ErrUnsupportedMF2`.
  - Format Mode A entries into Android `XMLResources`:
    - Singular entries -> `<string name="{msgid}">{escaped_value}</string>`.
    - Plural entries -> `<plurals name="{msgid}">` with `<item quantity="{cat}">{escaped_value}</item>`.
  - Pretty-print XML with XML header `<?xml version="1.0" encoding="utf-8"?>` and 4-space indentation.

### Step 3: CLI Subcommand Integration (`cmd/verba/export.go`)

- [ ] Add `export` command to `cmd/verba`:
  - Flags:
    - `--target`: required, currently supports `android`.
    - `--output`, `-o`: destination file or directory.
    - `--lang`: optional override for BCP-47 locale name.
  - Wire `export` to `internal/exporter/android.go`.
  - Return exit code 1 with clear diagnostic message when `ErrUnsupportedMF2` is encountered.
- [ ] Add `extract --format android` option to `cmd/verba/extract.go` to invoke `internal/extractor/android.go`.

### Step 4: Golden Fixture Tests & Validation

- [ ] Create test fixtures in `internal/extractor/testdata/`:
  - `strings_basic.xml`: Standard strings and plural entries.
  - `strings_untranslatable.xml`: Contains `translatable="false"` items to verify filtering.
  - `strings_escaped.xml`: Contains escaped apostrophes and symbols.
- [ ] Create test fixtures in `internal/exporter/testdata/`:
  - `mode_a_plurals.po`: Valid Mode A 1D plural catalog.
  - `mode_b_mf2.po`: Contains `.match $userType $count` with `#, mf2-format`.
- [ ] Implement unit tests:
  - `TestExtractAndroidXML_Roundtrip`: Validates extraction produces matching PO entries.
  - `TestExportAndroidXML_Success`: Validates generation of compliant Android XML matching golden file.
  - `TestExportAndroidXML_RejectionGate`: Asserts that `mode_b_mf2.po` returns `ErrUnsupportedMF2`.

---

## Verification & Success Criteria

1. **Gate Invariant**: Exporting any Mode B MF2 message to Android XML halts immediately with `E_UNSUPPORTED_MF2`.
2. **Extraction Fidelity**: All valid strings and plurals in `strings.xml` extract to standard PO entries.
3. **Roundtrip Fidelity**: Mode A PO catalogs export to XML parseable by Android AAPT2.
4. **Unit Test Pass Rate**: `go test -v ./internal/extractor/... ./internal/exporter/...` passes with 100% success.
5. **Linting**: Conforms to `AGENTS.md` and passes `npm run format:md && npm run lint:md`.
