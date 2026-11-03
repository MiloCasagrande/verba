# Plan 022: Real-World GNU Gettext Migration Ports (GTK4 Desktop & CLI)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Provide end-to-end GNU Gettext migration reference projects demonstrating drop-in replacement of `libintl` with `libverba` in a C99 GNOME GTK4 desktop application and dual POSIX C / Rust CLI utilities.

**Architecture:** Existing legacy applications rely on GNU Gettext macros (`_()`, `C_()`, `ngettext()`) and standard build systems (Meson, Makefiles). Migration projects demonstrate how to swap the backend implementation to Verba without rewriting existing application source code. The GTK4 application links against `runtime/core` (`libverba.a`) and includes `include/verba_gettext_compat.h`, replacing `bindtextdomain` / `textdomain` with `verba_load_file()`. UI layouts in GtkBuilder XML continue using standard `meson i18n` / `xgettext` extraction, with `verba compile` generating Ahead-of-Time `.smo` binaries. The CLI migration demonstrates side-by-side Makefiles for POSIX C and a modern Rust port using `runtime/rust`.

**Tech Stack:** C99, GTK4 (4.12+), Meson 1.2+, GNU Make, Rust 2021 (Clap 4), `runtime/core` (`libverba.a`), `runtime/rust`, Verba CLI.

**Spec:** [`docs/designs/website_ecosystem_and_gettext_migration.md`](../designs/website_ecosystem_and_gettext_migration.md), [`runtime/core/include/verba.h`](../../runtime/core/include/verba.h), and [`AGENTS.md`](../../AGENTS.md).

---

## Global Constraints

- **Existing Runtime Linkage**: Must link directly to the existing C99 core runtime at `runtime/core/` (`libverba.a` and `runtime/core/include/verba.h`). Do NOT recreate or reimplement a separate C runtime.
- **Gettext Invariant & Fallback**: Drop-in macros (`_()`, `C_()`, `ngettext()`) MUST guarantee that if `g_app_catalog == NULL` or a message is not found, the functions immediately return the raw `msgid` (or `msgid2` for plural count != 1) without crashing or allocating.
- **Zero-Parser Runtimes (Invariant 1)**: Runtimes never parse `.po` catalogs or MF2 syntax at runtime. Meson/Make build scripts run `verba compile` Ahead-of-Time.
- **Standard Desktop Tooling**: Do NOT write custom AST or XML parsers for GtkBuilder `.ui` files. Use standard `meson i18n` / `xgettext --language=Glade`.

---

## Status

- **Priority**: P2 (Ecosystem & Reference)
- **Effort**: M (2–3 days)
- **Risk**: LOW
- **Depends on**: `docs/plans/011-go-runtime-zero-alloc.md`, `docs/plans/014b-rust-runtime-crate.md`, `runtime/core`
- **Category**: examples
- **Planned at**: 2026-11-03

## Commands you will need

| Purpose                      | Command                                                                                                          | Expected on success           |
| :--------------------------- | :--------------------------------------------------------------------------------------------------------------- | :---------------------------- |
| Build runtime/core           | `make -C runtime/core`                                                                                           | `libverba.a` created, exit 0  |
| Run runtime/core tests       | `make -C runtime/core test`                                                                                      | all C unit tests pass, exit 0 |
| Build GTK4 migration example | `meson setup examples/migration-gtk-c/build examples/migration-gtk-c && ninja -C examples/migration-gtk-c/build` | compilation succeeds, exit 0  |
| Test CLI C migration         | `cd examples/migration-cli/c && make test`                                                                       | test script passes, exit 0    |
| Test CLI Rust migration      | `cargo test --manifest-path examples/migration-cli/rust/Cargo.toml`                                              | all tests pass, exit 0        |
| Lint markdown docs           | `npm run lint:md`                                                                                                | exit 0, 0 issues              |

---

## Scope

**In scope**:

