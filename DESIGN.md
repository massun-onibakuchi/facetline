---
version: alpha
name: Facetline
description: A night-sky scoreboard for a continuous Splendor AI league, with an interactive table.
colors:
  place-first: "#58DCC5"
  place-second: "#819AD6"
  place-third: "#BBC2CB"
  place-fourth: "#555F72"
  background: "#0A101A"
  surface: "#111B29"
  raised: "#1C293C"
  hover: "#202F43"
  score-track: "#29384D"
  score-fill: "#849AB6"
  divider: "#27364A"
  outline: "#70849E"
  text: "#F3F7FE"
  secondary: "#C3CEDE"
  muted: "#9CADC3"
  primary: "#65E6D0"
  action: "#65E6D0"
  action-hover: "#98F5DF"
  on-action: "#062424"
  live: "#FF8490"
  selected: "#143A40"
  positive: "#7DE7A7"
  negative: "#FF919C"
  focus: "#FFE090"
  series:
    one: "#65E6D0"
    two: "#84ADFF"
    three: "#FFC044"
    four: "#BC8AFF"
    five: "#FF8892"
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
    bronze: "#F1A975"
  table:
    felt: "#242226"
    wood: "#75442B"
    ivory: "#F5E8D4"
    ink: "#241D19"
typography:
  display: {fontFamily: Inter, fontSize: 68px, fontWeight: 750, lineHeight: 1.06, letterSpacing: -0.055em}
  intro: {fontFamily: Inter, fontSize: 18px, fontWeight: 400, lineHeight: 1.6}
  score: {fontFamily: Inter, fontSize: 22px, fontWeight: 700, lineHeight: 1.2, fontFeature: '"tnum" 1'}
  h1: {fontFamily: Inter, fontSize: 32px, fontWeight: 700, lineHeight: 1.2, letterSpacing: -0.02em}
  h2: {fontFamily: Inter, fontSize: 22px, fontWeight: 700, lineHeight: 1.3}
  body: {fontFamily: Inter, fontSize: 16px, fontWeight: 400, lineHeight: 1.5}
  label: {fontFamily: Inter, fontSize: 15px, fontWeight: 600, lineHeight: 1.4}
  data: {fontFamily: Inter, fontSize: 15px, fontWeight: 500, lineHeight: 1.4, fontFeature: '"tnum" 1'}
  rating: {fontFamily: Inter, fontSize: 24px, fontWeight: 700, lineHeight: 1.2, fontFeature: '"tnum" 1'}
  caption: {fontFamily: Inter, fontSize: 13px, fontWeight: 500, lineHeight: 1.45}
spacing:
  landing-action: 48px
  xs: 4px
  sm: 8px
  md: 12px
  lg: 16px
  xl: 24px
  xxl: 32px
  header: 64px
  control: 44px
  control-compact: 36px
  row: 60px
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
  live-status: {backgroundColor: "{colors.surface}", textColor: "{colors.live}", typography: "{typography.caption}"}
  score-bar: {backgroundColor: "{colors.score-fill}", textColor: "{colors.background}", rounded: "{rounded.sm}"}
  score-bar-leader: {backgroundColor: "{colors.primary}", textColor: "{colors.on-action}", rounded: "{rounded.sm}"}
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
  gem-blue: {backgroundColor: "{colors.gem.blue}", textColor: "{colors.text}"}
  gem-green: {backgroundColor: "{colors.gem.green}", textColor: "{colors.text}"}
  gem-red: {backgroundColor: "{colors.gem.red}", textColor: "{colors.text}"}
  gem-black: {backgroundColor: "{colors.gem.black}", textColor: "{colors.text}"}
  gem-gold: {backgroundColor: "{colors.gem.gold}", textColor: "{colors.table.ink}"}
  medal-gold: {backgroundColor: "{colors.medal.gold}", textColor: "{colors.background}"}
  medal-silver: {backgroundColor: "{colors.medal.silver}", textColor: "{colors.background}"}
  medal-bronze: {backgroundColor: "{colors.medal.bronze}", textColor: "{colors.background}"}
  table-felt: {backgroundColor: "{colors.table.felt}", textColor: "{colors.table.ivory}"}
  table-rim: {backgroundColor: "{colors.table.wood}", textColor: "{colors.table.ivory}"}
  card-face: {backgroundColor: "{colors.table.ivory}", textColor: "{colors.table.ink}", rounded: "{rounded.sm}"}
