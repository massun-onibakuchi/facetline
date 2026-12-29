<script lang="ts">
	import { words } from "#lib/text.ts";
	import { wire } from "./contracts.ts";

	/** The binary layout of bot-wire.layout.yaml as tables: every offset is computed from the contract. */
	const text = words(
		{ offset: "Offset", size: "Bytes", field: "Field", type: "Type", json: "Carries", padding: "padding", total: "Size", codes: "Codes", name: "Name", value: "Value", structs: "Structs", enums: "Enumerations", count: "×", endian: "little-endian; null and absent are" },
		{ offset: "オフセット", size: "バイト", field: "フィールド", type: "型", json: "対応する値", padding: "詰め物", total: "大きさ", codes: "コード", name: "名前", value: "値", structs: "構造体", enums: "列挙", count: "×", endian: "リトルエンディアン。null と欠けた値は" },
	);
	const widths: Record<string, number> = { u8: 1, i8: 1, u16: 2, i16: 2, u32: 4, i32: 4, u64: 8 };
	const order = ["Header", "Position", "Observation", "Player", "Event", "Move", "Verdict"];
	const structs = order.flatMap((name) => {
		const def = wire.structs[name];
		if (!def) return [];
		let offset = 0;
		const rows = def.fields.map((f) => {
			const unit = widths[f.type] ?? wire.structs[f.type]?.size ?? 0;
			const size = unit * (f.count ?? 1);
			const row = { offset, size, name: f.name, type: f.count ? `${f.type} × ${f.count}` : f.type, json: Array.isArray(f.json) ? f.json.join(", ") : (f.json ?? ""), pad: !!f.pad };
			offset += size;
			return row;
		});
		return [{ name, size: def.size, schema: def.schema, rows }];
	});
</script>

<div class="wire">
	{#each structs as s (s.name)}
		<div class="struct">
			<h4>{s.name} <span class="caption">{text.now.total} {s.size}</span></h4>
			<div class="scroll">
				<table class="table">
					<thead><tr><th class="num">{text.now.offset}</th><th class="num">{text.now.size}</th><th>{text.now.field}</th><th>{text.now.type}</th><th>{text.now.json}</th></tr></thead>
					<tbody>
						{#each s.rows as r (r.offset + r.name)}
							<tr class={[r.pad && "pad"]}>
								<td class="num">{r.offset}</td>
								<td class="num">{r.size}</td>
								<td><code>{r.name}</code></td>
								<td><code>{r.type}</code></td>
								<td>{r.pad ? text.now.padding : r.json}</td>
							</tr>
						{/each}
					</tbody>
				</table>
			</div>
		</div>
	{/each}
	<h4>{text.now.enums}</h4>
	<div class="enums">
		{#each Object.entries(wire.enums) as [name, values] (name)}
			<div class="enum">
				<strong><code>{name}</code></strong>
				<p>{#each Object.entries(values) as [key, code] (key)}<span class="pair"><code>{key}</code> = {code}</span>{/each}</p>
			</div>
		{/each}
	</div>
	<p class="caption">{wire.wire} · {text.now.endian} {wire.absent}</p>
</div>

<style>
	.wire { display: grid; gap: 16px; min-width: 0 }
	.struct { display: grid; gap: 6px }
	h4 { font: var(--font-label) }
	h4 .caption { margin-left: 8px }
	.pad { color: var(--color-muted) }
	.enums { display: grid; gap: 12px; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)) }
	.enum p { display: flex; flex-wrap: wrap; gap: 4px 12px; margin-top: 4px; color: var(--color-secondary) }
	.pair { white-space: nowrap }
	:global(.wire .table td) { padding-block: 4px !important; height: 32px !important }
</style>
