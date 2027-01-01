import type { components, paths } from "./schema.d.ts";

type Method = "get" | "post" | "put" | "patch" | "delete";
type Operation<P extends keyof paths, M extends Method> = NonNullable<paths[P][M]>;
type Body<O> = O extends { requestBody: { content: { "application/json": infer B } } } ? B : never;
type Params<O> = O extends { parameters: { path: infer T } } ? T : never;
type Json<T> = T extends { content: { "application/json": infer B } } ? B : undefined;
type Ok<R> = R extends { 200: infer T } ? Json<T> : R extends { 201: infer T } ? Json<T> : R extends { 202: infer T } ? Json<T> : undefined;
type Answer<O> = O extends { responses: infer R } ? Ok<R> : never;
type Query<O> = O extends { parameters: { query?: infer Q } } ? Q : never;
type With<K extends string, T> = [T] extends [never] ? unknown : { [k in K]: T };
type MaybeQuery<T> = [T] extends [never] ? unknown : [T] extends [undefined] ? unknown : { query?: T };

/** The paths that can be read. */
export type Readable = { [P in keyof paths]: paths[P] extends { get: object } ? P : never }[keyof paths];
/** What reading a path answers. */
export type AnswerOf<P extends Readable> = Answer<Operation<P, "get">>;

/** An error the API explains: application/problem+json. */
export class Problem extends Error {
  readonly status: number;
  readonly code: string;
  /** Seconds after which it may work, if the server says so. */
  readonly retryAfter: number | null;
  constructor(status: number, code: string, detail: string, retryAfter: number | null) {
    super(detail);
    this.status = status; this.code = code; this.retryAfter = retryAfter;
  }
}

export type Fetch = (url: string, init?: RequestInit) => Promise<Response>;

function address(template: string, params: Record<string, unknown> = {}, query: Record<string, unknown> = {}): string {
  const path = template.replace(/\{(\w+)\}/g, (_, name: string) => encodeURIComponent(String(params[name])));
  const search = new URLSearchParams();
  for (const [name, value] of Object.entries(query)) {
    for (const one of Array.isArray(value) ? value : [value]) if (one !== undefined && one !== null && one !== "") search.append(name, String(one));
  }
  return search.size ? `${path}?${search}` : path;
}

async function answer(response: Response): Promise<unknown> {
  if (response.ok) return response.status === 204 || response.headers.get("content-length") === "0" ? undefined : JSON.parse((await response.text()) || "null");
  const problem = (await response.json().catch(() => null)) as Partial<components["schemas"]["Problem"]> | null;
  const code = typeof problem?.code === "string" ? problem.code : "unavailable";
  const detail = typeof problem?.detail === "string" ? problem.detail : response.statusText;
  const wait = Number(response.headers.get("retry-after"));
  throw new Problem(response.status, code, detail, Number.isFinite(wait) && wait > 0 ? wait : null);
}

/** Reads an operation of the API. Failures are thrown as a Problem. */
export async function read<P extends Readable>(
  fetch: Fetch, path: P,
  ...[options]: {} extends With<"params", Params<Operation<P, "get">>> & MaybeQuery<Query<Operation<P, "get">>>
    ? [options?: MaybeQuery<Query<Operation<P, "get">>> & { signal?: AbortSignal }]
    : [options: With<"params", Params<Operation<P, "get">>> & MaybeQuery<Query<Operation<P, "get">>> & { signal?: AbortSignal }]
): Promise<AnswerOf<P>> {
  const o = (options ?? {}) as { params?: Record<string, unknown>; query?: Record<string, unknown>; signal?: AbortSignal };
  return (await answer(await fetch(address(path, o.params, o.query), { signal: o.signal ?? null }))) as AnswerOf<P>;
}

type Changing = Exclude<Method, "get">;

/** Changes something as the person signed in. */
export async function send<M extends Changing, P extends { [K in keyof paths]: paths[K] extends { [m in M]: object } ? K : never }[keyof paths]>(
  method: M, path: P,
  options: With<"params", Params<Operation<P, M>>> & With<"body", Body<Operation<P, M>>>,
): Promise<Answer<Operation<P, M>>> {
  const o = options as { params?: Record<string, unknown>; body?: unknown };
  const headers: Record<string, string> = { "X-Facetline-CSRF": "1" };
  if (o.body !== undefined) headers["Content-Type"] = "application/json";
  const response = await fetch(address(path, o.params), { method: method.toUpperCase(), headers, body: o.body === undefined ? null : JSON.stringify(o.body) });
  return (await answer(response)) as Answer<Operation<P, M>>;
}
