import { type AnswerOf, Problem, read } from "./request.ts";
import type { components } from "./schema.d.ts";

type Schemas = components["schemas"];

/** How current what is shown is. */
export type Link = "live" | "reconnecting" | "polling";

const RETRY = 30_000;
const POLL = 1_000;

/**
 * A stream of server-sent events that is given up when the server refuses it, as it does when it is
 * full. `instead` then runs every second, and the stream is tried again from time to time.
 */
function stream(url: string, events: Record<string, (data: unknown) => void>, link: (state: Link) => void, instead: () => Promise<void>): () => void {
  let source: EventSource | undefined, timer: ReturnType<typeof setTimeout> | undefined, over = false;
  const open = (): void => {
    source = new EventSource(url);
    source.onopen = () => link("live");
    source.onerror = () => {
      if (source!.readyState !== EventSource.CLOSED) return link("reconnecting"); // the browser tries again by itself
      link("reconnecting");
      const until = Date.now() + RETRY;
      const poll = async (): Promise<void> => {
        if (over) return;
        if (Date.now() > until) return open();
        await instead().then(() => link("polling"), () => link("reconnecting"));
        if (!over) timer = setTimeout(poll, POLL);
      };
      void poll();
    };
    for (const [name, take] of Object.entries(events)) source.addEventListener(name, (e) => take(JSON.parse((e as MessageEvent<string>).data)));
  };
  open();
  return () => { over = true; clearTimeout(timer); source?.close(); };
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
  const resync = async (): Promise<void> => {
    try {
      const now = await read(fetch, "/v1/games/{game_id}/snapshot", { params: { game_id: id } });
      if (now.rev > rev) { rev = now.rev; on.snapshot(now); } else on.clocks(now.clocks);
      if (now.observation.to_move !== null) return;
    } catch (problem) {
      if (!(problem instanceof Problem) || problem.status !== 404) throw problem;
    }
    // Nobody is to move, or the game is no longer among the live ones: how did it end?
    const game = await read(fetch, "/v1/games/{game_id}", { params: { game_id: id } });
    if (game.status !== "live") end(game);
  };
  const end = (game: Schemas["GameDetail"]): void => { stop(); on.finish(game); };
  stop = stream(`/v1/games/${id}/live`, {
    snapshot: (data) => { const now = data as Schemas["LiveSnapshot"]; rev = now.rev; on.snapshot(now); },
    step: (data) => {
      const step = data as Schemas["Step"];
      if (step.rev <= rev) return;
      if (step.rev > rev + 1) return void resync();
      rev = step.rev; on.step(step);
    },
    clocks: (data) => on.clocks(data as Schemas["Clocks"]),
    finish: (data) => end(data as Schemas["GameDetail"]),
  }, on.link, resync);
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
  let polls = 0;
  return stream("/v1/arena/live", {
    sync: (data) => on.sync(data as AnswerOf<"/v1/arena">),
    tile: (data) => on.tile(data as Schemas["Game"]),
    activity: (data) => on.activity(data as Schemas["LadderCounts"][]),
  }, on.link, async () => { if (polls++ % 3 === 0) on.sync(await read(fetch, "/v1/arena")); });
}
