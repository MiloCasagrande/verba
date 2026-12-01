// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import { hashKey } from "./xxhash.js";
import { evaluateCategory, Category, parseOperands } from "./cldr.js";

export const SMO_MAGIC = 0x42524556; // "VERB" in LE uint32

export const EntryType = {
  Static: 0x00,
  Parameterized: 0x01,
  Dynamic: 0x02,
} as const;

export const Flags = {
  LittleEndian: 0x0001,
  Compressed: 0x0002,
  BiDiAuto: 0x0004,
} as const;

export const BIDI_FSI = "\u2068"; // First Strong Isolate
export const BIDI_PDI = "\u2069"; // Pop Directional Isolate

export class VerbaError extends Error {
  constructor(message: string) {
    super(message);
    this.name = "VerbaError";
  }
}

export interface ResolveOptions {
  context?: string;
  locale?: string;
  fallback?: string;
}

export interface LocaleEntry {
  id: string;
  fallbackIdx: number;
  messageCount: number;
  indexTableOffset: number;
  isRTL: boolean;
  indexView: BigUint64Array;
}

const textDecoder = new TextDecoder();

export function isRTLLocale(locale: string): boolean {
  const norm = locale.trim().toLowerCase().replace(/-/g, "_");
  const lang = norm.split("_")[0];
  switch (lang) {
    case "ar":
    case "he":
    case "fa":
    case "ur":
    case "yi":
    case "ps":
    case "sd":
    case "ug":
      return true;
    default:
      return false;
  }
}

function resolveVariable(
  varIdx: number,
  args?: Record<string, unknown> | unknown[]
): { value: unknown; found: boolean } {
  if (!args) {
    return { value: undefined, found: false };
  }

  if (Array.isArray(args)) {
    if (varIdx < args.length) {
      return { value: args[varIdx], found: true };
    }
    return { value: undefined, found: false };
  }

  // 1. Direct index lookup by string key "0", "1", etc. or "$0", "$1"
  const idxStr = varIdx.toString();
  if (idxStr in args) {
    return { value: args[idxStr], found: true };
  }
  if (`$${idxStr}` in args) {
    return { value: args[`$${idxStr}`], found: true };
  }

  // 2. If exactly 1 argument is present, index 0 resolves to it
  const keys = Object.keys(args);
  if (keys.length === 1 && varIdx === 0) {
    return { value: args[keys[0]], found: true };
  }

  // 3. Common semantic names for index 0
  if (varIdx === 0) {
    if ("count" in args) return { value: args.count, found: true };
    if ("n" in args) return { value: args.n, found: true };
    if ("name" in args) return { value: args.name, found: true };
  }

  // 4. Deterministic sorted key fallback
  const sortedKeys = [...keys].sort();
  if (varIdx < sortedKeys.length) {
    return { value: args[sortedKeys[varIdx]], found: true };
  }

  return { value: undefined, found: false };
}

function formatArgValue(val: unknown): string {
  if (val === null || val === undefined) {
    return "";
  }
  if (typeof val === "string") {
    return val;
  }
  if (typeof val === "number" || typeof val === "bigint" || typeof val === "boolean") {
    return val.toString();
  }
  return String(val);
}

function findSelectorValue(args?: Record<string, unknown> | unknown[]): unknown | null {
  if (!args) return null;
  if (Array.isArray(args)) {
    return args.length > 0 ? args[0] : null;
  }
  if ("count" in args) return args.count;
  if ("n" in args) return args.n;
  if ("num" in args) return args.num;
  if ("0" in args) return args["0"];
  const keys = Object.keys(args);
  if (keys.length === 1) {
    return args[keys[0]];
  }
  for (const k of keys) {
    if (parseOperands(args[k]) !== null) {
      return args[k];
    }
  }
  return null;
}

function binarySearchEntry(
  indexView: BigUint64Array,
  msgCount: number,
  targetHash: bigint,
  dataView: DataView,
  indexTableOffset: number
): { entryOffset: number; entryType: number } | null {
  let low = 0;
  let high = msgCount - 1;

  while (low <= high) {
    const mid = (low + high) >> 1;
    const entryHash = indexView[mid * 2];

    if (entryHash === targetHash) {
      const pos = indexTableOffset + mid * 16;
      const entryOffset = dataView.getUint32(pos + 8, true);
      const entryType = dataView.getUint8(pos + 12);
      return { entryOffset, entryType };
    }
    if (entryHash < targetHash) {
      low = mid + 1;
    } else {
      high = mid - 1;
    }
  }

  return null;
}

