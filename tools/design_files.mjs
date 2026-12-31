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
