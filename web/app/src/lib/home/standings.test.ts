import assert from "node:assert/strict";
import { test } from "node:test";
import type { Fetch } from "@facetline/client";
import { homeStandings } from "./standings.ts";

const ranked = (...ids: number[]) => ({ rows: ids.map((id, i) => ({ bot: { id }, official: { rank: i + 1, rating: 1900 - id } })) });
const house = { rows: [{ bot: { id: 90 }, official: null }, ...[91, 92, 93, 94, 95, 96].map((id) => ({ bot: { id }, official: { rank: null, rating: 2000 } }))] };

/** Answers the paths given and fails the others. */
async function load(answers: Record<string, object>) {
  const calls: string[] = [];
  const fetch: Fetch = async (url) => {
    const path = url.replace("/v1/ladders/", "").replace("?limit=5", "");
    calls.push(path);
    if (!answers[path]) throw new Error("offline");
    return Response.json(answers[path]);
  };
  const ladders = await homeStandings(fetch);
  return { calls, shown: ladders.map((l) => l.leaders?.map((x) => [x.bot.id, x.rank]) ?? null) };
}

test("rated house bots take only the places ranked bots leave, and are read only then", async () => {
  const { calls, shown } = await load({
    "2p/standings": ranked(1, 2, 3, 4, 5), "3p/standings": ranked(), "4p/standings": ranked(4),
    "3p/standings/house": house, "4p/standings/house": house,
  });
  assert.deepEqual(shown, [[[1, 1], [2, 2], [3, 3], [4, 4], [5, 5]], [91, 92, 93, 94, 95].map((id) => [id, null]), [[4, 1], [91, null], [92, null], [93, null], [94, null]]]);
  assert.equal(calls.length, 5);
});

test("a failure stays within its ladder and never hides ranked bots", async () => {
  const { shown } = await load({ "3p/standings": ranked(), "4p/standings": ranked(4) });
  assert.deepEqual(shown, [null, null, [[4, 1]]]);
});
