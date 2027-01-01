import type { Clocks, Game, GameDetail, GameWatcher, Link, LiveSnapshot, PublicPosition, Step } from "@facetline/client";
import { type Anchor, anchor, remaining } from "./clock.ts";
import { type Focus, type Perspective, type Query, cursorOf, queryOf } from "./query.ts";
import type { Hidden, Replay } from "./replay.ts";
import { type Row, group, rowOf } from "./rows.ts";

/** The reader's clock and timers; tests bring their own. */
export interface Env {
  /** Monotonic milliseconds. */
  now(): number;
  /** Milliseconds since 1970. */
  wall(): number;
  after(ms: number, run: () => void): () => void;
}

export const browserEnv: Env = {
  now: () => performance.now(),
  wall: () => Date.now(),
  after: (ms, run) => { const timer = setTimeout(run, ms); return () => clearTimeout(timer); },
};

/** Milliseconds between steps of a replay at speed 1: a move on the table takes a second, and the eye needs a moment after it. */
export const PACE = 1400;
export const SPEEDS = [0.5, 1, 2, 4, 8] as const;

/** How the table is to arrive at the position: moving from the one before it by this step, or at once. A new id is a new instruction. */
export interface Arrival { id: number; how: "show" | "play"; step?: Step }

export interface ViewerState {
  /** live: a game being played. ended: it just ended and its replay is not published yet. replay: a finished game. */
  mode: "live" | "ended" | "replay";
  link: Link;
  game: Game | GameDetail;
  seats: number;
  /** The record is published, so a replay can be opened. */
  published: boolean;
  /** Steps before the shown position: the cursor everything else follows. */
  at: number;
  /** The earliest and the latest position that can be shown. */
  first: number;
  last: number;
  /** The newest position is shown and stays shown as steps arrive. */
  following: boolean;
  playing: boolean;
  speed: number;
  view: Perspective;
  focus: Focus | null;
  /** Null until the first position of a live game arrives. */
  position: PublicPosition | null;
  /** The step that led to the position, if it is known. */
  previous: Step | null;
  /** The row of the step taken next from the shown position: the action the position is shown for. */
  marked: Row | null;
  rows: readonly Row[];
  hidden: Hidden[];
  arrival: Arrival;
  /** Where the chart's cursor stands. */
  x: number;
  anchor: Anchor | null;
  /** The running clock counts down on the reader's screen. */
  ticking: boolean;
  replay: Replay | null;
}

export interface ViewerOptions {
  game: Game | GameDetail;
  replay?: Replay;
  query?: Query;
  env?: Env;
}

interface Frame { position: PublicPosition; step?: Step }

/** The state of a match page. Live or replay, every part of the page reads one cursor. */
export class Viewer {
  readonly env: Env;
  readonly watcher: GameWatcher;
  /** Set by whoever draws the table: while it returns a promise, playback waits for it before the next step. */
  settle: (() => Promise<void> | null) | null = null;
  #listeners = new Set<() => void>();
  #game: Game | GameDetail;
  #mode: ViewerState["mode"];
  #link: Link = "live";
  #replay: Replay | null = null;
  #frames = new Map<number, Frame>();
  #known: number[] = [];
  #rows: Row[] = [];
  #at = 0;
  #following = true;
  #playing = false;
  #speed = 1;
  #view: Perspective = "public";
  #focus: Focus | null = null;
  #arrival: Arrival = { id: 0, how: "show" };
  #anchor: Anchor | null = null;
  #stop: (() => void) | null = null;
  #state!: ViewerState;

  constructor({ game, replay, query, env = browserEnv }: ViewerOptions) {
    this.env = env;
    this.#game = game;
    this.#mode = "live";
    this.watcher = {
      snapshot: (s) => this.#snapshot(s), step: (s) => this.#step(s), clocks: (c) => this.#clocks(c),
      finish: (g) => this.#finish(g), link: (l) => { this.#link = l; this.#publish(); },
    };
    if (replay) this.#open(replay, query);
    else if (game.status !== "live") this.#mode = "ended";
    this.#publish();
  }

