import type { Catalog } from "@facetline/client";
import type { Art, Surface } from "../art/shop.ts";
import { svgPath } from "../gems.ts";
import { changesOf } from "../changes.ts";
import { type Palette, readableOn } from "../palette.ts";
import type { Scope } from "../scope.ts";
import type { Target } from "../target.ts";
import { cardLabel, nobleLabel, words } from "../text.ts";
import type { Locale, TableView } from "../types.ts";
import { CSS } from "./style.ts";

interface DomHooks {
  activate(t: Target, el: HTMLElement): void;
  focus(t: Target | null): void;
}

const el = <K extends keyof HTMLElementTagNameMap>(tag: K, cls = "", parent?: Element): HTMLElementTagNameMap[K] => {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  parent?.append(e);
  return e;
};

/**
 * The board as ordinary elements: the description for assistive technology at all times, and the visible board when
 * WebGL is missing or lost. The same elements serve both; only their styling differs.
 */
export class DomBoard {
  readonly root: HTMLElement;
  private board: HTMLElement;
  private summary: HTMLElement;
  private table: HTMLElement;
  private nobles: HTMLElement;
  private market: HTMLElement[] = [];
  private decks: HTMLElement[] = [];
  private stacks: HTMLElement[] = [];
  private players: HTMLElement;
  private seats = 0;
  private view: TableView | null = null;
  private visual = false;
  private locale: Locale;
  private catalog: Catalog;
  private art: Art;
  private palette: Palette;
  private hooks: DomHooks;
  private drawn = new Map<HTMLCanvasElement, { surface: Surface; version: number }>();

  constructor(host: HTMLElement, catalog: Catalog, art: Art, p: Palette, locale: Locale, scope: Scope, hooks: DomHooks) {
    this.catalog = catalog; this.art = art; this.palette = p; this.locale = locale; this.hooks = hooks;
    this.root = el("div", "fl-root");
    const style = el("style", "", this.root); style.textContent = CSS;
    this.board = el("div", "fl-board", this.root);
    this.board.setAttribute("role", "group");
    this.summary = el("p", "fl-summary", this.board);
    this.summary.setAttribute("aria-live", "polite");
    this.table = el("div", "fl-table", this.board);
    this.nobles = el("ul", "fl-nobles", this.table);
    const mk = el("ul", "fl-market", this.table);
    for (let s = 0; s < 12; s++) { const li = el("li", "", mk); li.style.gridRow = String(3 - Math.floor(s / 4)); li.style.gridColumn = String((s % 4) + 1); this.market.push(li); }
    const dk = el("ul", "fl-decks", this.table);
    for (let t = 0; t < 3; t++) { const li = el("li", "", dk); li.style.gridRow = String(3 - t); this.decks.push(li); }
    const bk = el("ul", "fl-bank", this.table);
    for (let c = 0; c < 6; c++) this.stacks.push(el("li", "fl-stack", bk));
    this.players = el("ul", "fl-players", this.board);
    host.append(this.root);
    scope.defer(() => this.root.remove());
    scope.defer(art.watch((s) => this.repaint(s)));
    scope.on(this.board, "focusin", (e: FocusEvent) => this.hooks.focus(this.targetOf(e.target)));
    scope.on(this.board, "focusout", () => this.hooks.focus(null));
    scope.on(this.board, "click", (e: MouseEvent) => {
      const b = (e.target as Element).closest("button");
      const t = b && this.targetOf(b);
      if (b && t) this.hooks.activate(t, b);
    });
  }

  /** Whether the board is what the viewer sees. */
  setVisual(on: boolean): void {
    this.visual = on;
    if (on) this.board.setAttribute("data-visual", ""); else this.board.removeAttribute("data-visual");
    if (on) for (const [c, d] of this.drawn) this.paint(c, d.surface, true);
  }

  setLocale(l: Locale): void { this.locale = l; if (this.view) this.update(this.view); }

  private targetOf(node: EventTarget | null): Target | null {
    const b = (node as Element | null)?.closest?.("[data-kind]") as HTMLElement | null;
    if (!b) return null;
    const d = b.dataset, kind = d.kind;
    if (kind === "card") return { kind, slot: +d.slot!, id: +d.id! };
    if (kind === "noble") return { kind, index: +d.index!, id: +d.id! };
    return kind === "stack" ? { kind, color: +d.color! } : null;
  }

  private paint(c: HTMLCanvasElement, s: Surface, force = false): void {
    const rec = this.drawn.get(c);
    if (!this.visual || (!force && rec && rec.version === s.version)) return;
    c.getContext("2d")!.drawImage(s.canvas, 0, 0, c.width, c.height);
    this.drawn.set(c, { surface: s, version: s.version });
  }

  private repaint(s: Surface): void {
    for (const [c, d] of this.drawn) if (d.surface === s) this.paint(c, s);
  }

