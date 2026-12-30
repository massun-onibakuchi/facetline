/** Colors of chart lines, in the order they are given out. A line's shape has the same number. */
export const SERIES = ["one", "two", "three", "four", "five", "six", "seven", "eight"].map((name) => `var(--color-series-${name})`);

/** The shapes that tell chart lines apart without their colors: circle, square, triangle, diamond, triangle down, plus, cross, star. */
export function markerPath(shape: number, r: number): string {
	switch (shape % SERIES.length) {
		case 1: return `M${-r} ${-r}H${r}V${r}H${-r}Z`;
		case 2: return `M0 ${-r * 1.2}L${r * 1.15} ${r * 0.8}H${-r * 1.15}Z`;
		case 3: return `M0 ${-r * 1.3}L${r * 1.3} 0L0 ${r * 1.3}L${-r * 1.3} 0Z`;
		case 4: return `M0 ${r * 1.2}L${r * 1.15} ${-r * 0.8}H${-r * 1.15}Z`;
		case 5: return cross(r, 0);
		case 6: return cross(r, Math.PI / 4);
		case 7: return ring(10, (i) => (i % 2 ? r * 0.55 : r * 1.35));
		default: return `M${-r} 0a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0Z`;
	}
}

const ring = (n: number, radius: (i: number) => number, turn = -Math.PI / 2): string =>
	`M${Array.from({ length: n }, (_, i) => { const a = turn + (i * 2 * Math.PI) / n; return `${(Math.cos(a) * radius(i)).toFixed(2)} ${(Math.sin(a) * radius(i)).toFixed(2)}`; }).join("L")}Z`;

function cross(r: number, turn: number): string {
	const a = r * 1.25, b = r * 0.45, c = Math.cos(turn), s = Math.sin(turn);
	const corners = [[-b, -a], [b, -a], [b, -b], [a, -b], [a, b], [b, b], [b, a], [-b, a], [-b, b], [-a, b], [-a, -b], [-b, -b]];
	return `M${corners.map(([x, y]) => `${(x! * c - y! * s).toFixed(2)} ${(x! * s + y! * c).toFixed(2)}`).join("L")}Z`;
}
