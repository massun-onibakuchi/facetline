declare module "virtual:contracts" {
  type Struct = { schema?: string; size: number; fields: { name: string; type: string; count?: number; json?: string | string[]; enum?: string; pad?: boolean }[] };
  const contracts: {
    /** The `examples` of the definitions of bot-protocol.schema.yaml, by definition name. */
    examples: Record<string, unknown[]>;
    /** bot-wire.layout.yaml. */
    wire: { wire: string; absent: number; enums: Record<string, Record<string, number>>; structs: Record<string, Struct> };
  };
  export default contracts;
}
