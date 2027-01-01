import {
  AmbientLight, CanvasTexture, DirectionalLight, ExtrudeGeometry, Fog, Group, HemisphereLight, Mesh, MeshBasicMaterial, MeshLambertMaterial,
  MeshStandardMaterial, NeutralToneMapping, PCFShadowMap, PerspectiveCamera, PlaneGeometry, RepeatWrapping, SRGBColorSpace, Scene, Shape, WebGLRenderer,
} from "three";
import { VFOV } from "../camera.ts";
import { FELT, RIM } from "../layout.ts";
import type { Palette } from "../palette.ts";
import { blobCanvas, feltCanvas, floorCanvas, woodCanvas } from "./canvases.ts";
import { lightBox } from "./lab.ts";

/** The renderer, the camera, the light and the furniture: felt, wooden rim, table body. */
export interface Stage {
  renderer: WebGLRenderer;
  scene: Scene;
  camera: PerspectiveCamera;
  /** Everything that sits on the table. */
  world: Group;
  /** Lets the floor fall away into the backdrop. */
  fog: Fog;
  maxAniso: number;
  setNobles(n: number): void;
  setShadowSize(px: number): void;
  dispose(): void;
}

/** The table's body under the rim: rounded like the rim, a little smaller, and its top lies below the felt. */
function apronGeometry(): ExtrudeGeometry {
  const x = FELT.hw + RIM.w - 0.006, z0 = FELT.z0 - RIM.w + 0.006, z1 = FELT.z1 + RIM.w - 0.006, r = 0.014, y0 = -z1, y1 = -z0, s = new Shape();
  s.moveTo(-x + r, y0); s.lineTo(x - r, y0); s.quadraticCurveTo(x, y0, x, y0 + r); s.lineTo(x, y1 - r); s.quadraticCurveTo(x, y1, x - r, y1);
  s.lineTo(-x + r, y1); s.quadraticCurveTo(-x, y1, -x, y1 - r); s.lineTo(-x, y0 + r); s.quadraticCurveTo(-x, y0, -x + r, y0);
  return new ExtrudeGeometry(s, { depth: APRON_H, bevelEnabled: false, curveSegments: 6 }).rotateX(-Math.PI / 2).translate(0, -APRON_H - APRON_GAP, 0);
}

function rimGeometry(): ExtrudeGeometry {
  const bt = 0.005, bs = 0.005, w = RIM.w;
  const rect = (x0: number, x1: number, z0: number, z1: number, r: number, path: Shape): void => {
    // Shape y runs toward -z so that, laid flat, the shape's top is the table's far edge.
    const y0 = -z1, y1 = -z0;
    path.moveTo(x0 + r, y0); path.lineTo(x1 - r, y0); path.quadraticCurveTo(x1, y0, x1, y0 + r); path.lineTo(x1, y1 - r); path.quadraticCurveTo(x1, y1, x1 - r, y1);
    path.lineTo(x0 + r, y1); path.quadraticCurveTo(x0, y1, x0, y1 - r); path.lineTo(x0, y0 + r); path.quadraticCurveTo(x0, y0, x0 + r, y0);
  };
  const outer = new Shape();
  rect(-FELT.hw - w + bs, FELT.hw + w - bs, FELT.z0 - w + bs, FELT.z1 + w - bs, 0.02, outer);
  const hole = new Shape();
  rect(-FELT.hw - bs, FELT.hw + bs, FELT.z0 - bs, FELT.z1 + bs, 0.004, hole);
  outer.holes.push(hole);
  const g = new ExtrudeGeometry(outer, { depth: RIM.h - 2 * bt + APRON_GAP, bevelEnabled: true, bevelThickness: bt, bevelSize: bs, bevelSegments: 4, curveSegments: 8 });
  g.rotateX(-Math.PI / 2);
  g.translate(0, bt - APRON_GAP, 0);
  return g;
}

const BACKDROP = "#120d0b";
const APRON_H = 0.034;
/** The apron's top lies this far under the felt, so that no two surfaces share a plane. The rim reaches down over it. */
const APRON_GAP = 0.004;

