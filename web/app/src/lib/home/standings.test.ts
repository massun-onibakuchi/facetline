import assert from "node:assert/strict";
import { test } from "node:test";
import type { Fetch } from "@facetline/client";
import { DAY, homeLadder, homeStandings, sparkDomain, sparkPaths } from "./standings.ts";

test("home defaults to 2P and accepts only supported ladders", () => {
  assert.equal(homeLadder(null), "2p");
  assert.equal(homeLadder("4p"), "4p");
  assert.equal(homeLadder("other"), "2p");
});

test("sparklines share scales, preserve gaps and show a single point", () => {
  const at = (day: number, rating: number) => ({ as_of: new Date(day * DAY).toISOString(), rating });
  const points = [at(4, 110), at(0, 100), at(0.25, 105)];
  const domain = sparkDomain([{ points }, { points: [at(1, 120)] }]);
  assert.deepEqual(domain, { min: 100, max: 120 });
  const plot = sparkPaths(points, 0, 30 * DAY, domain);
  assert.deepEqual(plot.segments.map((s) => s.length), [2, 1]);
  assert.equal(plot.firstRating, 100);
  assert.equal(plot.lastRating, 110);
  assert.equal(sparkPaths([], 0, DAY, domain).end, null);
  assert.deepEqual(sparkDomain([{ points: [at(0, 100)] }]), { min: 99.5, max: 100.5 });
});

test("history is requested for the listed bots only, on the selected ladder", async () => {
  const calls: string[] = [];
  const fetch: Fetch = async (url) => {
    calls.push(url);
    return Response.json(url.includes("rating-history") ? { series: [] } : {
      rows: [1, 2, 3].map((id) => ({ bot: { id, kind: "user" }, official: { rank: id } })),
    });
  };
  const result = await homeStandings(fetch, "3p");
  assert.equal(result.status, "ready");
  assert.equal(result.rows.length, 3);
  assert.equal(calls[0], "/v1/ladders/3p/standings?limit=3");
  assert.equal(calls[1], "/v1/ladders/3p/rating-history?bot=1&bot=2&bot=3&period=30d");
});

test("empty standings, failed standings and failed history remain distinct", async () => {
  const empty: Fetch = async () => Response.json({ rows: [] });
  assert.equal((await homeStandings(empty, "2p")).status, "ready");
  const fail: Fetch = async () => { throw new Error("offline"); };
  assert.equal((await homeStandings(fail, "2p")).status, "failed");
  const partial: Fetch = async (url) => {
    if (url.includes("rating-history")) throw new Error("offline");
    return Response.json({ rows: [{ bot: { id: 7, kind: "user" }, official: { rank: 1 } }] });
  };
  const result = await homeStandings(partial, "2p");
  assert.equal(result.status, "ready");
  assert.equal(result.historyFailed, true);
  assert.equal(result.rows.length, 1);
});
