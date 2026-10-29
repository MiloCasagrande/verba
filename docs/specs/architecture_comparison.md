# Architecture Comparison: PEL vs. MF2

As Verba evolved, we evaluated two distinct approaches for how semantic intelligence and localization rules should be represented and processed. This document records the comparison that informed **[ADR-001](../decisions/0001-po-envelope-with-mf2-syntax.md)** and **[ADR-002](../decisions/0002-smo-binary-format-decision-trees.md)**.

## Approach A: The PEL-based Engine (Historical Draft)

_A "Variant-Centric" model where logic is stored via custom discrete predicates (e.g., `count > 1`, `gender == 'f'`)._

### Pros (PEL)

- **Extreme Runtime Simplicity**: The runtime engine is a basic boolean condition checker.
- **Low Toolchain Complexity**: Does not require parsing a formal template grammar.

### Cons (PEL)

- **Incompatible with Translation Tooling**: Every Translation Management System (Crowdin, Transifex, Lokalise) and editor (Poedit) is unable to parse or validate custom PEL syntax.
- **Low Expressivity & High Manual Effort**: Multidimensional rules (e.g. plural combined with gender) require writing repetitive combinatorial predicates by hand.
- **Proprietary Ecosystem**: Creates an isolated standard with no community or tooling support.

---

## Approach B: The MF2-based Engine with PO Envelope (Adopted)

_A standard-compliant model using **Unicode MessageFormat 2.0 (MF2)** syntax inside **GNU Gettext PO** files, compiled into pre-computed **sMO** decision tables via a two-stage unrolling pipeline._

### Pros (MF2 + PO)

- **Standardization & TMS Compatibility**: Integrates seamlessly with existing PO workflows and translation agencies while leveraging the official Unicode MF2 standard.
- **High Expressivity**: Easily handles complex multi-variable selectors (`.match $count $gender`) and CLDR plural categories.
- **Maximum Runtime Performance**: The `verba compile` step unrolls MF2 rules into pre-compiled binary decision trees inside `sMO`, so runtimes remain lightweight, zero-parser, and fast.

### Cons (MF2 + PO)

- **Toolchain Complexity**: The `verba compile` toolchain must embed an MF2 parser and CLDR rule validator at build time.

---

## Summary Matrix

| Feature               | Approach A (PEL)              | Approach B (MF2 + PO — Adopted)            |
| :-------------------- | :---------------------------- | :----------------------------------------- |
| **Complexity**        | Low in CLI, High in Authoring | Handled in Build Step (`verba compile`)    |
| **Expressivity**      | Moderate                      | Maximum (Unicode standard)                 |
| **Standardization**   | Proprietary                   | Industry Standard (Unicode MF2 + Gettext)  |
| **Runtime Speed**     | Direct                        | Direct $O(1)$ (via unrolled binary tables) |
| **TMS Compatibility** | None                          | Full (standard PO interchange)             |

**Conclusion:** Verba adopts **Approach B**. Architectural details are codified in [ADR-001](../decisions/0001-po-envelope-with-mf2-syntax.md) and [ADR-002](../decisions/0002-smo-binary-format-decision-trees.md).
