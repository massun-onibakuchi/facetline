export type Changes = Record<string, string | readonly string[] | null | undefined>;

/**
 * The address of the page with some of its query changed. Empty values and values equal to the page's
 * default drop out, so that a link to the default view is the page's plain address.
 */
export function withQuery(url: { pathname: string; search: string }, changes: Changes, defaults: Record<string, string> = {}): string {
  const search = new URLSearchParams(url.search);
  for (const [name, value] of Object.entries(changes)) {
    search.delete(name);
    const all = value === null || value === undefined ? [] : typeof value === "string" ? [value] : value;
    for (const one of all) if (one !== "" && one !== defaults[name]) search.append(name, one);
  }
  const text = search.toString();
  return url.pathname + (text ? `?${text}` : "");
}

/**
 * Where a list stands: the cursors that led to the page, in order. The API's cursors only go forward,
 * so the way back is kept in the address, which also makes a page of a list something to share.
 */
export const trailOf = (url: URL): string[] => (url.searchParams.get("after") ?? "").split(".").filter(Boolean);
export const joinTrail = (trail: readonly string[]): string | null => (trail.length ? trail.join(".") : null);