export function parseArgsAndOptions(
  arg1?: Record<string, unknown> | unknown[] | ResolveOptions,
  arg2?: ResolveOptions
): { args: Record<string, unknown> | unknown[] | undefined; options: ResolveOptions } {
  let args: Record<string, unknown> | unknown[] | undefined;
  let options: ResolveOptions = {};

  if (arg2 !== undefined) {
    args = arg1 as Record<string, unknown> | unknown[];
    options = arg2;
  } else if (arg1 !== undefined) {
    if (Array.isArray(arg1)) {
      args = arg1;
    } else if (typeof arg1 === "object" && arg1 !== null) {
      const keys = Object.keys(arg1);
      const isOnlyOptions =
        keys.length > 0 &&
        keys.every((k) => k === "context" || k === "locale" || k === "fallback");
      if (isOnlyOptions) {
        options = arg1 as ResolveOptions;
      } else {
        args = arg1 as Record<string, unknown>;
      }
    }
  }

  return { args, options };
}

function interpolateFallback(
  fallback: string,
  args?: Record<string, unknown> | unknown[]
): string {
  if (!args) return fallback;
  return fallback.replace(/\{\s*(\$?\w+)\s*\}/g, (match, key) => {
    const cleanKey = key.startsWith("$") ? key.slice(1) : key;
    if (Array.isArray(args)) {
      const idx = Number(cleanKey);
      if (!isNaN(idx) && idx < args.length) return formatArgValue(args[idx]);
    } else if (cleanKey in args) {
      return formatArgValue(args[cleanKey]);
    } else if (key in args) {
      return formatArgValue(args[key]);
    }
    return match;
  });
}

/**
 * Catalog represents a loaded, zero-copy sMO binary catalog.
 */
export class Catalog {
  readonly bytes: Uint8Array;
  readonly dataView: DataView;
  readonly flags: number;
  readonly cldrTableOffset: number;
  readonly cldrTableSize: number;
  readonly cldrBytecode: Uint8Array;
  readonly locales: LocaleEntry[];
  readonly localeMap: Map<string, number>;
  defaultLocaleIdx: number = 0;

  constructor(data: ArrayBuffer | Uint8Array) {
    const uint8 =
      data instanceof Uint8Array
        ? data
        : new Uint8Array(data, 0, data.byteLength);

    this.bytes = uint8;
    this.dataView = new DataView(
      uint8.buffer,
      uint8.byteOffset,
      uint8.byteLength
    );

    const fileSize = uint8.byteLength;
    if (fileSize < 32) {
      throw new VerbaError("sMO binary data out of bounds or corrupted");
    }

    // 1. Validate Primary Header (32 bytes)
    const magic = this.dataView.getUint32(0, true);
    if (magic !== SMO_MAGIC) {
      throw new VerbaError("invalid sMO header: magic mismatch");
    }

    const version = this.dataView.getUint16(4, true);
    if (version !== 1) {
      throw new VerbaError(`unsupported sMO version: expected 1, got ${version}`);
    }

    this.flags = this.dataView.getUint16(6, true);
    const localeCount = this.dataView.getUint16(8, true);
    if (localeCount === 0) {
      throw new VerbaError("no locales present in sMO binary");
    }

    const headerSize = this.dataView.getUint32(12, true);
    if (headerSize !== 32) {
      throw new VerbaError(`invalid header size: expected 32, got ${headerSize}`);
    }

    const cldrOffset = Number(this.dataView.getBigUint64(16, true));
    if (cldrOffset % 8 !== 0 || cldrOffset > fileSize) {
      throw new VerbaError(`sub-table offset violates 8-byte alignment: CLDR offset ${cldrOffset}`);
    }
    this.cldrTableOffset = cldrOffset;

    const localeDirOffset = Number(this.dataView.getBigUint64(24, true));
    if (localeDirOffset % 8 !== 0 || localeDirOffset > fileSize) {
      throw new VerbaError(`sub-table offset violates 8-byte alignment: locale directory offset ${localeDirOffset}`);
    }

    let cldrSize = 0;
    if (localeDirOffset >= cldrOffset) {
      cldrSize = localeDirOffset - cldrOffset;
    }
    this.cldrTableSize = cldrSize;
    this.cldrBytecode = uint8.subarray(cldrOffset, cldrOffset + cldrSize);

    // 2. Parse Locale Directory
    const locEntrySize = 24;
    if (localeDirOffset + localeCount * locEntrySize > fileSize) {
      throw new VerbaError("sMO binary data out of bounds or corrupted");
    }

    this.locales = [];
    this.localeMap = new Map();

    for (let i = 0; i < localeCount; i++) {
      const pos = localeDirOffset + i * locEntrySize;
      const rawId = uint8.subarray(pos, pos + 8);
      const id = textDecoder.decode(rawId).replace(/\0+$/, "");
      const fallbackIdx = this.dataView.getUint16(pos + 8, true);
      const msgCount = this.dataView.getUint32(pos + 10, true);
      const indexTableOffset = Number(this.dataView.getBigUint64(pos + 16, true));

      if (indexTableOffset % 8 !== 0 || indexTableOffset > fileSize) {
        throw new VerbaError(
          `sub-table offset violates 8-byte alignment: index table offset ${indexTableOffset} for locale ${id}`
        );
      }

      const indexTableSize = msgCount * 16;
      if (indexTableOffset + indexTableSize > fileSize) {
        throw new VerbaError("sMO binary data out of bounds or corrupted");
      }

      // Check alignment of all entries in index table
      for (let m = 0; m < msgCount; m++) {
        const msgPos = indexTableOffset + m * 16;
        const entryOffset = this.dataView.getUint32(msgPos + 8, true);
        if (entryOffset % 8 !== 0 || entryOffset > fileSize) {
          throw new VerbaError(
            `sub-table offset violates 8-byte alignment: entry offset ${entryOffset} in locale ${id}`
          );
        }
      }

      // Construct BigUint64Array directly over 8-byte aligned offset
      const absoluteOffset = uint8.byteOffset + indexTableOffset;
      if (absoluteOffset % 8 !== 0) {
        throw new VerbaError(
          `sub-table offset violates 8-byte alignment: buffer offset ${absoluteOffset} unaligned`
        );
      }

      const indexView = new BigUint64Array(
        uint8.buffer,
        absoluteOffset,
        msgCount * 2
      );

      const entry: LocaleEntry = {
        id,
        fallbackIdx,
        messageCount: msgCount,
        indexTableOffset,
        isRTL: isRTLLocale(id),
        indexView,
      };

      this.locales.push(entry);
      this.localeMap.set(id, i);
    }
  }

