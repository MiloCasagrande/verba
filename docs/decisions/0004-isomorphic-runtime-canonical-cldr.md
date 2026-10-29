# ADR-004: Isomorphic Zero-Parser Runtime and Canonical CLDR Rule Tables

## Status

Accepted

## Date

2026-10-29

## Context

Full-stack applications with Server-Side Rendering (SSR) and client-side hydration (e.g. Go backend rendering HTML + React/Vue frontend hydrating in browser, or Node SSR + Browser) frequently suffer from **hydration mismatch / UI flicker** when localizing dynamic strings.
Root causes of hydration mismatches:

1. Vendor/version discrepancies in host `Intl` implementations (e.g., Safari on iOS vs. Chrome on Android vs. Go's `golang.org/x/text` may run different CLDR data versions with conflicting plural category boundaries for certain languages).
2. Differences in how server and client format interpolated numbers and currencies (e.g. Go standard library printing `1234.56` without grouping, while Safari outputs non-breaking space `\u00A0` and Chrome outputs narrow non-breaking space `\u202F` in French `1 234,56`).
3. Modulo-dependent plural rules (e.g. Polish, Arabic) that cannot be resolved via simple integer ranges.

Key requirements:

- Absolute bit-for-bit isomorphic string output given the same input context across Go, Python, Node, and Browser.
- Zero hydration flicker on initial page load.
- Minimal client runtime footprint (under 5KB gzipped) without packaging the full Unicode CLDR database in browser JS bundles.

## Decision

We enforce a **Canonical Rule Table Model** combined with **Embedded Number Formatting & Modulo Bytecode**:

1. **Compact CLDR Modulo Bytecode in `sMO`:** Rather than static ranges or host `Intl.PluralRules`, `verba compile` packages compact 8-byte bytecode instructions (`[Type, Operand, Modulus, Min, Max]`) directly into `sMO`. This accurately evaluates modulo-based rules for Slavic, Baltic, and Semitic languages across both cardinal and ordinal forms in under 128 bytes per locale.
2. **Canonical Number Separator Symbols:** `sMO` locale descriptors explicitly embed canonical decimal and grouping separator characters (e.g., explicit narrow non-breaking space `\u202F`), ensuring identical number formatting in Go SSR and client hydration.
3. **BiDi Parameter Isolation:** For RTL locales (Arabic, Hebrew, Persian), dynamic interpolated parameters are automatically enclosed in Unicode First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`), preventing punctuation flipping and text direction corruption.
4. **Deterministic Fallback Pipeline:** A 3-tier fallback (Active Locale $\rightarrow$ Parent Locale $\rightarrow$ In-Code Raw String + Parameter Replacer) ensures predictable rendering even when strings are missing.

## Alternatives Considered

### Relying Exclusively on Host `Intl.PluralRules`

- **Pros:** Zero bundle size overhead for plural rule evaluation in modern browsers.
- **Cons:** Browser version skew and differences between Go/Python ICU libraries and browser `Intl` lead to hydration mismatches in languages with nuanced plurals (e.g. Russian, Polish, Arabic, Welsh).
- **Rejected:** Breaches the core "guaranteed isomorphism" value proposition of Verba.

### Bundling Full CLDR / ICU in Every Runtime

- **Pros:** Full linguistic coverage for every possible rule.
- **Cons:** Bloats client-side bundles by megabytes; unsuitable for performance-critical web applications.
- **Rejected:** Unacceptable client performance overhead.

## Consequences

- Verba guarantees 100% bit-for-bit rendering equality between server-rendered HTML and client hydration.
- The `sMO` binary remains self-contained: each locale bundle carries only the compiled bytecode necessary for its own resolution.
- Client-side runtime code size remains tiny and fast, executing in microseconds with zero runtime parsing.
