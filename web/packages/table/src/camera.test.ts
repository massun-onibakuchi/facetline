import assert from "node:assert/strict";
import { test } from "node:test";
import { NARROW, contractPose, exitReach, project } from "./camera.ts";
import { seatExit, tableBounds } from "./layout.ts";

test("the camera shows the whole table at every aspect ratio, phones included", () => {
  for (const aspect of [0.4, 0.62, 1, 1.4, 2, 3]) {
    const p = contractPose(aspect);
    assert.equal(p.yaw, 0);
    for (const pt of tableBounds(aspect < NARROW)) {
      const n = project(p, aspect, pt);
      assert.ok(n.depth > 0 && Math.abs(n.x) <= 1 && Math.abs(n.y) <= 1, `aspect ${aspect}`);
    }
  }
});

test("things sent to a seat leave beyond the frame", () => {
  for (const aspect of [0.62, 1.4, 2.2]) {
    const p = contractPose(aspect);
    for (const [seat, seats] of [[0, 4], [1, 4], [2, 4], [3, 4], [0, 2], [1, 2]] as const) {
      const reach = exitReach(p, aspect, (r) => seatExit(0, 2, r)), n = project(p, aspect, seatExit(seat, seats, reach));
      assert.ok(Math.abs(n.y) > 1 || Math.abs(n.x) > 1, `seat ${seat}/${seats} at ${aspect}`);
    }
  }
});
