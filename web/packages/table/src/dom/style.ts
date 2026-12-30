/** Styles of the semantic board. Colours come from the page's custom properties, with the design's values as defaults. */
export const CSS = `
.fl-root{position:relative;width:100%;height:100%;overflow:hidden;container-type:size;background:transparent}
.fl-board{position:absolute;inset:0;margin:0;font:600 clamp(9px,2.2cqmin,15px)/1.3 Inter,"Hiragino Sans","Noto Sans JP",system-ui,sans-serif;color:var(--color-text,#FAFAFB)}
.fl-board:not([data-visual]) {clip-path:inset(50%);width:1px;height:1px;overflow:hidden;white-space:nowrap;inset:auto}
.fl-board ul{list-style:none;margin:0;padding:0}
.fl-board button{font:inherit;color:inherit;border:0;padding:0;margin:0;background:none;cursor:pointer;text-align:inherit}
.fl-board button:focus-visible{outline:2px solid var(--color-focus,#94DAFF);outline-offset:2px}
.fl-board[data-visual]{display:grid;place-content:center;background:var(--color-background,#0B0C0E)}
.fl-board[data-visual] .fl-table{width:min(100cqw,100cqh * 1.3);aspect-ratio:1.3;box-sizing:border-box;border:max(6px,1.8cqmin) solid var(--color-table-wood,#75442B);border-radius:1.2cqmin;background:var(--color-table-felt,#242226);padding:2cqmin;display:grid;grid-template-columns:repeat(5,1fr);grid-template-rows:auto repeat(3,1fr) auto;gap:1.6cqmin;box-shadow:inset 0 0 3cqmin rgba(0,0,0,.5)}
.fl-board[data-visual] .fl-players{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
.fl-summary{margin:0}
.fl-board[data-visual] .fl-summary{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
.fl-nobles{grid-column:2/6;grid-row:1;display:flex;gap:1.6cqmin;justify-content:center}
.fl-market{grid-column:2/6;grid-row:2/5;display:grid;grid-template-columns:repeat(4,1fr);grid-template-rows:repeat(3,1fr);gap:1.6cqmin}
.fl-decks{grid-column:1;grid-row:2/5;display:grid;grid-template-rows:repeat(3,1fr);gap:1.6cqmin}
.fl-bank{grid-column:1/6;grid-row:5;display:flex;justify-content:space-around}
.fl-tile{position:relative;display:block;width:100%;aspect-ratio:88/63;border-radius:4% / 6%;overflow:hidden;background:var(--color-table-ivory,#F5E8D4);box-shadow:0 .3cqmin .8cqmin rgba(0,0,0,.55)}
.fl-tile canvas{display:block;width:100%;height:100%}
.fl-tile.fl-empty{background:rgba(0,0,0,.22);box-shadow:inset 0 0 0 2px rgba(245,232,212,.13)}
.fl-noble .fl-tile{width:min(11cqmin,100%);aspect-ratio:1}
.fl-noble{width:11cqmin}
.fl-count{position:absolute;right:4%;bottom:6%;min-width:2.2em;padding:.1em .4em;border-radius:.5em;background:var(--color-table-ivory,#F5E8D4);color:var(--color-table-ink,#241D19);text-align:center;font-weight:800}
.fl-changed .fl-tile,.fl-changed.fl-stack .fl-coin{outline:max(2px,.4cqmin) solid var(--color-primary,#FF484D);outline-offset:1px}
.fl-stack{display:flex;flex-direction:column;align-items:center;gap:.5cqmin;width:12cqmin}
.fl-coin{display:flex;align-items:center;justify-content:center;gap:.4cqmin;width:11cqmin;height:8.4cqmin;border-radius:4.2cqmin;border:.5cqmin solid var(--color-table-ink,#241D19);box-shadow:0 .3cqmin .8cqmin rgba(0,0,0,.55)}
.fl-coin svg{width:4cqmin;height:4cqmin;flex:none}
.fl-coin b{font-weight:800;font-size:4.2cqmin;min-width:1.2ch;text-align:center}
.fl-plate{display:inline-block;padding:.05em .5em;border-radius:.5em;background:var(--color-table-ivory,#F5E8D4);color:var(--color-table-ink,#241D19);font-weight:800}
`;
