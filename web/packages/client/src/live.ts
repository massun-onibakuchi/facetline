import { type AnswerOf, Problem, read } from "./request.ts";
import type { components } from "./schema.d.ts";

type Schemas = components["schemas"];

/** How current what is shown is. */
export type Link = "live" | "reconnecting" | "polling";

const RETRY = 30_000;

/** Owns one EventSource or one serial polling loop, never both. */
function stream(
  url: string,
  events: Record<string, (data: unknown, reconnect: () => void) => void>,
  link: (state: Link) => void,
  every: number,
  instead: (signal: AbortSignal) => Promise<void>,
): () => void {
  let source: EventSource | undefined, polling: AbortController | undefined;
  let timer: ReturnType<typeof setTimeout> | undefined, stopped = false;
  const open = (): void => {
    const current = new EventSource(url);
    source = current;
    current.onopen = () => { if (source === current) link("live"); };
    current.onerror = () => {
      if (source !== current) return;
      if (current.readyState !== EventSource.CLOSED) return link("reconnecting"); // the browser tries again by itself
      source = undefined;
      polling = new AbortController();
      const { signal } = polling;
      link("reconnecting");
      const until = performance.now() + RETRY;
      const poll = async (): Promise<void> => {
        if (signal.aborted) return;
        if (performance.now() >= until) { polling = undefined; open(); return; }
        let state: Link = "polling";
        try { await instead(signal); } catch { state = "reconnecting"; }
        if (signal.aborted) return;
        link(state);
        if (!signal.aborted) timer = setTimeout(poll, Math.max(0, Math.min(every, until - performance.now())));
      };
      void poll();
    };
    const reconnect = (): void => {
      source = undefined;
      current.close();
      link("reconnecting");
      if (!stopped) open(); // a new EventSource has no Last-Event-ID, so it starts with a snapshot
    };
    for (const [name, take] of Object.entries(events)) {
      current.addEventListener(name, (e) => {
        if (source === current) take(JSON.parse((e as MessageEvent<string>).data), reconnect);
      });
    }
  };
  open();
  return () => {
    stopped = true;
    clearTimeout(timer);
    polling?.abort();
    const current = source;
    source = undefined;
    current?.close();
  };
}

export interface GameWatcher {
  /** The whole position: at first, and whenever steps were missed. */
  snapshot(position: Schemas["LiveSnapshot"]): void;
  step(step: Schemas["Step"]): void;
  clocks(clocks: Schemas["Clocks"]): void;
  finish(game: Schemas["GameDetail"]): void;
  link(state: Link): void;
}

/** Follows a live game until it ends or the returned function is called. Steps arrive in order and without gaps. */
export function watchGame(id: number, on: GameWatcher): () => void {
  let rev = -1, stop = (): void => {};
  const resync = async (signal: AbortSignal): Promise<void> => {
    const options = { params: { game_id: id }, signal };
    let now: Schemas["LiveSnapshot"] | undefined;
    try {
      now = await read(fetch, "/v1/games/{game_id}/snapshot", options);
    } catch (problem) {
      if (!(problem instanceof Problem) || problem.status !== 404) throw problem;
    }
    if (signal.aborted) return;
    if (now) {
      if (now.rev > rev) { rev = now.rev; on.snapshot(now); }
      else if (now.rev === rev) on.clocks(now.clocks);
      if (now.observation.to_move !== null || signal.aborted) return;
    }
    // Nobody is to move, or the game is no longer among the live ones: how did it end?
    const game = await read(fetch, "/v1/games/{game_id}", options);
    if (!signal.aborted && game.status !== "live") end(game);
  };
  const end = (game: Schemas["GameDetail"]): void => { stop(); on.finish(game); };
  stop = stream(`/v1/games/${id}/live`, {
    snapshot: (data) => {
      const now = data as Schemas["LiveSnapshot"];
      if (now.rev >= rev) { rev = now.rev; on.snapshot(now); }
    },
    step: (data, reconnect) => {
      const step = data as Schemas["Step"];
      if (step.rev <= rev) return;
      if (step.rev > rev + 1) return reconnect();
      rev = step.rev; on.step(step);
    },
    clocks: (data) => on.clocks(data as Schemas["Clocks"]),
    finish: (data) => end(data as Schemas["GameDetail"]),
  }, on.link, 1_000, resync);
  return () => stop();
}

export interface ArenaWatcher {
  /** The newest games and the counts, whole. */
  sync(arena: AnswerOf<"/v1/arena">): void;
  tile(game: Schemas["Game"]): void;
  activity(counts: Schemas["LadderCounts"][]): void;
  link(state: Link): void;
}

/** Follows the arena's grid until the returned function is called. */
export function watchArena(on: ArenaWatcher): () => void {
  return stream("/v1/arena/live", {
    sync: (data) => on.sync(data as AnswerOf<"/v1/arena">),
    tile: (data) => on.tile(data as Schemas["Game"]),
    activity: (data) => on.activity(data as Schemas["LadderCounts"][]),
  }, on.link, 3_000, async (signal) => {
    const arena = await read(fetch, "/v1/arena", { signal });
    if (!signal.aborted) on.sync(arena);
  });
}
