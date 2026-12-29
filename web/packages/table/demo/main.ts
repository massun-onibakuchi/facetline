import type { Catalog, ReplayBundle, Step } from "@gemgate/client";
import type { Table } from "../src/index.ts";

// ?fixed: every call of window.__step(n) advances the page clock by n frames of 1/60 s, for deterministic captures.
if (new URLSearchParams(location.search).has("fixed")) {
  let frame = 0, id = 0;
  const waiting = new Map<number, FrameRequestCallback>();
  performance.now = () => (frame * 1000) / 60;
  window.requestAnimationFrame = (cb) => { waiting.set(++id, cb); return id; };
  window.cancelAnimationFrame = (n) => { waiting.delete(n); };
  (window as unknown as { __step: (n: number) => void }).__step = (n = 1) => {
    for (let i = 0; i < n; i++) { frame++; const due = [...waiting]; waiting.clear(); for (const [, cb] of due) cb(performance.now()); }
  };
}
const { createTable } = await import("../src/index.ts");
const $ = <T extends HTMLElement>(id: string): T => document.getElementById(id) as T;
const q = new URLSearchParams(location.search);
document.body.classList.toggle("bare", q.has("bare"));
if (q.has("nogl")) {
  const get = HTMLCanvasElement.prototype.getContext;
  HTMLCanvasElement.prototype.getContext = function (this: HTMLCanvasElement, kind: string, ...rest: unknown[]) { return kind.includes("webgl") ? null : (get as Function).call(this, kind, ...rest); } as typeof get;
}

const catalog: Catalog = await (await fetch("catalog.json")).json();
$<HTMLSelectElement>("game").value = q.get("game") ?? "4p";
$<HTMLSelectElement>("speed").value = q.get("speed") ?? "1";
let bundle: ReplayBundle, table: Table, at = 0, auto = false;
const reduced = $<HTMLInputElement>("reduced");
reduced.checked = q.has("reduced");

const viewAt = (i: number) => ({ observation: i ? bundle.steps[i - 1]!.observation : bundle.initial.observation, lastStep: bundle.steps[i - 1] });
const speed = (): number => +$<HTMLSelectElement>("speed").value;

function seats(i: number): void {
  const o = viewAt(i).observation, n = o.players.length, top = n === 4 ? [0, 1] : n === 3 ? [0] : [0], bottom = [...o.players.keys()].filter((s) => !top.includes(s));
  const box = (s: number): string => `<div class="seat ${o.to_move === s ? "on" : ""}">Seat ${s + 1} · ${o.players[s]!.prestige} pts · ${o.players[s]!.reserved.length} reserved</div>`;
  $("top").innerHTML = top.map(box).join(""); $("bottom").innerHTML = bottom.map(box).join("");
  $("at").textContent = `${i} / ${bundle.steps.length}`;
  $<HTMLInputElement>("seek").value = String(i);
}

function inspect(): void { /* the app opens a card viewer here */ }

async function load(): Promise<void> {
  table?.destroy();
  bundle = await (await fetch(`replay-${$<HTMLSelectElement>("game").value}.json`)).json();
  $<HTMLInputElement>("seek").max = String(bundle.steps.length);
  table = createTable($("host"), {
    catalog, locale: $<HTMLSelectElement>("lang").value as "en" | "ja", reducedMotion: reduced.checked,
    onInspect: (t) => { $("info").textContent = t ? JSON.stringify(t) : ""; inspect(); },
    onRenderer: (k) => { document.title = `table: ${k}`; },
  });
  at = +(q.get("step") ?? 0);
  table.show(viewAt(at)); seats(at);
  table.setCinematic(q.has("cine"));
  $<HTMLInputElement>("cine").checked = q.has("cine");
}

async function forward(): Promise<void> {
  if (at >= bundle.steps.length) { auto = false; return; }
  const step: Step = bundle.steps[at]!;
  at++; seats(at);
  await table.play(step, viewAt(at), speed());
}

async function run(): Promise<void> { while (auto && at < bundle.steps.length) await forward(); auto = false; }

$("next").onclick = () => { auto = false; void forward(); };
$("prev").onclick = () => { auto = false; at = Math.max(0, at - 1); table.show(viewAt(at)); seats(at); };
$("auto").onclick = () => { auto = !auto; if (auto) void run(); };
$<HTMLInputElement>("seek").oninput = (e) => { auto = false; at = +(e.target as HTMLInputElement).value; table.show(viewAt(at)); seats(at); };
$("cine").onchange = (e) => table.setCinematic((e.target as HTMLInputElement).checked);
reduced.onchange = () => void load();
$("game").onchange = () => void load();
$("lang").onchange = (e) => table.setLocale((e.target as HTMLSelectElement).value as "en" | "ja");
let loser: WEBGL_lose_context | null = null;
$("lose").onclick = () => { loser = ($("host").querySelector("canvas")?.getContext("webgl2") ?? null)?.getExtension("WEBGL_lose_context") ?? null; loser?.loseContext(); };
$("restore").onclick = () => loser?.restoreContext();
window.addEventListener("keydown", (e) => { if (e.key === "ArrowRight") void forward(); });
await load();
if (q.has("auto")) { auto = true; void run(); }
