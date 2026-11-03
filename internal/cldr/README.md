# CLDR Plural Modulo Engine (`internal/cldr`)

## Overview

`internal/cldr` generates pre-compiled plural rule instructions for Unicode CLDR cardinal and ordinal plural evaluation. Instead of embedding full CLDR database tables or runtime expression engines, it compiles plural rules into compact 8-byte bytecode instructions for direct zero-parser execution in runtime readers.

## Interface

- `type Instruction struct`: 8-byte modulo rule instruction (`RuleType`, `Operand`, `Modulus`, `RangeMin`, `RangeMax`).
- `func (inst Instruction) Encode() []byte`: Encodes instruction into 8 little-endian bytes.
- `func RulesForLocale(locale string) []Instruction`: Retrieves compiled bytecode instructions for a requested locale string.
- `func EncodeBytecode(locale string) []byte`: Returns serialized byte slice representing plural bytecode for the specified locale.
- `RuleTypeCardinal`, `RuleTypeOrdinal`: Plural rule type constants.
- `OperandN`, `OperandI`, `OperandV`, `OperandF`, `OperandT`, `OperandW`: CLDR operand constants.
- `CategoryZero`, `CategoryOne`, `CategoryTwo`, `CategoryFew`, `CategoryMany`, `CategoryOther`: Plural category index constants.

## Invariants

- Bytecode instructions are strictly 8 bytes long, encoded with Standard Little-Endian integers.
- Operand definitions and category assignments map 1:1 to official Unicode CLDR specifications.
- Every supported locale maps to a deterministic sequence of evaluation instructions ending with fallback to `CategoryOther`.

## Side Effects

- None (pure in-memory rule mapping and encoding).

## Verification

- Run: `go test -v ./internal/compiler/...`
- Run: `go test -v ./runtime/go/...`
