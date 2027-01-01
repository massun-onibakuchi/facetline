import { type Arena, type Game, type Link, type LadderCounts, read } from "@facetline/client";
import { type Filter, fits, query } from "./filter.ts";

const byNewest = (a: Game, b: Game): number => b.id - a.id;

/** How many tables a page that stays open keeps. Beyond, it reads the newest ones again and lets go of the rest. */
const MOST = 100;

/**
 * The tables of the grid and what is news to them. A change to a table that is on the grid is shown at
 * once and in place. A table that joins, or leaves, waits while the reader is looking at the grid,
 * so that nothing moves under their eyes or their pointer, and comes in when they are not.
 */
export class Feed {
  filter: Filter = { chosen: "all", status: "all", seats: null, q: "" };
  tiles = $state.raw<Game[]>([]);
  next = $state<string | null>(null);
  activity = $state.raw<LadderCounts[]>([]);
  link = $state<Link | null>(null);
  /** Tables that have not joined yet. */
  waiting = $state.raw<Game[]>([]);
  /** Whether the reader leaves the grid alone: at the top of the page, with no focus or pointer in it. */
  calm = true;
  private leaving = new Set<number>();
  /** There is more news than is worth keeping. */
  private behind = false;
  /** Counts the grids shown, so that an answer for an earlier one is dropped. */
  generation = 0;
  #read: { renew: boolean; controller: AbortController } | null = null;

  load(arena: Arena, filter: Filter): void {
    this.filter = filter;
    this.activity = arena.activity;
    this.#setGrid(arena.tiles.filter((game) => game.status !== "aborted"), arena.next);
  }

  #setGrid(tiles: Game[], next: string | null): void {
    this.#read?.controller.abort();
    this.#read = null;
    this.tiles = tiles;
    this.next = next;
    this.waiting = [];
    this.leaving.clear();
    this.behind = false;
    this.generation++;
  }

  /** The tables a page further on has, to follow the last one. Answers whether the grid is still the one asked about. */
  append(arena: Arena, generation: number): boolean {
    if (generation !== this.generation) return false;
    const have = new Set(this.tiles.map((game) => game.id));
    this.tiles = [...this.tiles, ...arena.tiles.filter((game) => game.status !== "aborted" && !have.has(game.id))];
    this.next = arena.next;
    return true;
  }

  tile = (game: Game): void => {
    this.#observe(game, false);
    if (this.calm) this.release();
  };

  #observe(game: Game, filtered: boolean): void {
    const i = this.tiles.findIndex((t) => t.id === game.id);
    const j = i < 0 ? this.waiting.findIndex((t) => t.id === game.id) : -1;
    const had = i >= 0 ? this.tiles[i] : this.waiting[j];
    if (had && game.status === "live" && (had.status !== "live" || game.decision < had.decision || game.turn < had.turn)) return;
    // Only a filtered HTTP reply can establish a name match for a new table.
    const belongs = game.status !== "aborted" && (filtered || (this.filter.q ? had !== undefined : fits(game, this.filter)));
    if (i >= 0) {
      const before = this.tiles[i]!;
      if (before.decision !== game.decision || before.status !== game.status || before.turn !== game.turn
        || (game.status === "live" && before.players.some((p, seat) => p.prestige !== game.players[seat]?.prestige
          || p.eliminated !== game.players[seat]?.eliminated))) this.tiles = this.tiles.with(i, game);
      if (belongs) this.leaving.delete(game.id);
      else this.leaving.add(game.id);
    } else if (!belongs) {
      if (j >= 0) this.waiting = this.waiting.toSpliced(j, 1);
    } else if (j >= 0) {
      this.waiting = this.waiting.with(j, game);
    } else {
      const oldest = this.tiles.at(-1);
      if (this.next !== null && oldest && game.id < oldest.id) return;
      if (this.waiting.length < MOST) this.waiting = [...this.waiting, game];
      else this.behind = true;
    }
  }

  sync = (arena: Arena): void => {
    this.activity = arena.activity;
    for (const game of arena.tiles) this.#observe(game, false);
    if (this.calm) this.release();
    const oldest = arena.tiles[arena.tiles.length - 1]?.id ?? 0;
    if (arena.next !== null && this.tiles.some((t) => t.status === "live" && t.id < oldest)) void this.refresh();
  };

  counts = (activity: LadderCounts[]): void => { this.activity = activity; };

  /** Reads the grid again, after a stretch without updates, and brings every table up to date. */
  refresh(): Promise<void> { return this.#fetchGrid(false); }

  async #fetchGrid(renew: boolean): Promise<void> {
    if (this.#read && (!renew || this.#read.renew)) return;
    this.#read?.controller.abort();
    const controller = new AbortController();
    const attempt = this.#read = { renew, controller };
    const baseline = this.tiles;
    const limit = renew ? MOST : Math.min(MOST, Math.max(30, baseline.length));
    const arena = await read(fetch, "/v1/arena", { query: { ...query(this.filter), limit }, signal: controller.signal }).catch(() => null);
    if (attempt !== this.#read) return;
    this.#read = null;
    if (!arena) return;
    if (renew) { this.load(arena, this.filter); return; }
    const found = new Set(arena.tiles.map((t) => t.id));
    const oldest = arena.next === null ? 0 : (arena.tiles.at(-1)?.id ?? 0);
    for (const game of this.tiles) {
      if (game.status === "live" && game.id >= oldest && !found.has(game.id) && (baseline === this.tiles || baseline.includes(game))) this.leaving.add(game.id);
    }
    for (const game of arena.tiles) this.#observe(game, true);
    if (this.calm) this.release();
  }

  restore(tiles: Game[], next: string | null): void {
    this.#setGrid(tiles, next);
    void this.refresh();
  }

  release = (): void => {
    if (this.behind || this.tiles.length + this.waiting.length > MOST + 30) return void this.#fetchGrid(true);
    if (!this.waiting.length && !this.leaving.size) return;
    const all = new Map<number, Game>();
    for (const game of [...this.tiles, ...this.waiting]) if (!this.leaving.has(game.id)) all.set(game.id, game);
    this.tiles = [...all.values()].sort(byNewest);
    this.waiting = [];
    this.leaving.clear();
  };
}
