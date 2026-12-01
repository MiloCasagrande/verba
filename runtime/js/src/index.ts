// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

export {
  Catalog,
  VerbaRuntime,
  VerbaError,
  EntryType,
  Flags,
  BIDI_FSI,
  BIDI_PDI,
  isRTLLocale,
  parseArgsAndOptions,
} from "./runtime.js";
export type { ResolveOptions, LocaleEntry } from "./runtime.js";

export {
  Category,
  RuleType,
  Operand,
  parseOperands,
  decodeInstruction,
  matchInstruction,
  evaluateCategory,
} from "./cldr.js";
export type { Instruction, CLDROperands } from "./cldr.js";

export { xxhash64, hashKey } from "./xxhash.js";

export {
  VerbaContext,
  VerbaProvider,
  useVerba,
  T,
} from "./react.js";
export type {
  VerbaContextValue,
  VerbaProviderProps,
  TProps,
} from "./react.js";

export {
  VerbaTextElement,
  setDefaultCatalog,
  registerVerbaElement,
} from "./dom.js";