  private tile(parent: HTMLElement, s: Surface, w: number, h: number, cls = ""): HTMLElement {
    const t = el("span", `fl-tile ${cls}`, parent), c = el("canvas", "", t);
    c.width = w; c.height = h; c.setAttribute("aria-hidden", "true");
    this.drawn.set(c, { surface: s, version: -1 });
    this.paint(c, s, true);
    return t;
  }

  private rebuildPlayers(n: number): void {
    this.players.replaceChildren();
    for (let i = 0; i < n; i++) el("li", "", this.players);
    this.seats = n;
  }

  update(view: TableView): void {
    this.view = view;
    const o = view.observation, w = words(this.locale), changed = changesOf(view.lastStep);
    this.board.setAttribute("aria-label", w.board);
    this.summary.textContent = w.summary(o);
    if (this.seats !== o.players.length) this.rebuildPlayers(o.players.length);
    // Elements that stay keep their identity, so keyboard focus survives a live update.
    this.market.forEach((li, s) => {
      const id = o.market[s]!, label = `${w.tier(Math.floor(s / 4) + 1)}, ${w.slot((s % 4) + 1)}`;
      li.classList.toggle("fl-changed", changed.slots.includes(s));
      let b = li.firstElementChild as HTMLElement | null;
      if (id === null) {
        if (b?.tagName !== "SPAN") { li.replaceChildren(); b = el("span", "fl-tile fl-empty", li); b.setAttribute("role", "img"); }
        b.setAttribute("aria-label", `${label}: ${w.empty}`);
        return;
      }
      if (b?.dataset.id !== String(id)) {
        li.replaceChildren(); b = el("button", "", li);
        Object.assign(b.dataset, { kind: "card", slot: s, id });
        this.tile(b, this.art.card(id), 176, 126);
      }
      b.setAttribute("aria-label", `${label}. ${cardLabel(this.locale, this.catalog.cards[id]!)}`);
    });
    this.decks.forEach((li, t) => {
      const n = o.decks[t]!;
      let tile = li.firstElementChild as HTMLElement | null;
      if (!tile) { tile = this.tile(li, this.art.back(t + 1), 176, 126); tile.setAttribute("role", "img"); el("span", "fl-count", tile); }
      tile.classList.toggle("fl-empty", !n);
      tile.setAttribute("aria-label", w.deck(t + 1, n));
      tile.querySelector(".fl-count")!.textContent = n ? String(n) : "";
    });
    const have = new Map([...this.nobles.children].map((li) => [(li as HTMLElement).dataset.id, li as HTMLElement]));
    o.nobles.forEach((id, index) => {
      let li = have.get(String(id));
      have.delete(String(id));
      if (!li) {
        li = el("li", "fl-noble"); li.dataset.id = String(id);
        const b = el("button", "", li);
        Object.assign(b.dataset, { kind: "noble", id });
        this.tile(b, this.art.noble(id), 128, 128);
      }
      const b = li.firstElementChild as HTMLElement;
      b.dataset.index = String(index);
      b.setAttribute("aria-label", nobleLabel(this.locale, this.catalog.nobles[id]!));
      if (this.nobles.children[index] !== li) this.nobles.insertBefore(li, this.nobles.children[index] ?? null);
    });
    for (const li of have.values()) li.remove();
    this.stacks.forEach((li, c) => {
      li.classList.toggle("fl-changed", changed.colors.includes(c));
      let b = li.firstElementChild as HTMLElement | null;
      if (!b) {
        b = el("button", "", li);
        Object.assign(b.dataset, { kind: "stack", color: c });
        const coin = el("span", "fl-coin", b);
        coin.style.background = this.palette.gem[c]!;
        coin.innerHTML = `<svg viewBox="0 0 24 24" aria-hidden="true"><path d="${svgPath(c)}" fill="${this.palette.ivory}" stroke="${this.palette.ink}" stroke-width="1.6" stroke-linejoin="round"/></svg><b></b>`;
        coin.querySelector("b")!.style.color = readableOn(this.palette.gem[c]!, this.palette);
      }
      b.setAttribute("aria-label", w.stack(`${w.gem[c]} (${w.cut[c]})`, o.bank[c]!));
      b.querySelector("b")!.textContent = String(o.bank[c]);
    });
    this.players.querySelectorAll("li").forEach((li, i) => { li.textContent = w.seat(i, o.players[i]!, o.to_move === i); });
    for (const c of this.drawn.keys()) if (!c.isConnected) this.drawn.delete(c);
  }

  /** The element standing for `t`, for its rectangle when the DOM board is what is visible. */
  elementOf(t: Target): HTMLElement | null {
    const sel = t.kind === "card" ? `[data-kind=card][data-slot="${t.slot}"]` : t.kind === "noble" ? `[data-kind=noble][data-index="${t.index}"]` : `[data-kind=stack][data-color="${t.color}"]`;
    return this.board.querySelector(sel);
  }
}
