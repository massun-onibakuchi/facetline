import { type Catalog, type GameDetail, type GameReports, Problem, type ReplayBundle, read, watchGame } from "@facetline/client";
import { type Query, type Replay, Viewer, type ViewerState, makeReplay } from "@facetline/viewer";

export type Source = "public" | "mine";

/** How long a game that just ended is waited for before its replay is called late. */
const PUBLISH_WAIT = 120_000;

async function file<T>(url: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(url, { signal });
  if (!response.ok) throw new Problem(response.status, "unavailable", response.statusText, null);
  return (await response.json()) as T;
}

function wait(ms: number, signal: AbortSignal): Promise<void> {
  return new Promise((resolve) => {
    const done = (): void => { clearTimeout(timer); signal.removeEventListener("abort", done); resolve(); };
    const timer = setTimeout(done, ms);
    signal.addEventListener("abort", done, { once: true });
  });
}

/** A match page's data in the browser: the viewer's state, the cards, and how it all arrived. */
export class Session {
  state = $state.raw<ViewerState | null>(null);
  catalog = $state.raw<Catalog | null>(null);
  /** What went wrong, if the page cannot be shown whole. */
  failure = $state<"replay" | "catalog" | "late" | "gone" | "private" | null>(null);
  /** The reader's monotonic clock, advancing while a running clock is on the screen. */
  now = $state(0);
  /** The game as the server last described it: with names once it is over. */
  game: GameDetail = $state.raw()!;

  #id: number;
  #source: Source;
  #viewer: Viewer | null = null;
  #stops: (() => void)[] = [];
  #aborter = new AbortController();

  constructor(game: GameDetail, source: Source) {
    this.game = game;
    this.#id = game.id;
    this.#source = source;
  }

  get viewer(): Viewer | null { return this.#viewer; }

  start(query: Query): () => void {
    this.now = performance.now();
    const tick = setInterval(() => { if (this.state?.ticking) this.now = performance.now(); }, 250);
    this.#stops.push(() => clearInterval(tick));
    void this.#run(query);
    return () => this.stop();
  }

  stop(): void {
    this.#aborter.abort();
    this.#viewer?.destroy();
    for (const stop of this.#stops.splice(0)) stop();
  }

  async retry(query: Query): Promise<void> {
    const failed = this.failure;
    if (!failed) return;
    this.failure = null;
    await (failed === "catalog" && this.#viewer ? this.#loadCatalog() : this.#run(query));
  }

  async #run(query: Query): Promise<void> {
    const signal = this.#aborter.signal;
    if (signal.aborted) return;
    void this.#loadCatalog();
    try {
      const game = this.#source === "mine" && !this.game.published && this.game.status !== "aborted"
        ? await this.#waitPractice(signal) : this.game;
      if (!game || signal.aborted) return;
      this.game = game;
      if (game.status === "aborted") { this.failure = "gone"; return; }
      if (game.status === "live") { this.#watch(game, query); return; }

      if (!game.published && !this.#viewer) {
        const viewer = new Viewer({ game });
        this.#publish(viewer);
        void read(fetch, "/v1/games/{game_id}/snapshot", { params: { game_id: this.#id }, signal })
          .then((s) => { if (!signal.aborted) viewer.watcher.snapshot(s); }, () => {});
      }
      const detail = game.published ? game : await this.#waitPublic(signal);
      if (detail && !signal.aborted) await this.#open(detail, query);
    } catch (problem) {
      if (!signal.aborted) this.failure = problem instanceof Problem && problem.status === 401 ? "private" : "replay";
    }
  }

  #publish(viewer: Viewer): void {
    this.#viewer = viewer;
    this.state = viewer.state;
    viewer.subscribe(() => { this.state = viewer.state; });
  }

  /** A live game: its stream, and the hand-over to the replay when it ends. */
  #watch(game: GameDetail, query: Query): void {
    const viewer = new Viewer({ game });
    this.#publish(viewer);
    this.#stops.push(watchGame(game.id, {
      ...viewer.watcher,
      finish: (done) => {
        this.game = done;
        viewer.watcher.finish(done);
        void this.#run(query);
      },
    }));
  }

  async #waitPublic(signal: AbortSignal): Promise<GameDetail | null> {
    const until = performance.now() + PUBLISH_WAIT;
    while (!signal.aborted) {
      if (performance.now() >= until) { this.failure = "late"; return null; }
      await wait(2_000, signal);
      if (signal.aborted) break;
      let detail: GameDetail;
      try { detail = await read(fetch, "/v1/games/{game_id}", { params: { game_id: this.#id }, signal }); } catch { continue; }
      if (signal.aborted) break;
      this.game = detail;
      this.#viewer?.update(detail);
      if (detail.published) return detail;
    }
    return null;
  }

  /** A practice game is not streamed: ask again after each completed read until its files exist. */
  async #waitPractice(signal: AbortSignal): Promise<GameDetail | null> {
    while (!signal.aborted) {
      await wait(3_000, signal);
      if (signal.aborted) break;
      try {
        const detail = await read(fetch, "/v1/me/games/{game_id}", { params: { game_id: this.#id }, signal });
        if (detail.status !== "live" && (detail.status !== "finished" || detail.published)) return detail;
      } catch { /* the next read tries again */ }
    }
    return null;
  }

  async #fetchReplay(detail: GameDetail): Promise<Replay> {
    const signal = this.#aborter.signal;
    const files = detail.files;
    if (!files.replay) throw new Problem(404, "not_found", "no replay", null);
    const [bundle, reports] = await Promise.all([
      file<ReplayBundle>(files.replay, signal),
      files.reports ? file<GameReports>(files.reports, signal).catch((e) => { if (e instanceof Problem && e.status === 404) return null; throw e; }) : null,
    ]);
    return makeReplay(bundle, reports);
  }

  /** Keep the live cursor on adoption unless the reader came for a specific replay position. */
  async #open(detail: GameDetail, query: Query): Promise<void> {
    const replay = await this.#fetchReplay(detail);
    if (this.#aborter.signal.aborted) return;
    const viewer = this.#viewer;
    if (viewer) viewer.adopt(replay, query);
    else this.#publish(new Viewer({ game: detail, replay, query }));
  }

  /** The cards of the game's ruleset, which never change. */
  async #loadCatalog(): Promise<void> {
    const signal = this.#aborter.signal;
    if (this.catalog) return;
    try {
      const catalog = await file<Catalog>(this.game.ruleset.catalog.url, signal);
      if (!signal.aborted) this.catalog = catalog;
    } catch {
      if (!signal.aborted) this.failure ??= "catalog";
    }
  }
}
