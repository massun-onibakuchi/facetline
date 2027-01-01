import { execFileSync } from "node:child_process";
import { readFileSync } from "node:fs";
import { createRequire } from "node:module";
import { dirname, relative, resolve, sep } from "node:path";
import { uiModules } from "./design_files.mjs";

// Use the compilers already installed for these workspaces, not regexes over source text.
const { parse } = createRequire(import.meta.resolve("../web/app/package.json"))("svelte/compiler");
const ts = createRequire(import.meta.resolve("../web/packages/client/package.json"))("typescript");

function reject(from, to, reason) {
  console.error(`${from} -> ${to}: ${reason}`);
  process.exitCode = 1;
}

// go list resolves build tags, rejects import cycles and excludes test-only dependencies.
const list = (format, ...args) => execFileSync("go", ["list", "-f", format, ...args], { encoding: "utf8" }).trim();
const root = list("{{.Path}}", "-m") + "/";
const domain = new Map([
  ["internal/scan", []],
  ["engine", ["internal/scan"]],
  ["server/internal/rating", []],
  ["server/internal/conduct", []],
  ["server/internal/standin", ["engine"]],
  ["server/internal/wire", ["engine", "internal/scan"]],
  ["server/internal/table", ["engine", "server/internal/wire"]],
]);
const infrastructure = /^(?:C|os|net|database|syscall|log)(?:\/|$)|^[^/]*\./;
const processes = ["arena", "web", "jobs", "house"];
const internal = root + "server/internal/";
for (const row of list('{{.ImportPath}}|{{join .Imports " "}}|{{join .Deps " "}}', "./...").split("\n")) {
  const [path, imports, deps] = row.split("|");
  const name = path.slice(root.length);
  const allowed = domain.get(name);
  if (allowed) {
    for (const dep of imports.split(" ")) {
      if (dep.startsWith(root) ? !allowed.includes(dep.slice(root.length)) : infrastructure.test(dep)) {
        reject(name, dep, "keep domain code independent of I/O and infrastructure");
      }
    }
  }
  if (processes.some(p => path === internal + p)) {
    for (const dep of deps.split(" ")) {
      if (processes.some(p => dep === internal + p)) reject(name, dep, "share a contract, not a process implementation");
    }
  }
}

function imports(file) {
  const text = readFileSync(file, "utf8");
  let scripts = [text];
  if (file.endsWith(".svelte")) {
    const { instance, module } = parse(text, { modern: true, filename: file });
    scripts = [instance, module].filter(Boolean).map(({ content }) => text.slice(content.start, content.end));
  }
  return scripts.flatMap(source => ts.preProcessFile(source, true, true).importedFiles.map(f => f.fileName));
}

// Treat each app feature and each workspace package as one unit, even if a
// dependency loop happens to pass through different files on the way back.
const lib = resolve("web/app/src/lib");
function unit(file) {
  const [project, part, dir, feature] = relative(resolve("web"), file).split(sep);
  if (project === "packages") return `@facetline/${part}`;
  if (project === "app") return dir === "lib" ? `lib/${feature}` : "app";
}

const edges = new Map();
for (const file of uiModules(process.cwd())) {
  const from = unit(file);
  if (!edges.has(from)) edges.set(from, new Set());
  for (const spec of imports(file)) {
    let to;
    if (spec.startsWith("@facetline/")) to = spec.split("/").slice(0, 2).join("/");
    else if (/^[#$]lib\//.test(spec)) to = unit(resolve(lib, spec.slice(5)));
    else if (spec.startsWith(".")) to = unit(resolve(dirname(file), spec));
    if (!to || to === from) continue;
    if (from.startsWith("@") && to !== "@facetline/client") reject(file, spec, "packages may only depend on the client");
    if (to.startsWith("@") && spec.startsWith(".")) reject(file, spec, "use the package's public exports");
    if (to === "app") reject(file, spec, "app routes compose libraries, not the reverse");
    edges.get(from).add(to);
  }
}

const done = new Set();
function visit(name, stack) {
  if (done.has(name)) return;
  const start = stack.indexOf(name);
  if (start !== -1) {
    console.error(`Web dependency cycle: ${[...stack.slice(start), name].join(" -> ")}`);
    process.exitCode = 1;
    return;
  }
  stack.push(name);
  for (const next of edges.get(name) ?? []) visit(next, stack);
  stack.pop();
  done.add(name);
}
for (const name of edges.keys()) visit(name, []);