export function createStage(canvas: HTMLCanvasElement, p: Palette, weak: boolean): Stage {
  const renderer = new WebGLRenderer({ canvas, antialias: true, powerPreference: "high-performance" });
  renderer.setClearColor(BACKDROP, 1);
  renderer.toneMapping = NeutralToneMapping;
  renderer.toneMappingExposure = 1.12;
  renderer.shadowMap.enabled = true;
  renderer.shadowMap.autoUpdate = false;
  renderer.shadowMap.type = PCFShadowMap;
  const maxAniso = Math.min(8, renderer.capabilities.getMaxAnisotropy());

  const scene = new Scene();
  const camera = new PerspectiveCamera((VFOV * 180) / Math.PI, 1, 0.05, 6);
  const world = new Group();
  scene.add(world);
  const fog = new Fog(BACKDROP, 5, 50);
  scene.fog = fog;
  const env = lightBox(renderer);
  scene.environment = env.texture; scene.environmentIntensity = 0.55;

  const key = new DirectionalLight("#ffe6c8", 3);
  key.position.set(-0.62, 1.05, -0.2).multiplyScalar(1.3);
  key.castShadow = true;
  key.shadow.mapSize.set(weak ? 1024 : 2048, weak ? 1024 : 2048);
  Object.assign(key.shadow.camera, { left: -0.34, right: 0.34, top: 0.3, bottom: -0.3, near: 0.3, far: 3 });
  key.shadow.bias = -0.0003; key.shadow.normalBias = 0.0008;
  scene.add(key, key.target);
  scene.add(new HemisphereLight("#dce4ff", "#2c2428", 0.7), new AmbientLight("#ffffff", 0.12));

  // The first observation supplies the slot count before the first draw.
  const feltTex = new CanvasTexture();
  feltTex.colorSpace = SRGBColorSpace; feltTex.anisotropy = maxAniso;
  const felt = new Mesh(new PlaneGeometry(FELT.hw * 2, FELT.z1 - FELT.z0), new MeshLambertMaterial({ map: feltTex }));
  felt.rotation.x = -Math.PI / 2; felt.position.z = (FELT.z0 + FELT.z1) / 2; felt.receiveShadow = true;

  const woodTex = new CanvasTexture(woodCanvas(p));
  woodTex.colorSpace = SRGBColorSpace; woodTex.wrapS = woodTex.wrapT = RepeatWrapping; woodTex.repeat.set(1.45, 5.8); woodTex.anisotropy = maxAniso;
  const wood = new MeshStandardMaterial({ map: woodTex, roughness: 0.4 });
  const rimGeo = rimGeometry();
  const rim = new Mesh(rimGeo, wood); rim.receiveShadow = true;
  // A shallow wooden apron under the rim, and a warm dark floor with a pool of light and the table's soft shadow on it.
  const zc = (FELT.z0 + FELT.z1) / 2, apronGeo = apronGeometry();
  const apronMat = wood.clone(); apronMat.color.set("#9a8576");
  const apron = new Mesh(apronGeo, apronMat);
  const floorTex = new CanvasTexture(floorCanvas(BACKDROP)), shadowTex = new CanvasTexture(blobCanvas(false));
  floorTex.colorSpace = shadowTex.colorSpace = SRGBColorSpace;
  const floorGeo = new PlaneGeometry(3, 3).rotateX(-Math.PI / 2), shadowGeo = new PlaneGeometry(0.98, 0.84).rotateX(-Math.PI / 2);
  const floorMat = new MeshBasicMaterial({ map: floorTex, toneMapped: false });
  const shadowMat = new MeshBasicMaterial({ map: shadowTex, color: 0x000000, transparent: true, opacity: 0.85, depthWrite: false });
  const floor = new Mesh(floorGeo, floorMat), contact = new Mesh(shadowGeo, shadowMat);
  floor.position.set(0, -APRON_H - APRON_GAP - 0.001, zc); contact.position.set(0, -APRON_H - APRON_GAP, zc + 0.02);
  scene.add(felt, rim, apron, floor, contact);

  let nobles = 0;
  return {
    renderer, scene, camera, world, fog, maxAniso,
    setNobles(n) {
      if (n === nobles) return;
      nobles = n;
      feltTex.image = feltCanvas(p, n); feltTex.needsUpdate = true;
    },
    setShadowSize(px) {
      if (key.shadow.mapSize.x === px) return;
      key.shadow.mapSize.set(px, px); key.shadow.map?.dispose(); key.shadow.map = null;
      renderer.shadowMap.needsUpdate = true;
    },
    dispose() {
      // Losing the context first frees everything the GPU holds at once; disposing afterwards only drops the JS side.
      renderer.forceContextLoss();
      for (const o of [feltTex, woodTex, floorTex, shadowTex, env, rimGeo, apronGeo, floorGeo, shadowGeo, felt.geometry, felt.material, wood, apronMat, floorMat, shadowMat, key.shadow, key]) (o as { dispose(): void }).dispose();
      renderer.dispose();
    },
  };
}