  static fromBytes(data: ArrayBuffer | Uint8Array): Catalog {
    return new Catalog(data);
  }

  decodeString(offset: number, length: number): string {
    const end = offset + length;
    if (end > this.bytes.length) return "";
    return textDecoder.decode(this.bytes.subarray(offset, end));
  }

  interpolateVariant(
    varOffset: number,
    args?: Record<string, unknown> | unknown[],
    isRTL: boolean = false
  ): string {
    const data = this.bytes;
    if (varOffset + 2 > data.length) {
      return "";
    }

    const segmentCount = this.dataView.getUint16(varOffset, true);
    let pos = varOffset + 2;
    let result = "";

    for (let i = 0; i < segmentCount; i++) {
      if (pos + 5 > data.length) break;
      const segType = data[pos];
      const strOffset = this.dataView.getUint16(pos + 1, true);
      const strLen = this.dataView.getUint16(pos + 3, true);
      pos += 5;

      switch (segType) {
        case 0x00: {
          // Literal UTF-8 text slice
          result += this.decodeString(strOffset, strLen);
          break;
        }
        case 0x01: // Positional parameter
        case 0x02: { // Formatted parameter
          const { value, found } = resolveVariable(strOffset, args);
          const paramStr = found ? formatArgValue(value) : `{${strOffset}}`;
          if (isRTL) {
            result += BIDI_FSI + paramStr + BIDI_PDI;
          } else {
            result += paramStr;
          }
          break;
        }
      }
    }

    return result;
  }

  private findEntry(
    startIdx: number,
    h: bigint
  ): { loc: LocaleEntry; entryOffset: number; entryType: number } | null {
    let currentIdx = startIdx;
    for (
      let hops = 0;
      hops < this.locales.length &&
      currentIdx >= 0 &&
      currentIdx < this.locales.length;
      hops++
    ) {
      const loc = this.locales[currentIdx];
      const entry = binarySearchEntry(
        loc.indexView,
        loc.messageCount,
        h,
        this.dataView,
        loc.indexTableOffset
      );
      if (entry) {
        return { loc, ...entry };
      }
      if (
        loc.fallbackIdx === 0xffff ||
        loc.fallbackIdx >= this.locales.length ||
        loc.fallbackIdx === currentIdx
      ) {
        break;
      }
      currentIdx = loc.fallbackIdx;
    }
    return null;
  }

