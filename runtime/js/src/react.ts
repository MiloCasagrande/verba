// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import React, { createContext, useContext, useMemo } from "react";
import type { Catalog, VerbaRuntime } from "./index.js";

export interface VerbaContextValue {
  catalog?: Catalog | null;
  runtime?: VerbaRuntime | null;
  locale?: string;
  t: (
    id: string,
    args?: Record<string, unknown> | unknown[],
    options?: { context?: string; locale?: string; fallback?: string }
  ) => string;
}

export const VerbaContext = createContext<VerbaContextValue | null>(null);

export interface VerbaProviderProps {
  catalog?: Catalog | null;
  runtime?: VerbaRuntime | null;
  locale?: string;
  children: React.ReactNode;
}

/**
 * Provides Verba catalog and translation context to React component trees.
 */
export function VerbaProvider({
  catalog,
  runtime,
  locale,
  children,
}: VerbaProviderProps): React.JSX.Element {
  const value = useMemo<VerbaContextValue>(() => {
    const t = (
      id: string,
      args?: Record<string, unknown> | unknown[],
      options?: { context?: string; locale?: string; fallback?: string }
    ): string => {
      if (runtime) {
        return runtime.t(id, args, options);
      }
      if (catalog) {
        return catalog.t(id, args, options);
      }
      return options?.fallback ?? id;
    };

    const activeLocale =
      locale ?? runtime?.getLocale() ?? catalog?.locales[0]?.id;

    return { catalog, runtime, locale: activeLocale, t };
  }, [catalog, runtime, locale]);

  return React.createElement(VerbaContext.Provider, { value }, children);
}

/**
 * Hook to access the Verba translation function and active catalog.
 */
export function useVerba(): VerbaContextValue {
  const ctx = useContext(VerbaContext);
  if (!ctx) {
    return {
      t: (id, _args, options) => options?.fallback ?? id,
    };
  }
  return ctx;
}

export interface TProps {
  id: string;
  context?: string;
  fallback?: string;
  locale?: string;
  [key: string]: unknown;
}

/**
 * Declarative component for inline message translation.
 * Usable from both pure JavaScript (JSX) and TypeScript (TSX).
 */
export function T({
  id,
  context,
  fallback,
  locale,
  ...args
}: TProps): React.JSX.Element {
  const { t } = useVerba();
  const text = t(id, args, { context, fallback, locale });
  return React.createElement(React.Fragment, null, text);
}
