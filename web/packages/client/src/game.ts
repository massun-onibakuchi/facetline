// The values of the game protocol and the public API, by the names the web app uses for them.
// schema.d.ts is generated from api/openapi.yaml; nothing here adds to it.
import type { components } from "./schema.d.ts";

type Schemas = components["schemas"];

export type Observation = Schemas["Observation"];
export type Player = Schemas["Player"];
export type Reserved = Schemas["Reserved"];
export type GameEvent = Schemas["Event"];
export type Move = Schemas["Move"];
export type EliminationReason = Schemas["EliminationReason"];
export type Termination = Schemas["Termination"];
export type Result = Schemas["Result"];
export type Report = Schemas["Report"];

export type PublicPosition = Schemas["PublicPosition"];
export type Clocks = Schemas["Clocks"];
export type Step = Schemas["Step"];
export type LiveSnapshot = Schemas["LiveSnapshot"];
export type ReplayBundle = Schemas["ReplayBundle"];
export type GameReports = Schemas["GameReports"];
export type Catalog = Schemas["Catalog"];
export type CatalogCard = Catalog["cards"][number];
export type CatalogNoble = Catalog["nobles"][number];
