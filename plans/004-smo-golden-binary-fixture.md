# Plan 004: sMO Golden Binary Fixture and Test Vector Generator

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Compare `docs/specs/data_model_and_format.md` header structure (32 bytes, `VERB` magic) against the current live specification.

## Status

- **Priority**: P1
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/001-git-init-and-gitignore.md, plans/002-agents-rules-contract.md
- **Category**: tests
- **Planned at**: commit `uncommitted`, 2026-10-29

## Why this matters

[`docs/specs/data_model_and_format.md`](docs/specs/data_model_and_format.md) specifies the `sMO` format in prose and ASCII diagrams. However, implementing zero-parser readers across Go, Python, TypeScript, and Rust without a byte-exact ground-truth reference file risks subtle, divergent parsing bugs (endianness mismatches, offset alignment errors, incorrect modulo bytecode evaluations). Creating a deterministic golden binary generator and reference fixture (`testdata/fixtures/minimal.smo`) establishes the universal test vector that proves all 4 runtimes can parse the exact same binary before the `verba compile` CLI is even built.

## Current state

- Binary layout defined in [`docs/specs/data_model_and_format.md`](docs/specs/data_model_and_format.md):
  - 32-byte header with magic `VERB` (`0x56 0x45 0x52 0x42`)
  - 8-byte alignment on all tables (`offset % 8 === 0`)
  - CLDR modulo bytecode instructions (`[Type, Operand, Modulus, Min, Max]`)
  - Hash index entries (`xxhash64(msgctxt + "\x00" + msgid)`)
- No test fixtures or binary generation scripts exist in the repository.

## Commands you will need

| Purpose            | Command                                               | Expected on success                             |
| :----------------- | :---------------------------------------------------- | :---------------------------------------------- |
| Generate fixture   | `python3 scripts/generate_golden_smo.py`              | exit 0, outputs `testdata/fixtures/minimal.smo` |
| Inspect binary     | `xxd -g 1 testdata/fixtures/minimal.smo \| head -n 4` | shows magic `56 45 52 42`                       |
| Validate alignment | `python3 scripts/verify_smo_alignment.py`             | exit 0, reports all tables 8-byte aligned       |

## Scope

**In scope**:

- `scripts/generate_golden_smo.py` (create standalone reference generator using Python 3 standard library `struct`)
- `scripts/verify_smo_alignment.py` (create alignment and layout validator)
- `testdata/fixtures/minimal.smo` (generated binary test vector)
- `testdata/fixtures/minimal.json` (ground-truth description of expected lookups and outputs)

**Out of scope**:

- Implementing the full `verba compile` compiler (belongs to Roadmap Phase 1)
- Authoring runtime library code in Go or JavaScript (belongs to Roadmap Phase 2)

## Git workflow

- Branch: `advisor/004-golden-smo-fixture`
- Commit message: `test: add golden sMO binary fixture and reference verification script`

## Steps

### Step 1: Create Fixture and Script Directories

```bash
mkdir -p testdata/fixtures scripts
```

**Verify**: `test -d testdata/fixtures && test -d scripts` $\rightarrow$ exit 0.

### Step 2: Implement `scripts/generate_golden_smo.py`

Write a standalone script using Python's `struct` module (standard library only, zero external pip packages) that constructs a valid `sMO` binary for locale `en_US` containing 3 test strings:

1. **Static message**:
   - `msgid`: `"hello_world"`
   - `msgctxt`: `""`
   - Content: `"Hello, World!"`
2. **Parameterized message (variable only)**:
   - `msgid`: `"welcome_user"`
   - `msgctxt`: `""`
   - Segments: `[Literal("Welcome back, "), Var(0), Literal("!")]`
   - Test call: `args: ["Alice"]` $\rightarrow$ `"Welcome back, Alice!"`
3. **Dynamic selector message (plural)**:
   - `msgid`: `"items_count"`
   - `msgctxt`: `"cart"`
   - Selectors: CLDR Cardinal Plural:
     - `one`: `[Literal("You have 1 item in your cart.")]`
     - `other`: `[Literal("You have "), Var(0), Literal(" items in your cart.")]`

The script must:

- Write the 32-byte header with Little-Endian fields (`<4sHHHIIQQ` or equivalent).
- Pad sections with `\x00` so that:
  - Header is 32 bytes.
  - CLDR table starts at offset 32 (8-byte aligned).
  - Locale directory starts at 8-byte aligned offset.
  - Hash index table starts at 8-byte aligned offset.
  - Variant descriptor pool starts at 8-byte aligned offset.
  - String pool starts at 8-byte aligned offset.
- Compute 64-bit composite hashes using `hashlib` or standard 64-bit xxhash algorithm.

**Verify**: Run `python3 scripts/generate_golden_smo.py` $\rightarrow$ creates `testdata/fixtures/minimal.smo`.

### Step 3: Implement `scripts/verify_smo_alignment.py`

Write a verification script that reads any `.smo` file and asserts:

1. File size $\ge 32$ bytes.
2. Magic bytes equal `b"VERB"`.
3. Version equals `0x0001`.
4. `CLDR Table Offset % 8 == 0`.
5. `Locale Directory Offset % 8 == 0`.
6. For each locale, `Index Table Offset % 8 == 0`.
7. All section boundaries lie strictly within `[0, file_size]`.

Run verification against the generated fixture:

```bash
python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo
```

**Verify**: Output confirms all assertions pass with exit code 0.

### Step 4: Create Ground-Truth Specification (`testdata/fixtures/minimal.json`)

Document the expected test assertions for runtime implementations:

```json
{
  "file": "minimal.smo",
  "locale": "en_US",
  "cases": [
    {
      "id": "hello_world",
      "context": "",
      "args": {},
      "expected": "Hello, World!"
    },
    {
      "id": "welcome_user",
      "context": "",
      "args": { "name": "Alice" },
      "expected": "Welcome back, Alice!"
    },
    {
      "id": "items_count",
      "context": "cart",
      "args": { "count": 1 },
      "expected": "You have 1 item in your cart."
    },
    {
      "id": "items_count",
      "context": "cart",
      "args": { "count": 5 },
      "expected": "You have 5 items in your cart."
    }
  ]
}
```

**Verify**: `test -f testdata/fixtures/minimal.json` $\rightarrow$ exit 0.

## Test plan

- Run `python3 scripts/generate_golden_smo.py` to regenerate fixture from clean state.
- Run `python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo`.
- Inspect header bytes using `hexdump` or `od` to ensure magic bytes are `0x56 0x45 0x52 0x42` and header size is 32 bytes.

## Done criteria

- [ ] `scripts/generate_golden_smo.py` exists and requires only Python 3 standard library.
- [ ] `testdata/fixtures/minimal.smo` exists and passes all alignment checks.
- [ ] `scripts/verify_smo_alignment.py` exists and exits 0 on `minimal.smo`.
- [ ] `testdata/fixtures/minimal.json` exists with complete test cases.
- [ ] `plans/README.md` status row updated to DONE.

## STOP conditions

- If any table offset is not divisible by 8, stop and fix padding in `generate_golden_smo.py`.
- If Python 3 standard library cannot produce Little-Endian structures, stop and report.

## Maintenance notes

- When new linguistic features (like BiDi isolation flags or range plural bytecodes) are added to `sMO`, add corresponding cases to this generator script.
