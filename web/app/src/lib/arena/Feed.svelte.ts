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

  load(arena: Arena, filter: Filter): void {
    this.filter = filter;
    this.tiles = arena.tiles.filter((game) => game.status !== "aborted");
    this.next = arena.next;
    this.activity = arena.activity;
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
    const i = this.tiles.findIndex((t) => t.id === game.id);
    if (i >= 0) {
      const had = this.tiles[i]!;
      if (had.decision !== game.decision || had.status !== game.status || had.turn !== game.turn) this.tiles = this.tiles.with(i, game);
      // What a name matches only the server knows, and it does not change.
      if (game.status !== "aborted" && (this.filter.q || fits(game, this.filter))) this.leaving.delete(game.id);
      else this.leaving.add(game.id);
    } else if (!fits(game, this.filter)) {
      if (this.waiting.some((w) => w.id === game.id)) this.waiting = this.waiting.filter((w) => w.id !== game.id);
    } else if (!(this.next !== null && game.id < this.tiles[this.tiles.length - 1]!.id)) {
      if (this.waiting.length < MOST) this.waiting = [...this.waiting.filter((w) => w.id !== game.id), game];
      else this.behind = true;
    }
    if (this.calm) this.release();
  };

  sync = (arena: Arena): void => {
    this.activity = arena.activity;
    for (const game of arena.tiles) this.tile(game);
    const oldest = arena.tiles[arena.tiles.length - 1]?.id ?? 0;
    if (arena.next !== null && this.tiles.some((t) => t.status === "live" && t.id < oldest)) void this.refresh();
  };

  counts = (activity: LadderCounts[]): void => { this.activity = activity; };

  /** Shows the newest tables afresh. */
  private async renew(): Promise<void> {
    const at = this.generation;
    const arena = await read(fetch, "/v1/arena", { query: { ...query(this.filter), limit: MOST } }).catch(() => null);
    if (arena && at === this.generation) this.load(arena, this.filter);
  }

  /** Reads the grid again, after a stretch without updates, and brings every table up to date. */
  async refresh(): Promise<void> {
    const at = this.generation;
    const limit = Math.min(MOST, Math.max(30, this.tiles.length));
    const arena = await read(fetch, "/v1/arena", { query: { ...query(this.filter), limit } }).catch(() => null);
    if (!arena || at !== this.generation) return;
    const found = new Set(arena.tiles.map((t) => t.id));
    const oldest = arena.tiles[arena.tiles.length - 1]?.id ?? 0;
    for (const t of this.tiles) if (t.status === "live" && t.id >= oldest && !found.has(t.id)) this.leaving.add(t.id);
    for (const game of arena.tiles) this.tile(game);
  }

  restore(tiles: Game[], next: string | null): void {
    this.tiles = tiles;
    this.next = next;
    void this.refresh();
  }

  release = (): void => {
    if (this.behind || this.tiles.length + this.waiting.length > MOST + 30) return void this.renew();
    if (!this.waiting.length && !this.leaving.size) return;
    const all = new Map<number, Game>();
    for (const game of [...this.tiles, ...this.waiting]) if (!this.leaving.has(game.id)) all.set(game.id, game);
    this.tiles = [...all.values()].sort(byNewest);
    this.waiting = [];
    this.leaving.clear();
  };
}
