import { readFileSync } from "node:fs";
import type { Clocks, Game, GameDetail, GameEvent, GameReports, LiveSnapshot, Observation, PublicPosition, ReplayBundle, Step } from "@facetline/client";
import type { Env } from "./viewer.ts";

export const fixture = (name: string): ReplayBundle => JSON.parse(readFileSync(new URL(`../test/fixtures/${name}.json`, import.meta.url), "utf8"));

/** Timers and clocks the test turns by hand. */
export function manual(): Env & { time: number; wallTime: number; due: { at: number; run: () => void }[]; fire(): number | null } {
  const env = {
    time: 0, wallTime: Date.parse("2026-01-01T00:00:00Z"), due: [] as { at: number; run: () => void }[],
    now: () => env.time, wall: () => env.wallTime,
    after(ms: number, run: () => void) { const timer = { at: env.time + ms, run }; env.due.push(timer); return () => { env.due = env.due.filter((t) => t !== timer); }; },
    /** Runs the earliest timer and returns how long it waited, or null if none is set. */
    fire() { const next = env.due.sort((a, b) => a.at - b.at)[0]; if (!next) return null; env.due = env.due.filter((t) => t !== next); const waited = next.at - env.time; env.time = next.at; env.wallTime += waited; next.run(); return waited; },
  };
  return env;
}

export const clocks = (running: number | null, remaining: number[], asOf = "2026-01-01T00:00:00Z"): Clocks => ({ remaining_ms: remaining, running, as_of: asOf });

/** The part of an observation the synthetic games change: each seat's prestige and purchased cards, by what the events say. */
export function fold(seats: number, steps: readonly Step[]): { prestige: number[]; cards: number[]; turn: number } {
  const prestige = Array<number>(seats).fill(0), cards = Array<number>(seats).fill(0);
  let turn = 0;
  for (const step of steps) {
    turn++;
    for (const e of step.events) if (e.type === "buy") { prestige[e.seat!]! += 1; cards[e.seat!]! += 1; }
  }
  return { prestige, cards, turn };
}

export type Plan = { seat: number; kind?: "forced" | "elimination" | "standin"; type?: GameEvent["type"] }[];

/** A game of the given steps, each position carrying only what `fold` computes. */
export function synthetic(seats: number, plan: Plan): ReplayBundle {
  const observationAt = (i: number, steps: Step[]): Observation => {
    const f = fold(seats, steps);
    return { viewer: null, turn: f.turn, turn_cap: 160, to_move: plan[i]?.seat ?? null, pending: null, final_round: false, bank: [4, 4, 4, 4, 4, 5], nobles: [], market: Array(12).fill(null), decks: [0, 0, 0],
      players: Array.from({ length: seats }, (_, s) => ({ tokens: [0, 0, 0, 0, 0, 0], bonuses: [0, 0, 0, 0, 0], prestige: f.prestige[s]!, cards: [], nobles: [], reserved: [], eliminated: false })) } as Observation;
  };
  const t0 = Date.parse("2026-01-01T00:00:00Z");
  const positionOf = (i: number, steps: Step[]): PublicPosition => ({ rev: i, open_decision: null, observation: observationAt(i, steps), clocks: clocks(plan[i]?.seat ?? null, Array(seats).fill(120_000 - i * 100), new Date(t0 + i * 1000).toISOString()) });
  const steps: Step[] = [];
  let decision = 0;
  plan.forEach((p, i) => {
    const kind = p.kind ?? "decision";
    const type = kind === "elimination" ? "eliminated" : (p.type ?? "buy");
    const event: GameEvent = { type, turn: i, seat: p.seat, ...(kind === "decision" || kind === "standin" ? { decision } : {}), ...(kind === "forced" ? { auto: true } : {}), ...(kind === "standin" ? { standin: true } : {}), ...(type === "buy" ? { gems: [0, 0, 0, 0, 0, 0], card: 1, tier: 1, slot: 0, source: "market" } : {}), ...(type === "eliminated" ? { reason: "timeout" } : {}) };
    const step = { ...positionOf(i + 1, [...steps, { events: [event] } as unknown as Step]), seat: p.seat, decision: kind === "decision" || kind === "standin" ? decision : null, standin: kind === "standin", elapsed_ms: 500, events: [event] } as Step;
    if (step.decision !== null) decision++;
    steps.push(step);
  });
  return { format: "facetline-replay-v1", game_id: 1, ruleset: "test", catalog_sha256: "0".repeat(64), initial: positionOf(0, []), steps, concealed: [], result: { termination: "target_score", placements: Array(seats).fill(1), prestige: Array(seats).fill(0), purchased_cards: Array(seats).fill(0), eliminations: [] } };
}

export const game = (seats: number, status: Game["status"] = "live"): Game => ({ id: 1, ladder: "4p", seats, mode: "ranked", status, started_at: "2026-01-01T00:00:00Z", finished_at: null, decision: 0, turn: 0, players: [] }) as unknown as Game;
export const detail = (seats: number, published: boolean): GameDetail => ({ ...game(seats, "finished"), ruleset: "test", time_control: { initial_ms: 120000, increment_ms: 3000 }, published, files: {}, players: Array.from({ length: seats }, (_, seat) => ({ seat, prestige: 0, bot: { id: seat + 1, name: `bot${seat}` } })) }) as unknown as GameDetail;

/** The snapshot a live viewer is given after `rev` steps of the bundle. */
export function snapshotAt(bundle: ReplayBundle, rev: number): LiveSnapshot {
  const position = rev === 0 ? bundle.initial : bundle.steps[rev - 1]!;
  return { rev, open_decision: position.open_decision, observation: position.observation, clocks: position.clocks, game: game(bundle.initial.observation.players.length), history: bundle.steps.slice(0, rev).flatMap((s) => s.events) };
}

export const reportsOf = (entries: { decision: number; seat: number; chances?: number[][] }[]): GameReports => ({ format: "facetline-reports-v1", game_id: 1, reports: entries.map(({ decision, seat, chances }) => ({ decision, seat, report: chances ? { placement_probabilities: chances } : { note: "x" } })) });
