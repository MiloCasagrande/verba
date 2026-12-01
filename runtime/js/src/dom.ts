// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import type { Catalog, VerbaRuntime } from "./index.js";

let defaultCatalog: Catalog | VerbaRuntime | null = null;

/**
 * Sets the default global catalog for DOM custom elements.
 */
export function setDefaultCatalog(cat: Catalog | VerbaRuntime | null): void {
  defaultCatalog = cat;
}

/**
 * Custom Element `<verba-text>` for zero-framework HTML localization.
 *
 * Usage:
 *   <verba-text id="items_count" context="cart" count="5"></verba-text>
 */
export class VerbaTextElement extends (typeof HTMLElement !== "undefined"
  ? HTMLElement
  : (class {} as unknown as typeof HTMLElement)) {
  static get observedAttributes(): string[] {
    return ["id", "context", "fallback", "count", "name", "locale"];
  }

  connectedCallback(): void {
    this.update();
  }

  attributeChangedCallback(): void {
    this.update();
  }

  update(): void {
    const id = this.getAttribute("id");
    if (!id) return;

    const context = this.getAttribute("context") ?? undefined;
    const fallback = this.getAttribute("fallback") ?? undefined;
    const locale = this.getAttribute("locale") ?? undefined;

    const args: Record<string, string> = {};
    for (let i = 0; i < this.attributes.length; i++) {
      const attr = this.attributes[i];
      if (
        attr.name !== "id" &&
        attr.name !== "context" &&
        attr.name !== "fallback" &&
        attr.name !== "locale"
      ) {
        args[attr.name] = attr.value;
      }
    }

    if (defaultCatalog) {
      this.textContent = defaultCatalog.t(id, args, {
        context,
        fallback,
        locale,
      });
    } else {
      this.textContent = fallback ?? id;
    }
  }
}

/**
 * Registers the `<verba-text>` custom element in customElements registry.
 */
export function registerVerbaElement(
  tagName: string = "verba-text",
  catalog?: Catalog | VerbaRuntime
): void {
  if (catalog) {
    setDefaultCatalog(catalog);
  }
  if (
    typeof customElements !== "undefined" &&
    !customElements.get(tagName)
  ) {
    customElements.define(tagName, VerbaTextElement);
  }
}
