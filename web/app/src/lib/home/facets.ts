import { BOX, CUTS, OUTLINES, SIGNAL } from "./cuts.ts";

const CORNERS = CUTS[0]!.length, SEGMENTS = CORNERS - 1, INSTANCES = 2 * OUTLINES * SEGMENTS;
/** Seconds from one cut to the next, and how many of them the change takes. */
const PERIOD = 8, CHANGE = 5.5;
/** Seconds an outline takes from the outermost place to the innermost. */
const TRAVEL = 48;
const MAX_RATIO = 2;
/** Displays above 60 Hz draw every other frame or so: the motion is slow. */
const MIN_FRAME_MS = 12;

// Every line is a quad worked out from its number, so a frame uploads a few uniforms and no vertices.
const VERTEX = `#version 300 es
precision highp float;
uniform vec4 from[${CORNERS}], to[${CORNERS}];
uniform float change, travel, time;
uniform vec2 size, box;
uniform vec3 pointer; // x and y in pixels, then how much it counts
uniform vec3 signal, structure;
out float across;
flat out float halfWidth;
flat out vec4 color;

vec2 corner(int k, float t, float side) {
  float m = smoothstep(0., 1., change * 1.7 - t * .7); // the outermost outline changes first
  vec4 c = mix(from[k], to[k], m);
  vec2 p = mix(c.xy, c.zw, t) * box / vec2(${BOX[0]}., ${BOX[1]}.);
  p += vec2(sin(time * .31 + t * 2.6), cos(time * .23 + t * 3.1)) * 7. * t;
  if (side > 0.) p.x = size.x - p.x;
  p += (pointer.xy - size * .5) / size * vec2(70., 50.) * (t - .35) * pointer.z; // inner outlines lie deeper
  vec2 away = p - pointer.xy;
  return p + away * .22 * exp(-dot(away, away) / 16000.) * pointer.z;
}

void main() {
  int segment = gl_InstanceID % ${SEGMENTS}, line = gl_InstanceID / ${SEGMENTS};
  float side = float(line % 2);
  float t = fract((float(line / 2) + .5) / ${OUTLINES}. + travel);
  vec2 a = corner(segment, t, side), b = corner(segment + 1, t, side);
  vec2 along = b - a;
  along /= max(length(along), 1e-3);
  vec2 normal = vec2(-along.y, along.x);

  // A facet flashes while it faces the light, which circles slowly and leans to the pointer.
  vec2 middle = (a + b) * .5;
  float angle = time * .35 + t * 1.6 + side * 2.;
  float facing = abs(dot(normal, vec2(cos(angle), sin(angle))));
  vec2 near = middle - pointer.xy;
  float glint = pow(facing, 24.) * .8 + exp(-dot(near, near) / 22000.) * .7 * pointer.z;
  glint = min(glint, 1.);

  float ends = smoothstep(0., .07, t) * smoothstep(1., .9, t);
  vec3 base = mix(signal, structure, smoothstep(-.05, .05, t - ${SIGNAL}. / ${OUTLINES}.));
  color = vec4(mix(base, mix(base, vec3(1.), .55), glint), ends * mix(.82, 1., glint));
  halfWidth = mix(.55, 1., glint);

  vec2 quad = vec2(gl_VertexID & 1, gl_VertexID >> 1);
  across = (quad.y * 2. - 1.) * (halfWidth + 1.);
  vec2 p = mix(a, b, quad.x) + normal * across;
  gl_Position = vec4(p / size * vec2(2., -2.) + vec2(-1., 1.), 0., 1.);
}`;

const FRAGMENT = `#version 300 es
precision mediump float;
uniform float ratio;
in float across;
flat in float halfWidth;
flat in vec4 color;
out vec4 ink;
void main() {
  float cover = clamp((halfWidth - abs(across)) * ratio + .5, 0., 1.) * color.a;
  ink = vec4(color.rgb * cover, cover);
}`;

const channels = (css: string): number[] => css.match(/[\d.]+/g)!.slice(0, 3).map((c) => Number(c) / 255);

export type Facets = { run(on: boolean): void; dispose(): void };

/**
 * Draws the moving cuts over `canvas`; `art` is the still picture at the left edge, whose box they keep. It draws
 * only while it runs and is on screen. Returns null where WebGL is missing or done in software: the still picture is
 * better there. `lost` is called when the graphics context goes away.
 */
