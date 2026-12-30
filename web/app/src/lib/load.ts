import { Problem } from "@facetline/client";
import { error } from "@sveltejs/kit";

/** Turns a failed read of a load function into the error page that fits it. */
export async function orFail<T>(reading: Promise<T>): Promise<T> {
  try {
    return await reading;
  } catch (problem) {
    if (problem instanceof Problem) error(problem.status === 400 || problem.status === 404 ? 404 : 503, problem.message);
    throw problem;
  }
}
