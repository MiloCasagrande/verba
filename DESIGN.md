# Verba Design System & Token Specification (`DESIGN.md`)

Welcome to the **Verba** visual design system. This document defines the brand identity, design tokens, color palette, typography, and component styling rules governing the Verba web platform (`website/`) and documentation portal.

---

## 1. Design Philosophy

Verba’s design language is built on four core pillars:

1. **Precision & Zero Overhead**: The interface reflects the engine it documents: fast, lightweight, predictable, and devoid of unnecessary runtime weight.
2. **Typography-First Internationalization**: As a project dedicated to _Words, everywhere_, typography is treated with extreme care. Typefaces are legible across diverse script systems and render with crisp metrics.
3. **Engineered Clarity with Open Props**: Visual rhythm, spacing, and fluid scales are powered by [Open Props](https://open-props.style/) CSS custom properties, avoiding heavyweight CSS frameworks while providing mathematically sound scales.
4. **Accessible by Default**: All text and interactive surfaces strictly meet WCAG 2.1 AA standards, with primary body copy achieving WCAG AAA contrast ratios in both light and dark modes.

---

## 2. Brand Identity & Logo Design

### 2.1 Visual Metaphor

The Verba brand mark unites two foundational concepts:

- **Linguistic Delimiters**: Stylized brackets and quotation marks (`« »`, `{ }`, `< >`) that signify message extraction, placeholders, and language syntax.
- **Binary Apex**: Two 45-degree angled vector chevron facets that converge upward into a forward-pointing apex, representing Ahead-of-Time compilation, binary efficiency, and zero-parser throughput.

### 2.2 Vector Specifications & Geometry

The logo mark is constructed on a 64x64 grid with pure SVG vector geometry:

```xml
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none">
  <defs>
    <linearGradient id="verba-indigo" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#4f46e5" />
      <stop offset="100%" stop-color="#3730a3" />
    </linearGradient>
    <linearGradient id="verba-teal" x1="0%" y1="0%" x2="100%" y2="100%">
      <stop offset="0%" stop-color="#2dd4bf" />
      <stop offset="100%" stop-color="#0f766e" />
    </linearGradient>
  </defs>
  <!-- Left linguistic facet (Indigo) -->
  <path d="M12 16L32 48L24 48L8 16Z" fill="url(#verba-indigo)" />
  <!-- Right compilation facet (Teal) -->
  <path d="M52 16L32 48L40 48L56 16Z" fill="url(#verba-teal)" />
  <!-- Center focal apex -->
  <circle cx="32" cy="20" r="4" fill="#2dd4bf" />
</svg>
```

- **Full Wordmark (`website/src/assets/logo.svg`)**:
  Pairs the vector mark with "verba" set in Inter SemiBold with geometric tracking (-0.02em) and the brand descriptor "_Words, everywhere_".
- **Standalone Mark (`website/src/assets/logo-mark.svg`)**:
  The 64x64 icon used for site navigation headers, GitHub repo avatar, and CLI terminal output.
- **Favicon (`website/src/assets/favicon.svg`)**:
  High-contrast vector favicon adapting dynamically to browser light and dark appearance via `@media (prefers-color-scheme: dark)`.

---

## 3. Color Palette & Semantic Tokens

Verba leverages Open Props OKLCH color scales to guarantee perceptual uniformity across all display profiles.

### 3.1 Brand & Accent Colors

| Role               | Light Mode Value       | Dark Mode Value        | Open Props Token                        | Hex Fallback (L/D)        |
| :----------------- | :--------------------- | :--------------------- | :-------------------------------------- | :------------------------ |
| **Brand Primary**  | `var(--indigo-9)`      | `var(--indigo-4)`      | Primary identity, headings, buttons     | `#3730a3` / `#818cf8`     |
| **Brand Accent**   | `var(--teal-7)`        | `var(--teal-4)`        | Highlighting, speed badges, active tabs | `#0f766e` / `#2dd4bf`     |
| **Brand Gradient** | `linear-gradient(...)` | `linear-gradient(...)` | Hero banners, primary badge borders     | Indigo $\rightarrow$ Teal |
| **Success**        | `var(--green-8)`       | `var(--green-4)`       | Passing tests, verified badges          | `#166534` / `#4ade80`     |
| **Warning**        | `var(--yellow-8)`      | `var(--yellow-4)`      | Migration cautions, fallback alerts     | `#854d0e` / `#facc15`     |
| **Danger / Error** | `var(--red-8)`         | `var(--red-4)`         | Syntax errors, broken references        | `#991b1b` / `#f87171`     |

### 3.2 Neutral Surfaces & Elevation

| Surface Token | Light Theme (Open Props)     | Dark Theme (Open Props)      | Semantic Purpose                           |
| :------------ | :--------------------------- | :--------------------------- | :----------------------------------------- |
| `--surface-1` | `var(--gray-0)` (`#f8fafc`)  | `var(--gray-12)` (`#0f172a`) | Main viewport background                   |
| `--surface-2` | `var(--gray-1)` (`#f1f5f9`)  | `var(--gray-11)` (`#1e293b`) | Navigation bars, cards, sidebar panels     |
| `--surface-3` | `var(--gray-2)` (`#e2e8f0`)  | `var(--gray-10)` (`#334155`) | Borders, table headers, hover backgrounds  |
| `--surface-4` | `var(--gray-3)` (`#cbd5e1`)  | `var(--gray-9)` (`#475569`)  | Interactive borders, focus boundaries      |
| `--text-1`    | `var(--gray-12)` (`#0f172a`) | `var(--gray-0)` (`#f8fafc`)  | Primary high-contrast body and headers     |
| `--text-2`    | `var(--gray-8)` (`#64748b`)  | `var(--gray-4)` (`#94a3b8`)  | Secondary descriptions, captions, metadata |
| `--code-bg`   | `var(--gray-1)` (`#f1f5f9`)  | `var(--gray-12)` (`#0b0f19`) | Preformatted code block surface            |

---

## 4. Typography & Fluid Scaling

### 4.1 Typeface Families

- **System UI / Sans-Serif**:
  `--font-sans: 'Inter', system-ui, -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;`
  Used for all prose, headings, button labels, and UI navigation.
- **Monospace**:
  `--font-mono: 'JetBrains Mono', 'Fira Code', ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;`
  Used for code snippets, binary byte offsets, CLI flags, and inline tokens.

### 4.2 Fluid Typography Hierarchy

Fluid scales scale proportionately from mobile (320px) to desktop (1440px) without discrete breakpoint jumps:

- **Hero Title (`H1`)**: `var(--font-size-fluid-3)` (2.5rem – 4rem), weight 800, line-height 1.1.
- **Section Heading (`H2`)**: `var(--font-size-fluid-2)` (1.75rem – 2.5rem), weight 700, line-height 1.25.
- **Subsection Heading (`H3`)**: `var(--font-size-fluid-1)` (1.25rem – 1.75rem), weight 600, line-height 1.35.
- **Body Regular**: `var(--font-size-1)` (1rem / 16px), weight 400, line-height 1.6.
- **Caption / Metadata**: `var(--font-size-0)` (0.875rem / 14px), weight 400, line-height 1.5.

---

## 5. Spacing, Borders, and Elevation

- **Spacing Scale**:
  Adheres to Open Props geometric spacing:
  `--size-1` (4px), `--size-2` (8px), `--size-3` (12px), `--size-4` (16px), `--size-5` (24px), `--size-6` (32px), `--size-7` (40px), `--size-8` (48px), `--size-9` (56px), `--size-10` (64px).
- **Border Radii**:
  - Interactive badges and tags: `--radius-pill` (9999px).
  - Buttons and inputs: `--radius-2` (4px).
  - Cards and dialog containers: `--radius-3` (8px).
- **Elevation Shadows**:
  - Cards & snippets: `--shadow-1`.
  - Dropdown menus & popovers: `--shadow-3`.
  - Floating modals & visualizer tooltips: `--shadow-5`.

---

## 6. Starlight & Astro Theme Binding

To preserve seamless styling across Starlight documentation pages, Starlight CSS custom properties are mapped in `website/src/styles/starlight.css`:

```css
:root {
  --sl-color-accent-low: var(--indigo-2);
  --sl-color-accent: var(--brand-primary);
  --sl-color-accent-high: var(--indigo-11);
  --sl-color-white: var(--text-1);
  --sl-color-gray-1: var(--text-2);
  --sl-color-gray-2: var(--surface-4);
  --sl-color-gray-3: var(--surface-3);
  --sl-color-gray-5: var(--surface-2);
  --sl-color-gray-6: var(--surface-1);
  --sl-font-system: var(--font-sans);
  --sl-font-mono: var(--font-mono);
}
```

---

## 7. Interactive Component Tokens

### 7.1 Multi-Language Code Snippet Tabs

- **Active Tab Border**: `2px solid var(--brand-accent)`
- **Inactive Tab Background**: `transparent`
- **Hover Tab Background**: `var(--surface-3)`
- **Code Container Background**: `var(--code-bg)`

### 7.2 Binary Visualizer & Playgrounds

- **Byte Offset Labels**: `var(--font-mono)`, color `var(--text-2)`.
- **Active Byte Highlighting**: background `var(--teal-2)` (light) / `var(--teal-9)` (dark), border `1px solid var(--brand-accent)`.
- **Operand Match Badges**: background `var(--indigo-2)`, text `var(--brand-primary)`.
