import { type Me, Problem, read } from "@facetline/client";

const HINT = "signed-in";

/** The person signed in, as far as this tab knows. */
export const account = $state<{ me: Me | null; known: boolean }>({ me: null, known: false });

/** Finds out who is signed in. Without a trace of an earlier sign-in it asks nobody. */
export async function identify(sure = false): Promise<Me | null> {
  if (sure) localStorage.setItem(HINT, "1");
  if (localStorage.getItem(HINT)) {
    try {
      account.me = await read(fetch, "/v1/me");
    } catch (problem) {
      if (!(problem instanceof Problem) || problem.status !== 401) throw problem;
      forget();
    }
  }
  account.known = true;
  return account.me;
}

export function forget(): void {
  localStorage.removeItem(HINT);
  account.me = null;
}

/** An address within this site, as a path, or the other one. Browsers read some paths as other sites. */
export function within(origin: string, to: string | null, otherwise: string): string {
  const url = to === null ? null : URL.parse(to, origin);
  return url?.origin === origin ? url.pathname + url.search + url.hash : otherwise;
}

/** Where to go to sign in and come back. */
export const signIn = (to: string): string => `/v1/auth/github?return_to=${encodeURIComponent(`/welcome?to=${encodeURIComponent(to)}`)}`;