---

## Overview

A visitor should be able to choose a game, compare competitors or enter a bot without knowing how ratings work. Use **mint for actions and selections, coral for live play, white for numbers**. Keep seats and finishing places distinct.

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

- **Signal.** {colors.primary} marks the active underline, playback progress and range marks. Pair {colors.action} with dark ink for the leading action. A {colors.live} dot and a word distinguish live play from a replay.
- **Data.** Set names, ratings and scores in {colors.text}, supporting values in {colors.secondary}, and axes, handles and times in {colors.muted}. {colors.divider} separates records. {colors.outline} bounds interactive controls.
- **Change.** Pair {colors.positive} and {colors.negative} with an explicit sign.
- **Series.** Assign chart colors in token order from {colors.series.one}, each with its own marker shape. An identity keeps its color and shape across lines, legend and lists. In a match the first four identify the seats.
- **Places.** The four place tokens mean finishing places in every strip, ring and badge, and nothing else.
- **Medals.** {colors.medal.gold}, {colors.medal.silver} and {colors.medal.bronze} mark ranks one to three in standings and their preview, and nothing else. The number is always printed on them.
- **Gems.** Always list white, blue, green, red, black, gold. These colors describe pieces, never competitors. Pair each with its own symbol and localized name. Costs and move-list gems are the exception: they print a large figure on the color alone and give the name in details, tooltip and accessible name.

Component tokens pair each fill with the ink that reads on it. Meet WCAG 2.2 AA, and put an opaque plate behind text over textured objects. The {colors.focus} ring stays visible, with a gap, over selected states.

## Typography

Use Inter with system and Japanese sans-serif fallbacks. Reserve {typography.display} and {typography.intro} for the landing page. Elsewhere scale carries rank: scores and ratings outweigh bot names, and bot names outweigh owner handles.

Use tabular figures for clocks, probabilities, ranges and scores so digits change without shifting the column. Right-align comparable values. On narrow screens reduce headings and wrap labels before shrinking numbers. Give Japanese text more line height and break its headings at phrase boundaries.

## Layout

Keep the top of every page compact so the first screen holds matches or results. Design for a 1440 × 900 viewport on a 4px grid, and center content at a capped width. Separate tiles more than the rows inside them.

| Width | Arena | Standings | Match |
| --- | --- | --- | --- |
| 1200px and up | Three columns | Ranking with optional comparison above | Board and seats at left, moves and analysis at right |
| 768–1199px | Two or three columns | Secondary columns move into row details | Rail from 1024px, otherwise analysis below playback |
| Below 768px | One or two columns | Rank, bot and rating with row details | Board, playback, seats and analysis in a column |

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

Lead with the localized league name, a short explanation, and direct paths to the Arena and the bot guide. A static illustration of suspended jewels over a mountain range frames the title; keep the text legible without it. No rendering loop or 3D table on this page.

Show official standings for 2P, 3P and 4P side by side, stacking on narrow screens. Each links to its full standings and matches with that player count. Show three bots, including rating intervals; house bots may fill vacancies after ranked bots, with a badge and no rank. A failed ladder leaves the other sections usable.

Offer direct replay links to the latest finished Arena games. They need neither an active table nor a live connection.

### Arena

Put the title and feed status above the filters. Each ladder’s live and waiting counts cover the entire ladder. Positive live counts open the corresponding live tables. When the last table closes, offer finished games with the same player count.

The toolbar holds status, player count and a name search over finished games. Status and player count start at All. Entering a name while status is All shows finished games, and clearing it restores All. Choosing Live clears and hides the search.

Live and finished matches interleave in reading order. The tallest tile sets its row height, and shorter score groups center in the space left. Tiles hold their position as scores change and finish in place. New tables wait behind a control while the visitor is reading.

