import { readdirSync } from "node:fs";
import { join } from "node:path";

export function* uiFiles(root) {
  const packages = readdirSync(join(root, "web/packages"), { withFileTypes: true })
    .filter(entry => entry.isDirectory()).map(entry => "packages/" + entry.name);
  for (const project of ["app", ...packages]) {
    const dir = `web/${project}/src`;
    for (const file of readdirSync(join(root, dir), { recursive: true, withFileTypes: true })) {
      if (file.isFile() && /\.(svelte|css|ts|js|html)$/.test(file.name)) {
        yield join(file.parentPath, file.name);
      }
    }
  }
}

// Dependency checks inspect production modules, not styles, declarations or tests.
export function* uiModules(root) {
  for (const file of uiFiles(root)) {
    if (/\.(ts|js|svelte)$/.test(file) && !/\.(test|d)\.ts$/.test(file)) yield file;
  }
}