- `examples/migration-gtk-c/`:
  - `meson.build`: GTK4 dependency, `runtime/core` static library linkage, Meson `i18n` target, compile custom target via `verba compile`.
  - `include/verba_gettext_compat.h`: Macro translation header wrapping `verba_resolve` and fallback semantics.
  - `src/main.c`: GtkApplication lifecycle (`startup`, `activate`, `shutdown`), catalog loading via `g_app_catalog`, dynamic in-app locale switcher menu.
  - `data/window.ui`: GtkBuilder declarative XML layout with translatable properties (`translatable="yes"`).
  - `po/POTFILES.in`: Manifest tracking `src/main.c` and `data/window.ui`.
  - `po/en.po`, `po/it.po`, `po/de.po`: Multi-language catalogs.
  - `README.md`: Migration guide detailing before/after diffs from GNU Gettext (`bindtextdomain`/`gettext`) to Verba.
- `examples/migration-cli/`:
  - `c/Makefile`: Dual targets (`make gettext` linking `-lintl` vs `make verba` linking `libverba.a`).
  - `c/src/cli.c`: POSIX CLI tool accepting `--count=N` and printing localized greeting and plural item counts.
  - `rust/Cargo.toml`: Clap 4 and local dependency `verba = { path = "../../../runtime/rust" }`.
  - `rust/src/main.rs`: Idiomatic Rust equivalent of the CLI migration showing `verba::Catalog` ergonomics.
  - `po/messages.pot`, `po/en.po`, `po/fr.po`: Shared PO message catalogs.
  - `README.md`: Step-by-step tutorial comparing C Gettext, C Verba, and Rust Verba.
- `.github/workflows/ci.yml`: Integration of CLI migration compilation and test targets into CI.

**Out of scope**:

- Writing custom Glade/GtkBuilder XML parsers in Go.
- Windows-specific Win32 resource extraction.

---

## Implementation Steps

### Step 1: Drop-In Gettext Macro Compatibility Header

- [ ] Create `examples/migration-gtk-c/include/verba_gettext_compat.h`:
  - Declares `extern verba_catalog_t *g_app_catalog;`.
  - Defines `_(msgid)` mapping to `verba_resolve(g_app_catalog, (msgid), NULL, NULL)`.
  - Defines `C_(context, msgid)` mapping to `verba_resolve(g_app_catalog, (msgid), (context), NULL)`.
  - Defines `ngettext(msgid1, msgid2, n)`:
    - Formats count argument (e.g. `snprintf(buf, sizeof(buf), "count=%lu", (unsigned long)n)`).
    - If `g_app_catalog != NULL`, calls `verba_resolve(g_app_catalog, msgid1, NULL, buf)`.
    - If `g_app_catalog == NULL` or resolution fails, falls back to `(n == 1 ? (msgid1) : (msgid2))`.
  - Defines `verba_set_locale(const char *localedir, const char *locale)` helper that frees old `g_app_catalog` and loads `locales/{locale}.smo`.

### Step 2: C99 GNOME GTK4 Reference Application

- [ ] Create `examples/migration-gtk-c/data/window.ui`:
  - GtkApplicationWindow containing:
    - HeaderBar with title `translatable="yes"`: "Verba GTK Migration Demo".
    - Box with greeting label (`translatable="yes"`: "Welcome to Verba!").
    - Plural demo section: GtkSpinButton (item count) and GtkLabel dynamically updated.
    - Locale switcher: GtkDropDown with locales ("en", "it", "de").
- [ ] Create `examples/migration-gtk-c/src/main.c`:
  - Implements `on_app_startup`: initializes `g_app_catalog = verba_load_file("locales/en.smo");`.
  - Implements `on_app_shutdown`: calls `verba_free(g_app_catalog); g_app_catalog = NULL;`.
  - Implements `on_locale_changed`: reloads catalog for selected locale and updates UI strings.
  - Implements `on_spin_changed`: updates plural count string using `ngettext("%lu active item", "%lu active items", count)`.