export function facets(canvas: HTMLCanvasElement, art: Element, lost: () => void): Facets | null {
  const gl = canvas.getContext("webgl2", { antialias: false, depth: false, powerPreference: "low-power", failIfMajorPerformanceCaveat: true });
  if (!gl) return null;
  const program = gl.createProgram();
  for (const [type, source] of [[gl.VERTEX_SHADER, VERTEX], [gl.FRAGMENT_SHADER, FRAGMENT]] as const) {
    const shader = gl.createShader(type)!;
    gl.shaderSource(shader, source);
    gl.compileShader(shader);
    gl.attachShader(program, shader);
  }
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) return null;
  gl.useProgram(program);
  gl.enable(gl.BLEND);
  gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
  const at = (name: string) => gl.getUniformLocation(program, name);
  const u = { from: at("from"), to: at("to"), change: at("change"), travel: at("travel"), time: at("time"), size: at("size"), box: at("box"), pointer: at("pointer"), ratio: at("ratio") };
  const style = getComputedStyle(canvas);
  gl.uniform3fv(at("signal"), channels(style.color));
  gl.uniform3fv(at("structure"), channels(style.borderTopColor));

  const cuts = CUTS.map((cut) => new Float32Array(cut.flat()));
  let cut = -1, seconds = 0;
  const pointer = { x: 0, y: 0, weight: 0, clientX: 0, clientY: 0, over: false };

  function draw(): void {
    const turn = Math.floor(seconds / PERIOD);
    if (turn !== cut) {
      cut = turn;
      gl!.uniform4fv(u.from, cuts[turn % cuts.length]!);
      gl!.uniform4fv(u.to, cuts[(turn + 1) % cuts.length]!);
    }
    gl!.uniform1f(u.change, Math.max(0, (seconds % PERIOD) - (PERIOD - CHANGE)) / CHANGE);
    gl!.uniform1f(u.travel, (seconds / TRAVEL) % 1);
    gl!.uniform1f(u.time, seconds);
    gl!.uniform3f(u.pointer, pointer.x, pointer.y, pointer.weight);
    gl!.clear(gl!.COLOR_BUFFER_BIT);
    gl!.drawArraysInstanced(gl!.TRIANGLE_STRIP, 0, 4, INSTANCES);
  }

  let frame = 0, last = 0, running = false, visible = false;
  function tick(now: number): void {
    frame = requestAnimationFrame(tick);
    const passed = now - last;
    if (passed < MIN_FRAME_MS) return;
    last = now;
    const step = Math.min(passed, 50) / 1000; // a tab that was hidden goes on where it stopped
    seconds += step;
    if (pointer.over) {
      const box = canvas.getBoundingClientRect(), x = pointer.clientX - box.left, y = pointer.clientY - box.top;
      const follow = pointer.weight < 0.01 ? 1 : 1 - Math.exp(-step * 9);
      pointer.x += (x - pointer.x) * follow;
      pointer.y += (y - pointer.y) * follow;
    }
    pointer.weight += ((pointer.over ? 1 : 0) - pointer.weight) * (1 - Math.exp(-step * 4));
    draw();
  }
  function schedule(): void {
    const on = running && visible;
    if (on && !frame) { last = performance.now(); frame = requestAnimationFrame(tick); }
    if (!on && frame) { cancelAnimationFrame(frame); frame = 0; }
  }

  const sizes = new ResizeObserver(() => {
    const ratio = Math.min(devicePixelRatio, MAX_RATIO), width = canvas.clientWidth, height = canvas.clientHeight;
    canvas.width = Math.round(width * ratio);
    canvas.height = Math.round(height * ratio);
    gl.viewport(0, 0, canvas.width, canvas.height);
    gl.uniform2f(u.size, width, height);
    gl.uniform2f(u.box, art.getBoundingClientRect().width, height);
    gl.uniform1f(u.ratio, ratio);
    draw(); // resizing clears the picture, also while it is paused
  });
  const views = new IntersectionObserver(([entry]) => { visible = entry!.isIntersecting; schedule(); });
  const listening = new AbortController(), { signal } = listening, hero = canvas.parentElement!;
  hero.addEventListener("pointermove", (e) => { pointer.over = true; pointer.clientX = e.clientX; pointer.clientY = e.clientY; }, { signal, passive: true });
  hero.addEventListener("pointerleave", () => { pointer.over = false; }, { signal });

  function dispose(): void {
    running = false;
    schedule();
    sizes.disconnect();
    views.disconnect();
    listening.abort();
    gl!.getExtension("WEBGL_lose_context")?.loseContext(); // browsers keep few contexts, and the table needs one
  }
  canvas.addEventListener("webglcontextlost", () => { dispose(); lost(); }, { signal });
  sizes.observe(canvas);
  views.observe(canvas);
  return { run(on) { running = on; schedule(); }, dispose };
}
