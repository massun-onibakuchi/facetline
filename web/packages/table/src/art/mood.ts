import { type RGB, rgb } from "./util.ts";

/** The world of one bonus colour: its light, its sky and the materials of its landscapes. */
export interface Mood {
  sky: [RGB, RGB, RGB]; haze: RGB; far: RGB; mid: RGB; ground: RGB; water: [RGB, RGB];
  stone: RGB; roof: RGB; wood: RGB; leaf: [RGB, RGB, RGB]; glow: RGB; accent: RGB; sun: RGB;
  night: boolean;
}

const m = (o: { [K in keyof Mood]: Mood[K] extends RGB ? string : Mood[K] extends RGB[] ? string[] : Mood[K] }): Mood => {
  const c = (h: string): RGB => rgb(h);
  return {
    sky: o.sky.map(c) as Mood["sky"], haze: c(o.haze), far: c(o.far), mid: c(o.mid), ground: c(o.ground), water: o.water.map(c) as Mood["water"],
    stone: c(o.stone), roof: c(o.roof), wood: c(o.wood), leaf: o.leaf.map(c) as Mood["leaf"], glow: c(o.glow), accent: c(o.accent), sun: c(o.sun), night: o.night,
  };
};

/** white, blue, green, red, black */
export const MOODS: Mood[] = [
  m({ sky: ["#8eaed8", "#cfd3e8", "#f8e4d6"], haze: "#e9e5f0", far: "#9fb0d0", mid: "#c9d3e6", ground: "#aab49a", water: ["#7fa6c8", "#496f96"], stone: "#d9d3ca", roof: "#7a8aa8", wood: "#8a7a68", leaf: ["#2e4a4c", "#46686a", "#8fb1a4"], glow: "#ffe0b0", accent: "#c9a0d8", sun: "#fff1d8", night: false }),
  m({ sky: ["#2a6ac0", "#76b2e6", "#e2f2f4"], haze: "#d3e8ee", far: "#6d93b9", mid: "#4f86ae", ground: "#c9b78e", water: ["#2e8cba", "#175a88"], stone: "#dcc7a2", roof: "#bc5a3c", wood: "#7a5a3c", leaf: ["#2f6a52", "#4a8a62", "#8dba7a"], glow: "#ffd9a0", accent: "#f2f2f0", sun: "#fff6dc", night: false }),
  m({ sky: ["#4f9ad6", "#a6d0ee", "#f8f0c8"], haze: "#e2eacb", far: "#7aa48a", mid: "#5c9a4c", ground: "#6aa848", water: ["#4f9aa0", "#2a6a72"], stone: "#bfb294", roof: "#a9523a", wood: "#7a5a38", leaf: ["#2a6429", "#4c9238", "#a4c850"], glow: "#ffe6a0", accent: "#f4d35e", sun: "#fff4c8", night: false }),
  m({ sky: ["#b84a3a", "#ee8a50", "#fbd48c"], haze: "#f2bc90", far: "#a8523a", mid: "#c4683e", ground: "#b86e40", water: ["#d0735c", "#8c3f3c"], stone: "#cc9060", roof: "#8e3a2c", wood: "#6a4028", leaf: ["#5e5a2c", "#82803c", "#b8a850"], glow: "#ffcc7a", accent: "#ffe08a", sun: "#fff0c0", night: false }),
  m({ sky: ["#0d1030", "#2a2c5a", "#74608e"], haze: "#3e3a6a", far: "#26264a", mid: "#1c1c34", ground: "#20283a", water: ["#18204a", "#0c1230"], stone: "#4e5268", roof: "#2a2c44", wood: "#3a2e30", leaf: ["#141c2c", "#22304a", "#3c5470"], glow: "#ffb44a", accent: "#ff9a3a", sun: "#e8ecff", night: true }),
];