- [ ] Create `examples/migration-gtk-c/po/POTFILES.in` listing:

  ```text
  data/window.ui
  src/main.c
  ```

- [ ] Create PO catalogs in `examples/migration-gtk-c/po/`:
  - `en.po`: English source.
  - `it.po`: Italian translation ("Benvenuto in Verba!", "%lu elemento attivo" / "%lu elementi attivi").
  - `de.po`: German translation ("Willkommen bei Verba!", "%lu aktiver Artikel" / "%lu aktive Artikel").
- [ ] Create `examples/migration-gtk-c/meson.build`:
  - Project definition: `project('migration-gtk-c', 'c', version: '0.1.0', default_options: ['c_std=c99'])`.
  - Find dependencies: `dependency('gtk4', version: '>= 4.10')`.
  - Find or link `runtime/core`: includes `../../runtime/core/include` and links `../../runtime/core/build/libverba.a`.
  - Custom target executing `verba compile po/*.po -o locales/`.
  - Executable target compiling `src/main.c` and bundling resources.

### Step 3: Dual POSIX C / Rust Migration CLI Tool

- [ ] Create `examples/migration-cli/po/en.po` and `po/fr.po` with messages:
  - `msgid "cli_welcome"` -> "File Processor CLI v1.0"
  - `msgid "processed_files"` with plural forms:
    - en: `"%lu file processed successfully."` / `"%lu files processed successfully."`
    - fr: `"%lu fichier traité avec succès."` / `"%lu fichiers traités avec succès."`
- [ ] Create `examples/migration-cli/c/src/cli.c`:
  - Accepts CLI flags: `--lang=LANG`, `--count=N`.
  - Includes conditional compilation `#ifdef USE_GETTEXT` vs `#else /* USE_VERBA */`.
  - In Verba mode, includes `verba_gettext_compat.h`, loads `locales/{lang}.smo`, and calls `_()` and `ngettext()`.
- [ ] Create `examples/migration-cli/c/Makefile`:
  - `make gettext`: Compiles with `-DUSE_GETTEXT` and standard `-lintl`.
  - `make verba`: Compiles with `-I../../../runtime/core/include`, links `../../../runtime/core/build/libverba.a`.
  - `make compile-smo`: Runs `verba compile ../po/*.po -o locales/`.
  - `make test`: Runs CLI with various counts and flags, verifying stdout output.
- [ ] Create `examples/migration-cli/rust/Cargo.toml` and `rust/src/main.rs`:
  - Clap 4 CLI parser accepting `--lang` and `--count`.
  - Loads catalog via `verba::Catalog::load_file(&format!("locales/{}.smo", lang))`.
  - Resolves plural messages and prints formatted output.
  - Includes unit tests in `rust/tests/cli_test.rs`.

### Step 4: Documentation & Migration Guide

- [ ] Create `examples/migration-gtk-c/README.md`:
  - Side-by-side code diff showing how to migrate standard GNOME C application from `libintl` to `libverba`.
  - Explanation of zero runtime changes inside UI callback functions.
  - Build instructions with Meson.
- [ ] Create `examples/migration-cli/README.md`:
  - Guide on porting legacy POSIX C utilities to Verba C and Rust.

---

## Verification & Success Criteria

1. **Static Library Linkage**: `examples/migration-gtk-c` and `examples/migration-cli/c` successfully link against `runtime/core/build/libverba.a`.
2. **Fallback Safety**: If catalog files are missing, all macros return raw `msgid` without crashing or segfaulting.
3. **Plural Parity**: Counts of 1, 2, and 5 produce accurate plural categories for English, Italian, German, and French.
4. **CI Integration**: `examples/migration-cli` test suite runs and passes cleanly in CI.
5. **Code Hygiene**: All files conform to `AGENTS.md` and pass `npm run format:md && npm run lint:md`.