A tile is a single link. Identify live or finished play, ladder, ID and turn or finish time at its top. Show the average rating band for live tables. Put anonymous seats in descending score order, with tied scores sharing a place. At the finish show names, official places and signed quick-rating changes. A narrow bar at each row’s foot shows points up to 15; print the exact value, including any excess. Emphasize leaders, label eliminations and keep names legible on phones.

### Standings

Open on the ranking, defaulting to 2P. Request and show history only when the reader opens it or selects a comparison. Keep the period switch inside the chart: its default is 30 days and it never changes the ranking.

1. **Rating history.** Chart official estimates for the top eight bots, which is also the most it compares. House bots take the places left, strongest first, in lighter lines. A history shorter than the period fills the chart. A name in the legend hides or shows its line, and the scale follows the visible lines. Draw no fills or interval bands. The chart stays official while Official or House bots is open. Under Quick it draws quick ratings, labeled as such, of the top eight bots on that list, and the readout adds ±2σ. The two ratings never share this chart, and the chosen bots stay when the list changes.
2. **Lists.** Tabs separate Official, Quick and House bots, with search, and a filter for each owner's top bot under Official. State when the official ranking was calculated. Quick lists every general bot by quick rating, unnumbered, with its official rank or the word Unlisted and the reason. Provisional, marked “?”, only ever describes an uncertain quick rating. Each Quick row adds or removes its bot from the chart.
3. **Official rows.** Show rank, bot and owner, bold rating, range mark, rank range, games, placement strip, dropout rate and last played. Expanding a row splits games by opponent type and adds or removes the bot from the chart.
4. **Short ranking.** While fewer than eight bots are ranked, house bots follow the ranked bots, with their badge and a dash for rank. Never present a house bot as ranked. A search of the list finds them too.

### Bot profile

Every tab shares the same frame: identity, metric strip, then **Overview / Activity / Statistics / Game history**. Identity shows the avatar, name, owner, ladder, name history and any active sanction. Metrics show rank among all ranked bots, official rating with its range mark, quick rating with uncertainty, career games and dropout, independent of tab filters. An unranked bot shows its status and the reason in place of a rank. On phones the metrics take two rows: rank and ratings, then career games and dropout.

The rank links to the bot's row in Standings. Every aggregate opens Game history with the matching filters.

- **Overview.** Rating history takes two thirds of the width, with the placement ring and first-place share by seat beside it. The official line is {colors.primary} with a muted interval band, and the quick line is {colors.series.two}. Below are recent games, then disclosures for bot details and past sanctions.
- **Activity.** Columns count games per day, or per week over long periods. Outline partial buckets and mark unrecorded time apart from zero. Selecting a column lists its games. Totals show active days, games and last finish.
- **Statistics.** Filter by period, seat, opponent type or one opponent. Results pair a seat table with the placement ring, then dropout causes and head-to-head records: wins, draws and losses in 2P, share ahead and tied in 3P/4P. Playing style uses aligned bars for actions as a share of turns, purchase tiers and reserve conversion, each with its percentage and count, and has its own coverage in games and turns. Token flow is in tokens per 100 turns, and prestige in points per game. The comparison with the ladder prints each value with its unit, and its bars show the percentile.
- **Game history.** Newest first. The count, sort order, opponent search and period stay in view. Rows show every opponent, seat, place, prestige, cards, signed quick-rating change and Replay. On phones the game number opens the replay. Mark shared places and scores that include stand-in play.

### Match viewer

A slim breadcrumb carries the match ID, ladder, status, perspective and Share. The table starts directly below it.

**Seats.** Group seats in numerical order below playback so the scores can be compared without looking across the board. Each shows identity, prestige, clock, reservations, nobles and aligned token and bonus counts, zeros included. Mark the acting seat with a mint rule and a label. Label eliminated seats and stand-in moves.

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
- **Do** keep action color scarce and label the live state.
- **Don't** give a podium, promotion, betting control or second navigation rail space that belongs to matches and results.
- **Don't** put perspective, gradients or shadows on data marks.
