/**
 * One cursor for a chart, moved the same way by a mouse, a finger and the keyboard: hovering or dragging
 * puts it under the pointer, the arrow keys step it, Enter and a click open what it stands on.
 * A tap on a touch screen only selects; tapping the selected spot again opens it.
 */
export function scrub(options: {
	count: () => number;
	/** Which of the positions lies under the pointer. */
	at: (event: PointerEvent) => number;
	/** The position to start from when the chart gets the keyboard. */
	start: () => number;
	open?: (index: number) => void;
	/** How far PageUp and PageDown step. */
	page?: () => number;
}) {
	let index = $state<number | null>(null);
	let focused = $state(false);
	let touched = false;
	let was: number | null = null;

	const clamp = (i: number) => Math.max(0, Math.min(options.count() - 1, i));
	const move = (to: number) => { index = options.count() ? clamp(to) : null; };

	return {
		get index() { return index !== null && index < options.count() ? index : null; },
		get focused() { return focused; },
		clear() { index = null; touched = false; },
		events: {
			onpointermove(event: PointerEvent) { if (options.count()) move(options.at(event)); },
			onpointerdown(event: PointerEvent) {
				touched = event.pointerType !== "mouse";
				was = index;
				if (options.count()) move(options.at(event));
			},
			onpointerleave(event: PointerEvent) { if (event.pointerType === "mouse") index = null; },
			onclick(event: MouseEvent) {
				if (index === null) return;
				const touch = (event as PointerEvent).pointerType !== undefined && (event as PointerEvent).pointerType !== "mouse";
				if (!touch || (touched && was === index)) options.open?.(index);
			},
			onfocus() { focused = true; if (index === null) move(options.start()); },
			onblur() { focused = false; index = null; },
			onkeydown(event: KeyboardEvent) {
				const here = index ?? options.start(), big = options.page?.() ?? 10;
				const to = { ArrowLeft: here - 1, ArrowRight: here + 1, PageUp: here - big, PageDown: here + big, Home: 0, End: options.count() - 1 }[event.key];
				if (to !== undefined) { event.preventDefault(); move(to); }
				else if (event.key === "Escape") { index = null; }
				else if (event.key === "Enter" && index !== null && options.open) { event.preventDefault(); options.open(index); }
			},
		},
	};
}
