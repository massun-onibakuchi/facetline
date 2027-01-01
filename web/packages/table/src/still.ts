import type { Catalog } from "@facetline/client";
import { createArt } from "./art/shop.ts";
import { DomBoard } from "./dom/board.ts";
import { readPalette } from "./palette.ts";
import { Scope } from "./scope.ts";
import type { Locale, TableView } from "./types.ts";

/** Draws one position into `host` as ordinary elements, for a page that shows a game without its table. Returns how to remove it. */
export function drawStill(host: HTMLElement, catalog: Catalog, locale: Locale, view: TableView): () => void {
  const scope = new Scope(), palette = readPalette(host), art = createArt(catalog, palette);
  scope.defer(() => art.destroy());
  const board = new DomBoard(host, catalog, art, palette, locale, scope, { activate() {}, focus() {} });
  board.setVisual(true);
  board.update(view);
  art.start();
  return () => scope.dispose();
}
