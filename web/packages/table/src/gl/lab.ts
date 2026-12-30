import { BackSide, BoxGeometry, Color, Mesh, MeshBasicMaterial, PMREMGenerator, PlaneGeometry, Scene, type WebGLRenderer, type WebGLRenderTarget } from "three";

/** Reflections for glossy parts: a tiny light-box scene (warm key softbox, cool fill, overhead strip), filtered once. */
export function lightBox(renderer: WebGLRenderer): WebGLRenderTarget {
  const lab = new Scene(), geos = [new BoxGeometry(24, 24, 24), new PlaneGeometry(1, 1)], mats: MeshBasicMaterial[] = [];
  const room = new MeshBasicMaterial({ color: "#1a1411", side: BackSide });
  mats.push(room);
  lab.add(new Mesh(geos[0], room));
  const panel = (c: [number, number, number], k: number, at: [number, number, number], w: number, h: number): void => {
    const m = new MeshBasicMaterial({ color: new Color(c[0] * k, c[1] * k, c[2] * k), side: 2 });
    mats.push(m);
    const p = new Mesh(geos[1], m);
    p.position.set(...at); p.scale.set(w, h, 1); p.lookAt(0, 0, 0);
    lab.add(p);
  };
  panel([1, 0.86, 0.68], 9, [-7, 9, -3], 7, 5);
  panel([0.62, 0.72, 1], 3, [8, 4, 5], 6, 3.5);
  panel([1, 0.95, 0.9], 3.5, [0, 11, 2], 12, 1.6);
  const pm = new PMREMGenerator(renderer), rt = pm.fromScene(lab, 0.04);
  pm.dispose();
  for (const g of geos) g.dispose();
  for (const m of mats) m.dispose();
  return rt;
}
