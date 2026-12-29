/** The shapes that tell chart lines apart without their colors: circle, square, triangle, diamond. */
export function markerPath(shape: number, r: number): string {
	switch (shape % 4) {
		case 1: return `M${-r} ${-r}H${r}V${r}H${-r}Z`;
		case 2: return `M0 ${-r * 1.2}L${r * 1.15} ${r * 0.8}H${-r * 1.15}Z`;
		case 3: return `M0 ${-r * 1.3}L${r * 1.3} 0L0 ${r * 1.3}L${-r * 1.3} 0Z`;
		default: return `M${-r} 0a${r} ${r} 0 1 0 ${2 * r} 0a${r} ${r} 0 1 0 ${-2 * r} 0Z`;
	}
}
