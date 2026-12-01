// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import { hashKey } from "./xxhash.js";
import { evaluatePlural, Category, parseOperands, INSTRUCTION_SIZE } from "./cldr.js";

export const SMO_MAGIC = 0x42524556; // "VERB" in LE uint32
export const SMO_VERSION = 2;

const HEADER_SIZE = 32;
const LOCALE_ENTRY_SIZE = 40;
const LOCALE_ID_SIZE = 16;
const INDEX_ENTRY_SIZE = 16;
const VARIANT_HEADER_SIZE = 4;
const SEGMENT_SIZE = 12;
const MATRIX_HEADER_SIZE = 40;
const EXACT_ENTRY_SIZE = 16;
const NO_FALLBACK = 0xffff;
const SEG_LITERAL = 0x00;
const SEG_VARIABLE = 0x01;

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
  plural: Uint8Array;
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

/** Looks up a named argument; numeric names also index positional arrays. */
function lookupArg(
  name: string,
  args?: Record<string, unknown> | unknown[]
): { value: unknown; found: boolean } {
  if (!args) return { value: undefined, found: false };
  if (Array.isArray(args)) {
    const idx = /^\d+$/.test(name) ? Number(name) : -1;
    return idx >= 0 && idx < args.length
      ? { value: args[idx], found: true }
      : { value: undefined, found: false };
  }
  return Object.prototype.hasOwnProperty.call(args, name)
    ? { value: args[name], found: true }
    : { value: undefined, found: false };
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

    const view = this.dataView;
    const version = view.getUint16(4, true);
    if (version !== SMO_VERSION) {
      throw new VerbaError(`unsupported sMO version: expected ${SMO_VERSION}, got ${version}`);
    }

    this.flags = view.getUint16(6, true);
    const localeCount = view.getUint16(8, true);
    if (localeCount === 0) {
      throw new VerbaError("no locales present in sMO binary");
    }

    const headerSize = view.getUint32(12, true);
    if (headerSize !== HEADER_SIZE) {
      throw new VerbaError(`invalid header size: expected ${HEADER_SIZE}, got ${headerSize}`);
    }

    const pluralSection = Number(view.getBigUint64(16, true));
    if (pluralSection % 8 !== 0 || pluralSection > fileSize) {
      throw new VerbaError(`sub-table offset violates 8-byte alignment: plural table offset ${pluralSection}`);
    }

    const localeDirOffset = Number(view.getBigUint64(24, true));
    if (localeDirOffset % 8 !== 0 || localeDirOffset > fileSize) {
      throw new VerbaError(`sub-table offset violates 8-byte alignment: locale directory offset ${localeDirOffset}`);
    }
    if (localeDirOffset + localeCount * LOCALE_ENTRY_SIZE > fileSize) {
      throw new VerbaError("sMO binary data out of bounds or corrupted");
    }

    this.locales = [];
    this.localeMap = new Map();

    for (let i = 0; i < localeCount; i++) {
      const pos = localeDirOffset + i * LOCALE_ENTRY_SIZE;
      const id = textDecoder.decode(uint8.subarray(pos, pos + LOCALE_ID_SIZE)).replace(/\0+$/, "");
      const fallbackIdx = view.getUint16(pos + 16, true);
      const msgCount = view.getUint32(pos + 20, true);
      const indexTableOffset = Number(view.getBigUint64(pos + 24, true));
      const pluralOffset = view.getUint32(pos + 32, true);
      const pluralSize = view.getUint32(pos + 36, true);

      if (indexTableOffset % 8 !== 0 || indexTableOffset + msgCount * INDEX_ENTRY_SIZE > fileSize) {
        throw new VerbaError(`sub-table offset violates 8-byte alignment or bounds: index table for locale ${id}`);
      }
      if (pluralOffset % 8 !== 0 || pluralSize % INSTRUCTION_SIZE !== 0 || pluralOffset + pluralSize > fileSize) {
        throw new VerbaError(`sMO binary data out of bounds or corrupted: plural table for locale ${id}`);
      }

      // Verify alignment, type, and minimum size of every indexed entry
      for (let m = 0; m < msgCount; m++) {
        const msgPos = indexTableOffset + m * INDEX_ENTRY_SIZE;
        const entryOffset = view.getUint32(msgPos + 8, true);
        if (entryOffset % 8 !== 0) {
          throw new VerbaError(`sub-table offset violates 8-byte alignment: entry offset ${entryOffset} in locale ${id}`);
        }
        const entryType = uint8[msgPos + 12];
        let minSize: number;
        if (entryType === EntryType.Static || entryType === EntryType.Parameterized) {
          minSize = VARIANT_HEADER_SIZE;
        } else if (entryType === EntryType.Dynamic) {
          minSize = MATRIX_HEADER_SIZE;
        } else {
          throw new VerbaError(`sMO binary data out of bounds or corrupted: unknown entry type ${entryType} in locale ${id}`);
        }
        if (entryOffset + minSize > fileSize) {
          throw new VerbaError(`sMO binary data out of bounds or corrupted: entry at ${entryOffset} truncated in locale ${id}`);
        }
      }

      // Construct BigUint64Array directly over 8-byte aligned offset
      const absoluteOffset = uint8.byteOffset + indexTableOffset;
      if (absoluteOffset % 8 !== 0) {
        throw new VerbaError(
          `sub-table offset violates 8-byte alignment: buffer offset ${absoluteOffset} unaligned`
        );
      }

      this.locales.push({
        id,
        fallbackIdx,
        messageCount: msgCount,
        indexTableOffset,
        isRTL: isRTLLocale(id),
        indexView: new BigUint64Array(uint8.buffer, absoluteOffset, msgCount * 2),
        plural: uint8.subarray(pluralOffset, pluralOffset + pluralSize),
      });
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
    const view = this.dataView;
    if (varOffset + VARIANT_HEADER_SIZE > data.length) {
      return "";
    }

    const count = view.getUint16(varOffset, true);
    let result = "";
    for (let k = 0; k < count; k++) {
      const pos = varOffset + VARIANT_HEADER_SIZE + k * SEGMENT_SIZE;
      if (pos + SEGMENT_SIZE > data.length) break;
      const off = view.getUint32(pos + 4, true);
      const len = view.getUint32(pos + 8, true);
      if (off + len > data.length) continue;
      const text = this.decodeString(off, len);

      if (data[pos] === SEG_LITERAL) {
        result += text;
      } else if (data[pos] === SEG_VARIABLE) {
        const { value, found } = lookupArg(text, args);
        const paramStr = found ? formatArgValue(value) : `{${text}}`;
        result += isRTL ? BIDI_FSI + paramStr + BIDI_PDI : paramStr;
      }
    }
    return result;
  }

  /**
   * Picks the variant of a jump matrix for the selector argument: an exact
   * integer match first, then the plural category.
   */
  selectVariant(loc: LocaleEntry, base: number, args?: Record<string, unknown> | unknown[]): number | null {
    const data = this.bytes;
    const view = this.dataView;
    if (base + MATRIX_HEADER_SIZE > data.length) return null;
    const exactCount = view.getUint32(base + 32, true);
    if (base + MATRIX_HEADER_SIZE + exactCount * EXACT_ENTRY_SIZE > data.length) return null;

    let category = Category.Other;
    const selOff = view.getUint32(base, true);
    const selLen = view.getUint32(base + 4, true);
    if (selOff + selLen <= data.length) {
      const { value, found } = lookupArg(this.decodeString(selOff, selLen), args);
      const ops = found ? parseOperands(value) : null;
      if (ops) {
        if (!ops.fraction && ops.v === 0) {
          for (let k = 0; k < exactCount; k++) {
            const pos = base + MATRIX_HEADER_SIZE + k * EXACT_ENTRY_SIZE;
            if (view.getBigUint64(pos, true) === ops.i) {
              return view.getUint32(pos + 8, true);
            }
          }
        }
        category = evaluatePlural(loc.plural, ops);
      }
    }
    return view.getUint32(base + 8 + category * 4, true);
  }

  /** Returns a static variant's text: no segments or one literal segment. */
  staticString(varOffset: number): string | null {
    const data = this.bytes;
    const view = this.dataView;
    if (varOffset + VARIANT_HEADER_SIZE > data.length) return null;
    const count = view.getUint16(varOffset, true);
    if (count === 0) return "";
    const pos = varOffset + VARIANT_HEADER_SIZE;
    if (count !== 1 || pos + SEGMENT_SIZE > data.length || data[pos] !== SEG_LITERAL) return null;
    const off = view.getUint32(pos + 4, true);
    const len = view.getUint32(pos + 8, true);
    return off + len <= data.length ? this.decodeString(off, len) : null;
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
        loc.fallbackIdx === NO_FALLBACK ||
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
    return this.staticString(hit.entryOffset);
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
      case EntryType.Static:
        return this.staticString(entryOffset) ?? this.interpolateVariant(entryOffset, args, isRTL);
      case EntryType.Parameterized:
        return this.interpolateVariant(entryOffset, args, isRTL);
      case EntryType.Dynamic: {
        const varOffset = this.selectVariant(loc, entryOffset, args);
        return varOffset === null ? "" : this.interpolateVariant(varOffset, args, isRTL);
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