  get state(): ViewerState { return this.#state; }

  subscribe(listener: () => void): () => void {
    this.#listeners.add(listener);
    return () => this.#listeners.delete(listener);
  }

  /** The replay of the game that was live: the cursor stays where it is, or at the end for a reader who followed. */
  adopt(replay: Replay): void {
    const keep = this.#following ? replay.length : Math.min(this.#at, replay.length);
    this.#open(replay);
    this.#at = keep;
    this.#following = false;
    this.#arrive("show");
    this.#publish();
  }

  /** Replaces the game's details; a live game's become those with names when it finishes. */
  update(game: Game | GameDetail): void { this.#game = game; this.#publish(); }

  seek(at: number): void {
    this.#pause();
    this.#go(this.#nearest(at), "show");
  }

  /** One step forward or back, for a reader who asked for it: forward moves the pieces. */
  step(delta: 1 | -1): void {
    this.#pause();
    const to = delta > 0 ? this.#known.find((rev) => rev > this.#at) : this.#known.findLast((rev) => rev < this.#at);
    if (to === undefined) return;
    this.#go(to, delta > 0 && to === this.#at + 1 && this.#stepOf(to) ? "play" : "show");
  }

  first(): void { this.seek(this.#known[0] ?? 0); }
  last(): void { this.seek(this.#known.at(-1) ?? 0); }

  play(): void {
    if (this.#mode !== "replay" || this.#playing) return;
    const last = this.#known.at(-1) ?? 0;
    if (this.#at >= last) this.#go(0, "show");
    this.#playing = true;
    this.#tick();
    this.#publish();
  }

  pause(): void { if (this.#playing) { this.#pause(); this.#publish(); } }
  toggle(): void { if (this.#playing) this.pause(); else this.play(); }

  setSpeed(speed: number): void {
    this.#speed = speed;
    if (this.#playing) this.#tick();
    this.#publish();
  }

  /** The view of a seat or of everything is for finished games only. */
  setView(view: Perspective): void {
    if (this.#mode === "live" || (typeof view === "number" && view >= this.#seats())) view = "public";
    this.#view = view;
    this.#publish();
  }

  setFocus(focus: Focus | null): void {
    this.#focus = this.#valid(focus);
    this.#publish();
  }

  /** Follows a query: a link, or the back button. */
  apply(query: Query): void {
    this.setView(query.view);
    this.setFocus(query.focus);
    if (this.#mode === "replay") this.seek(cursorOf(this.#rows, query));
  }

  /** The query that brings a reader back to this position and view. */
  query(): string { return this.#mode === "replay" ? queryOf(this.#rows, this.#at, this.#view, this.#focus) : ""; }

  destroy(): void { this.#stop?.(); this.#listeners.clear(); }

  #seats(): number { return this.#replay?.seats ?? this.#game.seats; }

  /** In a game of two, one bot's forecasts of both seats are the same line twice, so that focus is for larger games. */
  #valid(focus: Focus | null): Focus | null {
    const seats = this.#seats();
    return focus && focus.seat < seats && (focus.on === "target" || seats > 2) ? focus : null;
  }

  #open(replay: Replay, query?: Query): void {
    this.#mode = "replay";
    this.#replay = replay;
    this.#frames.clear();
    this.#rows = [...replay.rows];
    this.#known = Array.from({ length: replay.length + 1 }, (_, i) => i);
    this.#at = 0;
    this.#following = false;
    this.#anchor = null;
    if (query) {
      this.#view = typeof query.view === "number" && query.view >= replay.seats ? "public" : query.view;
      this.#focus = this.#valid(query.focus);
      this.#at = cursorOf(this.#rows, query);
    }
  }

  #positionOf(at: number): PublicPosition | null { return this.#replay ? this.#replay.position(at) : (this.#frames.get(at)?.position ?? null); }
  #stepOf(rev: number): Step | undefined { return this.#replay ? this.#replay.step(rev - 1) : this.#frames.get(rev)?.step; }

  #nearest(at: number): number {
    if (!this.#known.length) return this.#at;
    let best = this.#known[0]!;
    for (const rev of this.#known) if (Math.abs(rev - at) <= Math.abs(best - at)) best = rev;
    return best;
  }

  #arrive(how: Arrival["how"], step?: Step): void { this.#arrival = step ? { id: this.#arrival.id + 1, how, step } : { id: this.#arrival.id + 1, how }; }

  #go(at: number, how: Arrival["how"]): void {
    if (at === this.#at && this.#positionOf(at)) { this.#publish(); return; }
    this.#at = at;
    this.#following = this.#mode !== "replay" && at === this.#known.at(-1);
    this.#arrive(how, how === "play" ? this.#stepOf(at) : undefined);
    this.#publish();
  }

  #pause(): void { this.#playing = false; this.#stop?.(); this.#stop = null; }

  #tick(): void {
    this.#stop?.();
    let current = true;
    const cancel = this.env.after(PACE / this.#speed, () => {
      const advance = (): void => {
        if (!current) return;
        const last = this.#known.at(-1) ?? 0;
        this.#at = Math.min(this.#at + 1, last);
        this.#arrive("play", this.#stepOf(this.#at));
        if (this.#at >= last) this.#pause(); else this.#tick();
        this.#publish();
      };
      const busy = this.settle?.();
      if (busy) void busy.then(advance); else advance();
    });
    this.#stop = () => { current = false; cancel(); };
  }

  #remember(rev: number, frame: Frame): void {
    this.#frames.set(rev, frame);
    if (!this.#known.includes(rev)) this.#known = [...this.#known, rev].sort((a, b) => a - b);
    this.#anchor = anchor(frame.position.clocks, this.env.now(), this.env.wall());
  }

  #snapshot(s: LiveSnapshot): void {
    if (this.#mode === "replay") return;
    const newest = this.#known.at(-1) ?? -1;
    if (s.rev < newest) return;
    this.#game = s.game;
    this.#rows = group(s.history);
    if (s.rev === newest) { this.#clocks(s.clocks); return; }
    this.#remember(s.rev, { position: s });
    if (this.#following) { this.#at = s.rev; this.#arrive("show"); }
    this.#publish();
  }

  #step(step: Step): void {
    if (this.#mode === "replay" || step.rev <= (this.#known.at(-1) ?? -1)) return;
    const gap = step.rev !== (this.#known.at(-1) ?? -2) + 1;
    this.#remember(step.rev, { position: step, step });
    this.#rows = [...this.#rows, rowOf(step)];
    if (this.#following) { this.#at = step.rev; this.#arrive(gap ? "show" : "play", gap ? undefined : step); }
    this.#publish();
  }

  #clocks(clocks: Clocks): void {
    const newest = this.#known.at(-1);
    const frame = newest === undefined ? undefined : this.#frames.get(newest);
    if (!frame) return;
    frame.position = { ...frame.position, clocks };
    this.#anchor = anchor(clocks, this.env.now(), this.env.wall());
    this.#publish();
  }

  #finish(game: GameDetail): void {
    if (this.#mode === "replay") return;
    this.#game = game;
    this.#mode = "ended";
    this.#pause();
    this.#publish();
  }

  #publish(): void {
    const position = this.#positionOf(this.#at);
    const newest = this.#at === (this.#known.at(-1) ?? -1);
    const replay = this.#replay;
    const live = this.#mode !== "replay";
    this.#state = {
      mode: this.#mode, link: this.#link, game: this.#game, seats: this.#seats(),
      published: replay !== null || ("published" in this.#game && this.#game.published),
      at: this.#at, first: this.#known[0] ?? 0, last: this.#known.at(-1) ?? 0,
      following: live && this.#following, playing: this.#playing, speed: this.#speed, view: this.#view, focus: this.#focus,
      position, previous: (this.#at > 0 ? this.#stepOf(this.#at) : undefined) ?? null,
      marked: this.#rows[this.#at] ?? null, rows: this.#rows,
      hidden: replay ? replay.hidden(this.#at, this.#view) : [],
      arrival: this.#arrival, x: replay ? replay.x(this.#at) : this.#at,
      anchor: position ? (live && newest && this.#anchor ? this.#anchor : anchor(position.clocks, this.env.now(), this.env.wall())) : null,
      ticking: this.#mode === "live" && newest, replay,
    };
    for (const listener of [...this.#listeners]) listener();
  }
}

/** The bank of a seat on the reader's screen now. */
export const bankOf = (state: ViewerState, seat: number, now: number): number => (state.anchor ? remaining(state.anchor, seat, now, state.ticking) : 0);