  lookup(context: string, id: string): string | null {
    const hit = this.findEntry(this.defaultLocaleIdx, hashKey(context, id));
    if (!hit || hit.entryType !== EntryType.Static) {
      return null;
    }
    const strOffset = this.dataView.getUint16(hit.entryOffset + 3, true);
    const strLen = this.dataView.getUint16(hit.entryOffset + 5, true);
    return this.decodeString(strOffset, strLen);
  }

  /**
   * Resolves through this catalog's locale fallback chain without applying the
   * in-code (tier-3) fallback. Returns null when no locale in the chain matches.
   */
  resolveMessage(
    id: string,
    args?: Record<string, unknown> | unknown[],
    context: string = "",
    targetLocale?: string
  ): string | null {
    let locIdx = this.defaultLocaleIdx;
    if (targetLocale && this.localeMap.has(targetLocale)) {
      locIdx = this.localeMap.get(targetLocale)!;
    }
    const hit = this.findEntry(locIdx, hashKey(context, id));
    if (!hit) return null;
    const { loc, entryOffset, entryType } = hit;
    const isRTL = loc.isRTL || (this.flags & Flags.BiDiAuto) !== 0;
    switch (entryType) {
      case EntryType.Static: {
        const strOffset = this.dataView.getUint16(entryOffset + 3, true);
        const strLen = this.dataView.getUint16(entryOffset + 5, true);
        return this.decodeString(strOffset, strLen);
      }
      case EntryType.Parameterized:
        return this.interpolateVariant(entryOffset, args, isRTL);
      case EntryType.Dynamic: {
        const selVal = findSelectorValue(args);
        const category = evaluateCategory(loc.id, this.cldrBytecode, selVal);
        const varOffset = this.dataView.getUint16(entryOffset + category * 2, true);
        return this.interpolateVariant(varOffset, args, isRTL);
      }
      default:
        return null;
    }
  }

  t(
    id: string,
    arg1?: Record<string, unknown> | unknown[] | ResolveOptions,
    arg2?: ResolveOptions
  ): string {
    const { args, options } = parseArgsAndOptions(arg1, arg2);
    const hit = this.resolveMessage(id, args, options.context ?? "", options.locale);
    if (hit !== null) return hit;
    if (options.fallback !== undefined) {
      return interpolateFallback(options.fallback, args);
    }
    return id;
  }

  T(
    id: string,
    arg1?: Record<string, unknown> | unknown[] | ResolveOptions,
    arg2?: ResolveOptions
  ): string {
    return this.t(id, arg1, arg2);
  }
}

/**
 * Runtime manages multiple catalogs and active locale resolution.
 */
export class VerbaRuntime {
  private catalogs: Map<string, Catalog> = new Map();
  private primary: Catalog | null = null;
  private currentLocale: string = "";

  constructor(catalogOrBuffer?: Catalog | ArrayBuffer | Uint8Array) {
    if (catalogOrBuffer) {
      if (catalogOrBuffer instanceof Catalog) {
        this.loadCatalog(catalogOrBuffer);
      } else {
        this.loadBytes(catalogOrBuffer);
      }
    }
  }

  loadCatalog(catalog: Catalog): void {
    for (const loc of catalog.locales) {
      this.catalogs.set(loc.id, catalog);
    }
    if (!this.primary) {
      this.primary = catalog;
      this.currentLocale = catalog.locales[0]?.id ?? "";
    }
  }

  loadBytes(data: ArrayBuffer | Uint8Array): Catalog {
    const catalog = Catalog.fromBytes(data);
    this.loadCatalog(catalog);
    return catalog;
  }

  setLocale(locale: string): void {
    this.currentLocale = locale;
  }

  getLocale(): string {
    return this.currentLocale;
  }

  t(
    id: string,
    arg1?: Record<string, unknown> | unknown[] | ResolveOptions,
    arg2?: ResolveOptions
  ): string {
    const { args, options } = parseArgsAndOptions(arg1, arg2);
    if (this.primary) {
      const effectiveLocale = options.locale || this.currentLocale;
      const context = options.context ?? "";
      const target = this.catalogs.get(effectiveLocale) ?? this.primary;
      const hit = target.resolveMessage(id, args, context, effectiveLocale);
      if (hit !== null) return hit;
      if (target !== this.primary) {
        const primaryHit = this.primary.resolveMessage(id, args, context);
        if (primaryHit !== null) return primaryHit;
      }
    }
    if (options.fallback !== undefined) {
      return interpolateFallback(options.fallback, args);
    }
    return id;
  }

  T(
    id: string,
    arg1?: Record<string, unknown> | unknown[] | ResolveOptions,
    arg2?: ResolveOptions
  ): string {
    return this.t(id, arg1, arg2);
  }
}
