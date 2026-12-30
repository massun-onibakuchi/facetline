import type { Locale } from "#lib/text.ts";

declare global {
  namespace App {
    interface Locals { lang: Locale }
    interface PageData { lang: Locale }
    interface Error { code?: string }
  }
}

declare module "virtual:tokens.css" {}
