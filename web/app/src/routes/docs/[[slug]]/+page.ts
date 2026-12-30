import { error } from "@sveltejs/kit";
import { docs } from "#lib/docs/pages.ts";
import type { PageLoad } from "./$types";

export const load: PageLoad = async ({ params, parent }) => {
  const doc = docs.find((d) => d.slug === (params.slug ?? ""));
  if (!doc) error(404, "There is nothing here");
  const { lang } = await parent();
  return { slug: doc.slug, title: doc.title[lang], summary: doc.summary[lang], Page: (await doc.load[lang]()).default };
};
