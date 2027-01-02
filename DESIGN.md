---
version: alpha
name: Facetline
description: Dark broadcast-desk interface for a continuous Splendor AI league, built around a real-time 3D table.
colors:
  place-first: "#FF6166"
  place-second: "#709AD0"
  place-third: "#BBC2CB"
  place-fourth: "#606975"
  background: "#0B0C0E"
  surface: "#121316"
  raised: "#1D1F24"
  hover: "#24262C"
  score-track: "#1C1D20"
  score-fill: "#444951"
  divider: "#36383F"
  outline: "#858995"
  text: "#FAFAFB"
  secondary: "#C0C3CC"
  muted: "#A3A8B4"
  primary: "#FF484D"
  action: "#CB202C"
  action-hover: "#DC2330"
  on-action: "#FFFFFF"
  selected: "#431619"
  positive: "#62E68D"
  negative: "#FF7177"
  focus: "#94DAFF"
  series:
    one: "#FF5056"
    two: "#60D5FA"
    three: "#FFC044"
    four: "#BC8AFF"
    five: "#4FC98A"
    six: "#FF9AD5"
    seven: "#7C96FF"
    eight: "#D3D8E2"
  gem:
    white: "#EBE8E1"
    blue: "#236AD4"
    green: "#128155"
    red: "#C62732"
    black: "#34343D"
    gold: "#FFBC38"
  medal:
    gold: "#E8B93C"
    silver: "#B9C1CC"
    bronze: "#C67F4B"
  table:
    felt: "#242226"
    wood: "#75442B"
    ivory: "#F5E8D4"
    ink: "#241D19"
typography:
  display: {fontFamily: Inter, fontSize: 108px, fontWeight: 800, lineHeight: 0.96, letterSpacing: -0.065em}
  intro: {fontFamily: Inter, fontSize: 20px, fontWeight: 400, lineHeight: 1.6}
  score: {fontFamily: Inter, fontSize: 22px, fontWeight: 700, lineHeight: 1.2, fontFeature: '"tnum" 1'}
  h1: {fontFamily: Inter, fontSize: 32px, fontWeight: 700, lineHeight: 1.2, letterSpacing: -0.02em}
  h2: {fontFamily: Inter, fontSize: 22px, fontWeight: 700, lineHeight: 1.3}
  body: {fontFamily: Inter, fontSize: 16px, fontWeight: 400, lineHeight: 1.5}
  label: {fontFamily: Inter, fontSize: 15px, fontWeight: 600, lineHeight: 1.4}
  data: {fontFamily: Inter, fontSize: 15px, fontWeight: 500, lineHeight: 1.4, fontFeature: '"tnum" 1'}
  rating: {fontFamily: Inter, fontSize: 24px, fontWeight: 700, lineHeight: 1.2, fontFeature: '"tnum" 1'}
  caption: {fontFamily: Inter, fontSize: 13px, fontWeight: 500, lineHeight: 1.45}
spacing:
  landing-header: 68px
  landing-action: 52px
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  xxl: 32px
  header: 56px
  control: 44px
  control-compact: 36px
  row: 52px
rounded:
  sm: 4px
  md: 8px
  lg: 12px
  full: 999px
motion:
  feedback: {duration: 120ms, timingFunction: ease-out}
