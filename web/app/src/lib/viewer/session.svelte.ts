import { type Catalog, type GameDetail, Problem, type ReplayBundle, type GameReports, read, watchGame } from "@facetline/client";
import { type Query, Viewer, type ViewerState, makeReplay } from "@facetline/viewer";

export type Source = "public" | "mine";

/** How long a game that just ended is waited for before its replay is called late. */
const PUBLISH_WAIT = 120_000;

async function file<T>(url: string, signal: AbortSignal): Promise<T> {
  const response = await fetch(url, { signal });
  if (!response.ok) throw new Problem(response.status, "unavailable", response.statusText, null);
  return (await response.json()) as T;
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
  #ladders: ReturnType<typeof read<"/v1/ladders">> | null = null;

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
    this.#ladders = read(fetch, "/v1/ladders");
    this.#ladders.catch(() => {});
    void this.#run(query);
    return () => this.stop();
  }

  stop(): void {
    this.#aborter.abort();
    this.#viewer?.destroy();
    for (const stop of this.#stops.splice(0)) stop();
  }

  async retry(query: Query): Promise<void> {
    this.failure = null;
    await this.#run(query);
  }

  async #run(query: Query): Promise<void> {
    const game = this.game;
    try {
      if (game.status === "aborted") { this.failure = "gone"; return; }
      if (this.#source === "mine" && !game.published) { this.#waitPractice(query); return; }
      if (game.status === "live") {
        this.#watch(game, query);
        void this.#loadCatalog(game.ruleset, null);
        return;
      }
      if (game.published) { await this.#open(game, query); return; }
      this.#watch(game, query);
      void this.#loadCatalog(game.ruleset, null);
    } catch (problem) {
      if (!this.#aborter.signal.aborted) this.failure = problem instanceof Problem && problem.status === 401 ? "private" : "replay";
    }
  }

  #publish(viewer: Viewer): void {
    this.#viewer = viewer;
    this.state = viewer.state;
    this.#stops.push(viewer.subscribe(() => { this.state = viewer.state; }));
  }

  /** A live game: its stream, and the hand-over to the replay when it ends. */
  #watch(game: GameDetail, query: Query): void {
    const viewer = new Viewer({ game });
    this.#publish(viewer);
    if (game.status === "live") {
      this.#stops.push(watchGame(game.id, {
        ...viewer.watcher,
        finish: (done) => { viewer.watcher.finish(done); this.game = done; void this.#handOver(viewer, query); },
      }));
    } else {
      void read(fetch, "/v1/games/{game_id}/snapshot", { params: { game_id: game.id } }).then((s) => viewer.watcher.snapshot(s), () => {});
      void this.#handOver(viewer, query);
    }
  }

  /** The reader stays where they are, unless they came for a position that only the replay can show. */
  async #handOver(viewer: Viewer, query: Query): Promise<void> {
    const until = Date.now() + PUBLISH_WAIT;
    let detail = this.game;
    while (!detail.published) {
      if (Date.now() > until) { this.failure = "late"; return; }
      await new Promise((resolve) => setTimeout(resolve, 2000));
      if (this.#aborter.signal.aborted) return;
      try { detail = await read(fetch, "/v1/games/{game_id}", { params: { game_id: this.#id }, signal: this.#aborter.signal }); } catch { continue; }
      this.game = detail; viewer.update(detail);
    }
    try {
      const replay = await this.#fetchReplay(detail);
      viewer.adopt(replay);
      if (query.decision !== null || query.rev !== null || query.end) viewer.apply(query);
      else { viewer.setView(query.view); viewer.setTarget(query.target); }
      await this.#loadCatalog(detail.ruleset, replay.bundle.catalog_sha256, detail.files.replay);
    } catch (problem) {
      if (!this.#aborter.signal.aborted) this.failure = "replay";
      void problem;
    }
  }

  /** A practice game is not streamed: it is asked about until its files exist. */
  #waitPractice(query: Query): void {
    const poll = setInterval(async () => {
      try {
        const detail = await read(fetch, "/v1/me/games/{game_id}", { params: { game_id: this.#id } });
        if (detail.status === "live" || detail.status === "finished" && !detail.published) return;
        clearInterval(poll);
        this.game = detail;
        this.failure = null;
        await this.#run(query);
      } catch { /* the next tick tries again */ }
    }, 3000);
    this.#stops.push(() => clearInterval(poll));
  }

  async #fetchReplay(detail: GameDetail): Promise<ReturnType<typeof makeReplay>> {
    const signal = this.#aborter.signal;
    const mine = this.#source === "mine";
    const replayUrl = mine ? `/v1/me/games/${this.#id}/files/replay` : detail.files.replay;
    const reportsUrl = mine ? `/v1/me/games/${this.#id}/files/reports` : detail.files.reports;
    if (!replayUrl) throw new Problem(404, "not_found", "no replay", null);
    const [bundle, reports] = await Promise.all([
      file<ReplayBundle>(replayUrl, signal),
      reportsUrl ? file<GameReports>(reportsUrl, signal).catch((e) => { if (e instanceof Problem && e.status === 404) return null; throw e; }) : null,
    ]);
    return makeReplay(bundle, reports);
  }

  async #open(detail: GameDetail, query: Query): Promise<void> {
    const catalog = this.#loadCatalog(detail.ruleset, null);
    const replay = await this.#fetchReplay(detail);
    const viewer = new Viewer({ game: detail, replay, query });
    this.#publish(viewer);
    await catalog;
    if (this.catalog === null) await this.#loadCatalog(detail.ruleset, replay.bundle.catalog_sha256, detail.files.replay);
  }

  /** The cards of the game's ruleset. The ladders say where the current ones are; an older game names its own by digest. */
  async #loadCatalog(ruleset: string, sha: string | null, from?: string): Promise<void> {
    try {
      const ladders = await this.#ladders!;
      const known = ladders.ladders.find((l) => (sha ? l.ruleset.catalog.sha256 === sha : l.ruleset.id === ruleset));
      const url = known?.ruleset.catalog.url ?? (sha && from ? new URL(`../../catalogs/${sha}.json`, from).href : null);
      if (!url) throw new Problem(404, "not_found", "no catalog", null);
      const catalog = await file<Catalog>(url, this.#aborter.signal);
      if (sha && this.#viewer?.state.replay && this.#viewer.state.replay.bundle.catalog_sha256 !== sha) return;
      this.catalog = catalog;
    } catch {
      if (!this.#aborter.signal.aborted && sha !== null) this.failure = "catalog";
    }
  }
}
