import assert from "node:assert/strict";
import { test } from "node:test";
import { Scope } from "./scope.ts";

test("disposing a scope removes every listener, runs every cleanup once and in reverse order", () => {
  const scope = new Scope(), target = new EventTarget(), order: string[] = [];
  let heard = 0;
  scope.on(target, "ping", () => heard++);
  scope.add({ dispose: () => order.push("first") });
  scope.add({ dispose: () => order.push("second") });
  target.dispatchEvent(new Event("ping"));
  scope.dispose();
  scope.dispose();
  target.dispatchEvent(new Event("ping"));
  assert.equal(heard, 1);
  assert.deepEqual(order, ["second", "first"]);
});

test("something acquired after disposal is released at once", () => {
  const scope = new Scope();
  scope.dispose();
  let released = false;
  scope.add({ dispose: () => { released = true; } });
  assert.ok(released);
});