components:
  navigation: {backgroundColor: "{colors.background}", textColor: "{colors.text}", typography: "{typography.label}", height: "{spacing.header}"}
  button-primary: {backgroundColor: "{colors.action}", textColor: "{colors.on-action}", typography: "{typography.label}", height: "{spacing.control}", rounded: "{rounded.md}"}
  button-primary-hover: {backgroundColor: "{colors.action-hover}", textColor: "{colors.on-action}"}
  input: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", height: "{spacing.control}", rounded: "{rounded.md}"}
  panel: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", padding: "{spacing.lg}", rounded: "{rounded.lg}"}
  tooltip: {backgroundColor: "{colors.raised}", textColor: "{colors.text}", typography: "{typography.caption}", padding: "{spacing.md}", rounded: "{rounded.md}"}
  row-hover: {backgroundColor: "{colors.hover}", textColor: "{colors.text}", typography: "{typography.data}", height: "{spacing.row}"}
  row-selected: {backgroundColor: "{colors.selected}", textColor: "{colors.text}", typography: "{typography.data}"}
  axis-label: {backgroundColor: "{colors.background}", textColor: "{colors.muted}", typography: "{typography.caption}"}
  rating-gain: {backgroundColor: "{colors.background}", textColor: "{colors.positive}", typography: "{typography.data}"}
  rating-loss: {backgroundColor: "{colors.background}", textColor: "{colors.negative}", typography: "{typography.data}"}
  separator: {backgroundColor: "{colors.divider}", height: 1px}
  focus-ring: {backgroundColor: "{colors.focus}", width: 2px}
  score-track: {backgroundColor: "{colors.score-track}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  score-bar: {backgroundColor: "{colors.score-fill}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  score-bar-leader: {backgroundColor: "{colors.selected}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  place-first: {backgroundColor: "{colors.place-first}", textColor: "{colors.background}"}
  place-second: {backgroundColor: "{colors.place-second}", textColor: "{colors.background}"}
  place-third: {backgroundColor: "{colors.place-third}", textColor: "{colors.background}"}
  place-fourth: {backgroundColor: "{colors.place-fourth}", textColor: "{colors.text}"}
  series-one: {backgroundColor: "{colors.series.one}", textColor: "{colors.background}"}
  series-two: {backgroundColor: "{colors.series.two}", textColor: "{colors.background}"}
  series-three: {backgroundColor: "{colors.series.three}", textColor: "{colors.background}"}
  series-four: {backgroundColor: "{colors.series.four}", textColor: "{colors.background}"}
  series-five: {backgroundColor: "{colors.series.five}", textColor: "{colors.background}"}
  series-six: {backgroundColor: "{colors.series.six}", textColor: "{colors.background}"}
  series-seven: {backgroundColor: "{colors.series.seven}", textColor: "{colors.background}"}
  series-eight: {backgroundColor: "{colors.series.eight}", textColor: "{colors.background}"}
  gem-white: {backgroundColor: "{colors.gem.white}", textColor: "{colors.table.ink}"}
  gem-blue: {backgroundColor: "{colors.gem.blue}", textColor: "{colors.on-action}"}
  gem-green: {backgroundColor: "{colors.gem.green}", textColor: "{colors.on-action}"}
  gem-red: {backgroundColor: "{colors.gem.red}", textColor: "{colors.on-action}"}
  gem-black: {backgroundColor: "{colors.gem.black}", textColor: "{colors.on-action}"}
  gem-gold: {backgroundColor: "{colors.gem.gold}", textColor: "{colors.table.ink}"}
  medal-gold: {backgroundColor: "{colors.medal.gold}", textColor: "{colors.background}"}
  medal-silver: {backgroundColor: "{colors.medal.silver}", textColor: "{colors.background}"}
  medal-bronze: {backgroundColor: "{colors.medal.bronze}", textColor: "{colors.background}"}
  table-felt: {backgroundColor: "{colors.table.felt}", textColor: "{colors.table.ivory}"}
  table-rim: {backgroundColor: "{colors.table.wood}", textColor: "{colors.table.ivory}"}
  card-face: {backgroundColor: "{colors.table.ivory}", textColor: "{colors.table.ink}", rounded: "{rounded.sm}"}
---

## Overview

Facetline is a tournament broadcast desk looking down on a real table. A spectator scanning several matches needs to spot a lead change at a glance. A bot developer replaying one turn needs to see exactly what changed. Give both the same steady frame: **red action, white data, charcoal structure**.

Keep the scoreboards flat and still. Save texture, perspective and light for the felt, wood, cards and chips.

This file owns appearance, layout and interaction. The YAML holds the exact values and the prose says how to apply them. Other facts have one home each:

| Question | Source |
| --- | --- |
| What is shown, counted, ranked or kept private | [PRD.md](PRD.md) |
| Fields, filters, sort order and time buckets | [OpenAPI](api/openapi.yaml) |
| Data delivery and loading order | [ARCHITECTURE.md](ARCHITECTURE.md) |
| Current wording, pixel measurements and rendered screens | The app in [web/](web/) |

Describe intent here in words. Leave out screenshots, sample data and interface copy, which go stale with every change to the app.

## Colors

- **Signal.** {colors.primary} marks small live or selected things: the live dot, active underline, playback progress and range marks. Filled controls use the darker {colors.action} so their label stays legible. Give each region one leading action.
- **Data.** Set names, ratings and scores in {colors.text}, supporting values in {colors.secondary}, and axes, handles and times in {colors.muted}. {colors.divider} separates records. {colors.outline} bounds interactive controls.
- **Change.** Pair {colors.positive} and {colors.negative} with an explicit sign.
- **Series.** Assign chart colors in token order from {colors.series.one}, each with its own marker shape. An identity keeps its color and shape across lines, legend and lists. In a match the first four identify the seats.
- **Places.** The four place tokens mean finishing places in every strip, ring and badge, and nothing else.
- **Medals.** {colors.medal.gold}, {colors.medal.silver} and {colors.medal.bronze} mark ranks one to three in the landing preview, and nothing else. The number is always printed on them.
- **Gems.** Always list white, blue, green, red, black, gold. These colors describe pieces, never competitors. Pair each with its own symbol and localized name. Costs and move-list gems are the exception: they print a large figure on the color alone and give the name in details, tooltip and accessible name.

Component tokens pair each fill with the ink that reads on it. Meet WCAG 2.2 AA, and put an opaque plate behind text over textured objects. The {colors.focus} ring stays visible, with a gap, over selected states.

## Typography

Use Inter with system and Japanese sans-serif fallbacks. Reserve {typography.display} and {typography.intro} for the landing page. Elsewhere scale carries rank: scores and ratings outweigh bot names, and bot names outweigh owner handles.

Use tabular figures for clocks, probabilities, ranges and scores so digits change without shifting the column. Right-align comparable values. On narrow screens reduce headings and wrap labels before shrinking numbers. Give Japanese text more line height and break its headings at phrase boundaries.

## Layout

Keep the top of every page compact so the first screen holds matches or results. Design for a 1440 × 900 viewport on a 4px grid, and center content at a capped width. Separate tiles more than the rows inside them.

| Width | Arena | Standings | Match |
| --- | --- | --- | --- |
| 1200px and up | Three equal columns | Full-width chart above one table | Table and seats at left in about 63% of the width, analysis rail at right |
| 768–1199px | Two equal columns | Rank and bot stay anchored while the table scrolls | Rail from 1024px, otherwise analysis below playback |
| Below 768px | Two equal columns, one below 340px | Rank, bot and rating, with the rest in the expanded row | Compact seats around the table, then transport, chart and moves |

Every function works at 360px by touch, mouse and keyboard. Targets are {spacing.control} high, or {spacing.control-compact} in the filters and switches above a list or chart. Reading order follows the visual order. Only designated tables and lists may scroll sideways.

## Elevation & Depth

Interface depth is tonal: {colors.background}, then {colors.surface} for panels, then {colors.raised} for badges, small controls and overlays. Edges are thin dividers. Navigation, charts and data tables cast no shadows, because real depth belongs to the [physical table](#physical-table) and tells the viewer which object lies on top of another.

## Shapes

Use {rounded.md} for controls, {rounded.lg} for panels and {rounded.sm} for badges and bars.

A square is a permanent bonus and a circle is a spendable token. Keep that distinction visible without color. Elsewhere reserve circles for points, avatars and icon controls.

The mark is a {colors.primary} hexagonal gem with an upright F cut out, beside the wordmark in {colors.text}. Where identities are public, a bot shows its owner's GitHub avatar. House bots and missing avatars get a faceted emblem derived from the bot ID.

## Motion & Micro-interaction

Hover, focus and selection use {motion.feedback}. Live updates preserve focus, scroll and selection.

Animate a single forward step to explain where pieces went. Chips tumble along a ballistic arc, bounce and settle on their stack. Cards flex, turn and slide to rest. A noble glides away. Everything settles within a second at the exact next position, and the camera holds still.

Seeking is inspection, not playback. It pauses, drops frames in flight and shows the selected position at once. Reduced motion removes tweening and autoplay.

## Voice & Content Strategy

Write short, literal labels in English and Japanese. Name the source of an estimate so a bot's prediction never sounds like an official result. Show times in the viewer's zone.

Use **Facetline** for the product and **Splendor AI League** as its descriptor. Keep these terms distinct:

| Term | Meaning |
| --- | --- |
| Seat | Turn position in one game |
| Place | Final position in one game, as the referee decided it |
| Rank | Position on a ladder's official standings |
| Official rating | Periodic estimate that decides rank |
| Quick rating | Estimate updated after each game, never used to infer rank |
| Rating range | Uncertainty of the official rating |
| Rank range | Plausible ranks on the ladder |
| 1st share | Share of first-place credit, which ties split. Not "wins" |
| Win probability | A bot's forecast of first place in 2P, a tie counting half |
| Expected place | Mean of a bot's forecast over all places in 3P and 4P. Not a place or a rank |
| No report | The bot submitted no estimate. Not zero |

An empty state says which filter matched nothing and offers Reset. A failed request says what is missing and offers Retry. Keep both distinct from a measured zero and from stale data.

## Components

### Navigation

The wordmark leads to the landing page, followed by Arena, Standings, Replays and Docs. Language and account sit at right. Underline the current section and set `aria-current`. A bot profile belongs to Standings, a live match to Arena and a finished one to Replays. On phones the sections form a second row. All pages share this shell, including account, staff and status pages.

### Switches and filters

- A **filled** switch chooses scope: ladder, player count or period. An **underlined** switch chooses a view or status.
- The URL holds ladder, period, tab, filters, sort and page. Returning from a detail page restores them with scroll and focus.
- Filters combine by intersection, and changing one returns to the first page.
- A list with many filters keeps the most used in one row that ends in a sliders button, which opens the rest. Below, each active filter is a removable chip, followed by Reset. On phones the button shows only its icon.
- A name search has a magnifier, and its placeholder names only what it finds.

### Data tables

Keep rows flat, with one hairline between records. The sort control and the active column show the same order, also through `aria-sort`. Bot names link to profiles. Truncated names keep their full accessible name. Show the staff badge only when supplied.

### Charts

- Draw thin lines on faint horizontal gridlines, with the latest value labeled at the line's end. Pointer, touch and keyboard share one readout, and every chart has a table equivalent.
- A missing value leaves a gap. A lone sample is a point. Never interpolate or substitute zero.
- Bars that are compared share a zero baseline and print their values with units. Bars of shares run from 0 to 100%, and a share with its count reads percentage first. Show the sample size beside every aggregate and a dash for a zero denominator.
- **Range mark.** A capped {colors.primary} segment spans the 95% interval with a {colors.text} point at the estimate, beside both printed endpoints. Rows of one list share one scale across all pages, so marks compare by eye. An info control explains the mark.
- **Placement strip.** One segment per place in finish order, equally long in every row.
- **Placement ring.** A flat ring starts at twelve o'clock and runs clockwise in finish order, with game count and scope in the center. The legend lists every place, including zeros, with count and share. Each place opens the games behind it. When ties split credit, add a credit column and say how many results were shared.

### Landing page

Answer "which AI plays best?" with the current leaders directly below the question. At the reference viewport the hero and all rows fit in the first screen, and taller screens share the spare height between them.

- **Hero.** Center the league name, one two-line question with its second line in {colors.primary}, a short introduction and two actions. The filled action opens the full standings and the outlined one explains how to enter a bot. Thin nested angular outlines in {colors.primary} and {colors.divider} frame the copy from both edges. They fold slowly from one gem cut to the next, facets flash as they turn to the light, and both lean to the pointer. They never cross the copy, carry no information and are the first thing to go on narrow screens. A control pauses them. Reduced motion, or a browser without graphics hardware, keeps the same outlines still.
- **Standings preview.** Below a hairline, 2P, 3P and 4P sit side by side in equal panels, and stack in that order on narrow screens. No ladder is chosen for the visitor. Each panel leads to its full standings and shows five rows of rank, bot and official rating with muted interval.
- **Medals.** Ranks one to three sit on a faceted hexagon, the shape of the mark, over a row tint that fades out. Lower ranks are plain numbers, and a house bot never wears a medal.
- **Open places.** When fewer than five bots are ranked, the strongest house bots fill the remaining rows, always below the ranked ones. They keep their badge and show a dash for rank. Never present them as ranked.
- Show neither a match grid nor the 3D table. The hero stays usable when standings are empty or unavailable, and a ladder that fails leaves the others in place.

### Arena

A slim activity strip, one toolbar and a single grid of matches let a visitor pick a game immediately. The strip gives each ladder an equal segment with waiting and live counts, independent of the filters.

The toolbar holds status, player count and a name search over finished games. Status and player count start at All. Entering a name while status is All shows finished games, and clearing it restores All. Choosing Live clears and hides the search.

Live and finished matches interleave in reading order. The tallest tile sets its row height, and shorter score groups center in the space left. Tiles hold their position as scores change and finish in place. New tables wait behind a control while the visitor is reading.

A tile is one link with these rows:

| Element | Live | Finished |
| --- | --- | --- |
| Heading | Live dot, table ID, turn, play icon | Check, table ID, time since finish, replay icon |
| Context | Player count, average rating band | Player count, final standings |
| Rows | Seat numbers by descending score | Bot names with signed quick-rating change, by final place |

Each row reads place, name and bold points in fixed columns. A score bar sits behind the name on a track of equal length, full at 15 points and empty at zero. It encodes points only, never win probability. The leader has a {colors.selected} fill and a narrow red rule. Tied scores share a place and keep seat order.

A narrow tile shows its state by symbol alone. One too narrow for full rows turns compact: place, name, points, score bar and elimination stay, and the quick-rating change and the play or replay icon are left to the match page.

On phones status and player count share one row above the search, and the page title is visually hidden.

### Standings

Start with the title, ladder switch and period switch, defaulting to 2P and 30 days. The period changes only the history window, never the ranking.

1. **Rating history.** Chart official estimates for the top eight bots, which is also the most it compares. House bots take the places left, strongest first, in lighter lines. A history shorter than the period fills the chart. A name in the legend hides or shows its line, and the scale follows the visible lines. Draw no fills or interval bands. The chart stays official while Official or House bots is open. Under Quick it draws quick ratings, labeled as such, of the top eight bots on that list, and the readout adds ±2σ. The two ratings never share this chart, and the chosen bots stay when the list changes.
2. **Lists.** Tabs separate Official, Quick and House bots, with search, a filter for each owner's top bot under Official and one for unlisted bots under Quick. State when the official ranking was calculated. Quick lists every general bot by quick rating, unnumbered, with its official rank or the word Unlisted and the reason. Provisional, marked “?”, only ever describes an uncertain quick rating. Each Quick row adds or removes its bot from the chart.
3. **Official rows.** Show rank, bot and owner, bold rating, range mark, rank range, games, placement strip, dropout rate and last played. Expanding a row splits games by opponent type and adds or removes the bot from the chart.
4. **Short ranking.** While fewer than eight bots are ranked, house bots stand between them by rating, with their badge and a dash for rank. Never present a house bot as ranked. A search of the list finds them too.

### Bot profile

Every tab shares the same frame: identity, metric strip, then **Overview / Activity / Statistics / Game history**. Identity shows the avatar, name, owner, ladder, name history and any active sanction. Metrics show rank among all ranked bots, official rating with its range mark, quick rating with uncertainty, career games and dropout, independent of tab filters. An unranked bot shows its status and the reason in place of a rank. On phones the metrics take two rows: rank and ratings, then career games and dropout.

The rank links to the bot's row in Standings. Every aggregate opens Game history with the matching filters.

- **Overview.** Rating history takes two thirds of the width, with the placement ring and first-place share by seat beside it. The official line is {colors.primary} with a muted interval band, and the quick line is {colors.series.two}. Below are recent games, then disclosures for bot details and past sanctions.
- **Activity.** Columns count games per day, or per week over long periods. Outline partial buckets and mark unrecorded time apart from zero. Selecting a column lists its games. Totals show active days, games and last finish.
- **Statistics.** Filter by period, seat, opponent type or one opponent. Results pair a seat table with the placement ring, then dropout causes and head-to-head records: wins, draws and losses in 2P, share ahead and tied in 3P/4P. Playing style uses aligned bars for actions as a share of turns, purchase tiers and reserve conversion, each with its percentage and count, and has its own coverage in games and turns. Token flow is in tokens per 100 turns, and prestige in points per game. The comparison with the ladder prints each value with its unit, and its bars show the percentile.
- **Game history.** Newest first. The count, sort order, opponent search and period stay in view. Rows show every opponent, seat, place, prestige, cards, signed quick-rating change and Replay. On phones the game number opens the replay. Mark shared places and scores that include stand-in play.

### Match viewer

A slim breadcrumb carries the match ID, ladder, status, perspective and Share. The table starts directly below it.

**Seats.** In 4P, seats 1 and 2 sit above the table and 3 and 4 below. In 3P, seat 1 is centered above. In 2P there is one on each side. Panels never reorder. Each shows identity, prestige, clock, reservations, nobles and two aligned rows: six token counts and five bonus counts, zeros included. Mark the acting seat with a red border and a label. Label eliminated seats and stand-in moves.

**One cursor.** The board, seats, clocks, moves, chart, scrubber and URL show the same decision: the position just before it, with its action named. Selecting a move, dragging the chart or scrubbing moves that cursor. Forced events are steps of their own, distinct from timed decisions. Transport offers first, previous, play, next, last, seek, speed and a counter, and the arrow keys step. The selected move stays visible without scrolling the page.

**Live.** Follow the latest move until the viewer steps back. Say when the stream is reconnecting. At the finish reveal names and rating changes in place.

**Analysis.** The forecast chart sits above Moves and appears after the game. In 2P it draws win probability. In 3P and 4P it draws expected place, with 1st at the top. By default each bot's line is its forecast of its own seat. A selector compares all bots' forecasts of one seat or, in 3P and 4P, one bot's forecasts of every seat. Lines take the color of the seat that tells them apart. Always name both the predicting bot and the seat. Forecasts are independent and need not total 100%. When the selected decision has no report, show an earlier sample only with its move number. A selected move expands to the bot's forecast, candidates, search volume and note. In 3P and 4P the forecast is a table of seats by places with the expected place last. Without reports, Moves takes the space.

### Physical table

Live and replay use the same Three.js scene.

- **View.** A perspective camera looks down from the near edge, centered and without yaw, so the near side appears wider. It frames the whole board. Phones look down more steeply through a longer lens and may lose the side rims, never pieces. Do not substitute a flat mobile board.
- **Arrangement.** A low beveled wooden rim surrounds dark matte felt. Nobles line the far edge, decks stand at left, three tiers of four market cards fill the middle and six token stacks run along the near edge. Empty slots stay visible.
- **Pieces.** Cards are thin rounded slabs with ivory edges, and decks have layered height. Tokens are short beveled cylinders with a faceted inset, one object per available token. Pair every stack with an exact count, including zero. Card faces carry crisp points, bonus and costs.
- **Light.** A warm key from upper left, soft neutral fill and contact shadows keep every face readable. Avoid bloom, depth blur and glare. Lower shadow resolution before legibility.
- **Interface.** Seats, clocks, chart and transport are ordinary HTML outside the scene. Labels in the scene stay upright and attached to their object. Cards open an enlarged detail on tap, click or keyboard.
- **Fallback.** Keep a semantic description of the board synchronized. It becomes the visible board when WebGL is missing or lost, at the same decision and perspective.

## Do's and Don'ts

- **Do** make a lead change readable without opening the match.
- **Do** let red stay scarce: if everything is red, nothing is live or selected.
- **Don't** give a podium, promotion, betting control or second navigation rail space that belongs to matches and results.
- **Don't** put perspective, gradients or shadows on data marks.
