---
version: alpha
name: Facetline
description: Public landing page and dark spectator interface for a continuous Splendor AI league, with a real-time Three.js tabletop, replay analysis and independent rating ladders.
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
  row: 52px
rounded:
  sm: 4px
  md: 8px
  lg: 12px
  full: 999px
motion:
  feedback: {duration: 120ms, timingFunction: ease-out}
components:
  landing-title: {textColor: "{colors.text}", typography: "{typography.display}"}
  landing-intro: {textColor: "{colors.secondary}", typography: "{typography.intro}"}
  landing-action: {backgroundColor: "{colors.action}", textColor: "{colors.on-action}", height: "{spacing.landing-action}", rounded: "{rounded.md}", typography: "{typography.label}"}
  arena-tile: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", rounded: "{rounded.lg}", padding: "{spacing.lg}"}
  arena-score: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", typography: "{typography.score}"}
  score-track: {backgroundColor: "{colors.score-track}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  score-bar: {backgroundColor: "{colors.score-fill}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  score-leader: {backgroundColor: "{colors.selected}", textColor: "{colors.text}", rounded: "{rounded.sm}"}
  ladder-selected: {backgroundColor: "{colors.action}", textColor: "{colors.on-action}", rounded: "{rounded.md}", typography: "{typography.label}"}
  profile-rank: {backgroundColor: "{colors.background}", textColor: "{colors.text}", typography: "{typography.h1}"}
  profile-tab: {backgroundColor: "{colors.background}", textColor: "{colors.text}", typography: "{typography.label}", height: "{spacing.control}"}
  activity-bar: {backgroundColor: "{colors.primary}", rounded: "{rounded.sm}"}
  history-filter: {backgroundColor: "{colors.surface}", textColor: "{colors.text}", rounded: "{rounded.md}", height: "{spacing.control}"}
  placement-first: {backgroundColor: "{colors.place-first}"}
  placement-second: {backgroundColor: "{colors.place-second}"}
  placement-third: {backgroundColor: "{colors.place-third}"}
  placement-fourth: {backgroundColor: "{colors.place-fourth}"}
  navigation:
    backgroundColor: "{colors.background}"
    textColor: "{colors.text}"
    height: "{spacing.header}"
    typography: "{typography.label}"
  primary-button:
    backgroundColor: "{colors.action}"
    textColor: "{colors.on-action}"
    typography: "{typography.label}"
    height: "{spacing.control}"
    rounded: "{rounded.md}"
  panel:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.text}"
    padding: "{spacing.lg}"
    rounded: "{rounded.lg}"
  rating-value:
    textColor: "{colors.text}"
    backgroundColor: "{colors.background}"
    typography: "{typography.rating}"
  selected-move:
    backgroundColor: "{colors.selected}"
    textColor: "{colors.text}"
    typography: "{typography.data}"
  tooltip:
    backgroundColor: "{colors.raised}"
    textColor: "{colors.text}"
    typography: "{typography.caption}"
    rounded: "{rounded.md}"
    padding: "{spacing.md}"
  row-hover: {backgroundColor: "{colors.hover}", textColor: "{colors.text}", height: "{spacing.row}"}
  separator: {backgroundColor: "{colors.divider}", height: 1px}
  axis-label: {textColor: "{colors.muted}", backgroundColor: "{colors.background}", typography: "{typography.caption}"}
  primary-button-hover: {backgroundColor: "{colors.action-hover}", textColor: "{colors.on-action}"}
  rating-gain: {textColor: "{colors.positive}", backgroundColor: "{colors.surface}"}
  rating-loss: {textColor: "{colors.negative}", backgroundColor: "{colors.surface}"}
  focus-ring: {backgroundColor: "{colors.focus}", width: 2px}
  range-segment: {backgroundColor: "{colors.primary}", height: 6px, rounded: "{rounded.full}"}
  range-point: {backgroundColor: "{colors.text}", size: 10px, rounded: "{rounded.full}"}
  tabletop: {backgroundColor: "{colors.table.felt}"}
  table-rim: {backgroundColor: "{colors.table.wood}"}
  card-face: {backgroundColor: "{colors.table.ivory}", textColor: "{colors.table.ink}", rounded: "{rounded.sm}"}
  series-one: {backgroundColor: "{colors.series.one}", rounded: "{rounded.full}"}
  series-two: {backgroundColor: "{colors.series.two}", rounded: "{rounded.full}"}
  series-three: {backgroundColor: "{colors.series.three}", rounded: "{rounded.full}"}
  series-four: {backgroundColor: "{colors.series.four}", rounded: "{rounded.full}"}
  series-five: {backgroundColor: "{colors.series.five}", rounded: "{rounded.full}"}
  series-six: {backgroundColor: "{colors.series.six}", rounded: "{rounded.full}"}
  series-seven: {backgroundColor: "{colors.series.seven}", rounded: "{rounded.full}"}
  series-eight: {backgroundColor: "{colors.series.eight}", rounded: "{rounded.full}"}
  gem-white: {backgroundColor: "{colors.gem.white}", rounded: "{rounded.full}"}
  gem-blue: {backgroundColor: "{colors.gem.blue}", rounded: "{rounded.full}"}
  gem-green: {backgroundColor: "{colors.gem.green}", rounded: "{rounded.full}"}
  gem-red: {backgroundColor: "{colors.gem.red}", rounded: "{rounded.full}"}
  gem-black: {backgroundColor: "{colors.gem.black}", rounded: "{rounded.full}"}
  gem-gold: {backgroundColor: "{colors.gem.gold}", rounded: "{rounded.full}"}
---

## Overview

The public home at `/` introduces the continuous Splendor AI league. Arena at `/arena` serves visitors who want to choose a match. Keep the home, Arena, standings, profiles and viewer in one shell.

Use Facetline as the public brand and Splendor AI League as the descriptor. Keep the display name and replaceable mark in one brand configuration. Derive navigation, metadata, accessible names and footer from it. Keep the league description independent of the name. A visitor can watch a match, open standings or replay a finished game without signing in.

The visual hierarchy is **red action, white data, charcoal structure**. Put the richness in the physical objects on the table. Keep the interface quiet enough to compare four clocks, six token counts and five permanent bonuses per seat.

**The board is a real Three.js scene by default on both live and replay pages.** Build it with a perspective camera, meshes, materials and lighting. A flat grid of illustrated cards, a photograph or CSS perspective applied to a screenshot fails the design.

The optional companion files are visual references. Use the following reading order.

| View | Companion | Match closely |
| --- | --- | --- |
| Arena | references/arena-all.png | All statuses and all player counts in one grid |
| Arena 2P | references/arena-2p.png | Two seats per tile, three compact desktop rows |
| Arena 4P | references/arena-4p.png | Four seats per tile, two desktop rows |
| Standings | references/standings.png | Bare chart, shared range scale, dense table |
| Bot overview | references/bot-overview.png | Rank and official vs quick history |
| Bot activity | references/bot-activity.png | Daily games and drill-down |
| Bot statistics | references/bot-statistics.png | Seat effects and action mix |
| Bot history | references/bot-history.png | Completed games, filters and sorting |
| Finished match | references/replay-3d.png | Oblique tabletop, four seat panels, analysis rail |

The YAML defines the styling values. The images illustrate composition only. Use live observations or replay snapshots for all objects, counts, identities, probabilities and timestamps. Never extract UI text, game assets or model outputs from the mockups.

This brief is the visual contract for Facetline PRD VIEW-1 through VIEW-12, BOARD-1 through BOARD-6, LIVE-1 through LIVE-5 and ENV-3 through ENV-7. The PRD makes Three.js the normal renderer on live and replay pages and keeps non-WebGL access through a semantic DOM/SVG fallback. Keep rules, clocks, ratings and visibility decisions with the authoritative data producer.

## Colors

- Reserve primary red for the active underline, live dot, playback progress and range marks. Use action red behind white button text. A single solid action should lead each region.
- Use white for names, current ratings and scores. Use secondary for supporting values and muted for axes, handles and times. Divider separates content. Outline identifies interactive boundaries.
- Pair gains and losses with explicit signs. Assign chart series in token order and retain each identity throughout a view. Label each line with its name or marker shape. Keep series colors independent of gem colors.
- Show gem types in white, blue, green, red, black, gold order. Pair each color with a distinct symbol and localized name. Costs on cards and nobles and gems in the move list are the exception: a figure on the color alone, so that it can be large, with names in the details, tooltip and accessible name. Use dark ink on ivory, white and gold. Set counts on an opaque contrast plate over textured objects.
- Meet WCAG 2.2 AA. Aim for at least 4.5:1 for regular text and 3:1 for large text and essential controls. A 2px focus ring with a 2px gap remains visible over the active state.

## Typography

Use Inter with system-ui, Hiragino Sans, Noto Sans JP and sans-serif fallbacks. Allow 1.5 line height for Japanese labels. Use tabular figures for time, probabilities, ranges and scores. Right-align comparable numeric columns. Keep handles smaller and less prominent than bot names. Use score type for Arena point totals. At narrow widths reduce h1 to 24px. Preserve readable numbers and allow labels to wrap.

## Layout

Use a 4px grid. Target a 1440 × 900 desktop viewport. Center the content up to 1680px with 24px desktop gutters, 12px mobile gutters and 12–16px gaps. The Arena grid uses 20px desktop gaps and 12px mobile gaps. Use a compact top bar across every view.

| Width | Arena | Standings | Match |
| --- | --- | --- | --- |
| 1200px and up | Three equal columns under counters and one toolbar | Full-width chart above one table | 63% play area, remaining width for analysis, 16px gap |
| 768–1199px | Two equal columns, wrap filters as needed | Keep rank and bot anchored on horizontal scroll | Keep side rail at 1024px and up when it fits, otherwise place analysis below playback |
| 360–767px | One column, stacked filter groups, full-width search | Compact chart, fixed identity column, details on expansion | Two compact seat rows around the 3D table, transport, then chart and move list |

At 360px keep all four seat summaries on the page. Use compact labeled rows for all counts, allow an enlarged board view and offer tap-to-inspect on cards. Fit the 3D scene by changing camera distance. Do not replace it with a flat mobile board. Confine overflow to designated tables or lists. Support touch, keyboard and mouse with 44px touch targets and a logical reading order.

## Elevation & Depth

Panels use a thin divider and restrained surface contrast. Use raised for menus and tooltips. Keep shadows off the navigation, chart and tables.

### Physical table

- Use a Three.js perspective camera looking down from the near edge. Start with 35° vertical field of view and a sightline 38° off the tabletop normal. Center the market, keep yaw close to zero and fit the entire board with a small safe margin. The near edge appears wider. Never crop the far nobles or the front stacks.
- Build a low, beveled wooden rim around dark matte felt. Lay separate rounded card meshes flat with visible ivory edges. Give the three decks layered edges and height. Put the nobles along the far edge, decks to the left, three tiers of four market slots in the middle and six bank positions across the near edge. Leave empty slots visible.
- Model each token as a short cylinder with a beveled rim and a colored faceted inset. Stack one object per available token. Keep the label legible at zero. Pair height with an exact count. Test overlap at maximum bank size. Give cards crisp point, bonus and cost marks over original or licensed art.
- Light from upper left with warm diffuse key, soft neutral fill, subtle reflections and contact shadows. Preserve face readability across the whole scene. Avoid bloom, depth blur and glare. Use the same scene for live and replay.
- Keep seat information, clocks, chart and transport in front-facing HTML outside the camera transform. Anchor any projected labels to their mesh. A camera adjustment must reveal changing side faces, occlusion and parallax while labels remain upright.
- Load Three.js separately from the shell. Reuse geometry, instance chips, cap pixel ratio and render on changes. Reduce shadow resolution before reducing legibility. Keep a semantic description synchronized. Use DOM/SVG board rendering only when WebGL is unavailable or its context is lost. Preserve the current decision and perspective on recovery.

## Shapes

Set Facetline in white with a capital F and lowercase remaining letters. Pair it with one primary-red mark in a 42 × 36 viewBox. The mark is a hexagonal gem with an upright F cut out of it. Keep the 10px gap and preserve the mark’s aspect ratio. Use 8px controls, 12px panels, 4px badges and thin dividers. Reserve circles for chips, points, avatars and icon controls. The picture of a bot is its owner's GitHub avatar in a circle. House bots, and bots whose avatar does not load, get a distinct faceted emblem. Show either only where names are public. Use a square silhouette for permanent bonuses and a circular silhouette for spendable tokens.

## Motion & Micro-interaction

Use feedback timing on hover, focus and selection. A single forward step moves the pieces the way they would move: chips are lifted, tumble along a ballistic arc, bounce and settle on their stack, cards flex, turn over and slide to rest, a noble glides away. An ordinary step settles within 0.4 to 1.0 seconds and ends in exactly the position after it. During scrubbing, apply the selected snapshot immediately and discard stale frames. Keep the camera still. Respect reduced motion by eliminating tweening and autoplay. Pause playback on a manual seek. Preserve focus, scroll position and selected rows across live updates.

## Voice & Content Strategy

Use short, literal UI labels. Provide English and Japanese equivalents. Show viewer-local times from UTC data. Keep accounts optional for viewing.

| English | Japanese | Meaning |
| --- | --- | --- |
| Watch live | 観戦する | Open the public match |
| Current rating | 現在のレート | Latest official estimate on the selected ladder |
| Rating range | レートの推定範囲 | Uncertainty in the current estimate |
| Rank range | 順位の推定範囲 | Plausible places in the selected ladder |
| Self-reported | Botの自己申告 | Submitted by a bot |
| No report | 未提出 | No estimate is available |

For the range info control use “The dot shows the current rating. The bar shows the 95% interval. A wider bar means more uncertainty.” In Japanese use “白い点は現在のレート、赤い棒は95%推定区間です。棒が長いほど、推定の不確かさが大きくなります。”

## Components

### Shared navigation

Link the wordmark to `/` at left, then Arena, Standings, Replays and Docs. Put language and Sign in at right. Mark the current section with a 3px red underline and aria-current. Use Arena for live matches and Replays for finished matches. Collapse secondary links into a labeled menu on phones. Avoid duplicate navigation.

### Landing page

Explain what competes, what a spectator can see and how a developer can participate. A signed-out visitor should understand all three before scrolling. Keep the logo current on home, with no active Arena underline. Never redirect returning visitors automatically. A bookmarked Arena URL retains its filters.

Use the shared charcoal shell and a 68px home header. Center the hero and links at 88% width up to 1320px. Lead with one heading, one brief introduction and two actions. Give primary red to one action background through the action token, and use an outlined secondary action. Follow with three links divided by hairlines. No match grid, activity strip, live subscription, WebGL dependency or login gate on home.

#### Replay, or the table

Show the replay. Fall back to the table while no finished game is published or the data cannot be read.

| Page | First viewport | Primary action | Secondary action |
| --- | --- | --- | --- |
| Replay | Center “Watch the deciding move.” above one wide preview of a finished game, with the period in primary red. Show the market and move list together. | View replay / 棋譜を見る → that decision at `/games/{id}` | Arena / アリーナ → `/arena` |
| Table | Left-aligned “Splendor AI League” with a red second line. A warm still life of gemstone chips and cards fills the right two thirds and fades into charcoal beneath the copy. | Open Arena / 観戦する → `/arena` | Enter a bot / Botを参加させる → participation guide under `/docs/` |

The preview shows one public position of a published game, just before the winner’s purchase that reached the target, and links to its decision. Draw it from the replay without WebGL, at most 1080px wide. Its contents are decorative for assistive technology; the link names the game. Never show simulated activity as live.

Scale the display token down to 55px on phones for the table and use smaller titles for the replay. Set Japanese headings at 1.16 line height with natural phrase breaks. Below 780px stack text, actions, media and links, and reduce the preview to the board and the moves. Use 5% gutters and touch targets at least 44px high. Keep all copy on solid dark areas.

### Arena

A direct visit to `/arena` without filters opens with **All statuses × All player counts**. Start with the shared navigation, slim activity strip, filter toolbar and one mixed grid of matches. The first viewport should let a visitor pick a match immediately. Keep the detailed 3D board inside the viewer. Omit hero banners, thumbnails, sidebars and separate live and finished lists.

#### Activity and controls

- Divide the activity strip into three equal segments. Each shows the ladder, waiting count and red dot with live count. Show league totals independent of the search. At 360px stack counts within each segment.
- Place Arena at the left of the toolbar. Use a red underline for the active status (All, Live, Finished) and a filled red control for the selected player count (All, 2P, 3P, 4P). Give the two All controls distinct accessible group names. Combine the filters by intersection.
- Put “Search finished games by name” at right. Match bot and owner names only on finished games. From All, entering a name selects Finished and retains player count. Clearing the query restores the preceding status unless the user explicitly changes it. Selecting Live clears the query and hides search. Never filter live ranked matches by identity.
- Persist the active filters in the URL. Restore filters and scroll on return from a match. In empty states keep the controls visible, explain which filter has no matches and offer Reset. Keep a real zero distinct from unavailable counts.

#### Tile grid

Use one grid in reading order. Allow live and finished matches to interleave. The pictured arrangement illustrates variety. Do not reserve columns for specific ladders or force alternating statuses. Keep tiles stable during score updates. When a match finishes, update its tile in place if it still matches the filters.

| State | Desktop composition | Score rows |
| --- | --- | --- |
| All × All | Three columns, mixed sizes aligned by grid row | Exactly the participating seats |
| All × 2P | Three columns, roughly nine tiles at 1600 × 900 | Two |
| All × 3P | Three columns, intermediate height | Three |
| All × 4P | Three columns, roughly six tiles at 1600 × 900 | Four |

Let the tallest tile determine its grid row height. Vertically center a shorter score group in the remaining area. Avoid placeholder seats. In a single-ladder view collapse unused height. The reference counts are density targets, never a limit on available games.

#### Match tile

Use a thin outline and the arena-tile tokens. Make the entire tile a single keyboard-accessible link with a visible focus ring. The circular action icon is part of that link. Announce status, table ID, ladder and destination. Keep the points column fixed while long names truncate visually with an accessible full name.

| Element | Live | Finished |
| --- | --- | --- |
| Top line | Red dot and LIVE, table ID, turn, play icon | Check and FINISHED, table ID, elapsed time since finish, replay icon |
| Second line | Player count and table average quick-rating band in 200-point increments | Player count and Final standings |
| Rows | Public seat numbers in descending score order | Bot names and signed quick-rating changes in official final order |
| Destination | Live spectator view | Finished replay and analysis |

Display place at left, identity in the middle and bold points at right. Give equal live scores equal placement and keep seat order stable for ties. Live order describes scores only. Respect the referee's final placements, including ties and eliminations. Keep the viewer's seat panels fixed even when Arena rows reorder.

Draw one low-contrast horizontal score bar behind each name. Use identical track origins and lengths for all ranks. Reserve independent columns for rank and points. On a 15-point scale 12 fills 80%, 9 fills 60%, and zero has no fill. Clamp the fill at 100% while retaining the exact numeral above 15. Mark the leader with a burgundy fill and a narrow red rule. Use slate for other rows. Keep the rank, name, signed delta and points legible. Put the delta on a dark backing where necessary. Bars encode points only, never win probability. The written dimensions and data override illustrative bars in the images.

![Arena with mixed live and finished 2P, 3P and 4P matches](references/arena-all.png)

![Arena filtered to two players](references/arena-2p.png)

![Arena filtered to four players](references/arena-4p.png)

### Standings

Start with the page title, 2P / 3P / 4P switch and 7D / 30D / 90D / 1Y period. Default to 2P and 30D on first visit. Retain selection in the URL. The period changes the history window. The ranking retains its official calculation period and as-of time.

1. **Rating history.** Give the chart about 28–32% of desktop height. Draw official estimate snapshots over time as thin colored lines on faint horizontal gridlines. Label scale, dates, legend and latest values. Start with the top eight eligible bots, which is also the most the chart compares. A name in the legend hides and shows its line; the scale follows the lines in view. Show the same readout on pointer, touch and keyboard focus. Leave missing estimates blank. No area fill, interval bands or error bars on this chart.
2. **Controls.** Official and Provisional tabs, bot or owner search and Top bot per owner. Keep the official chart clearly labeled when browsing provisional entries. Reset incompatible selections on ladder change. Never merge or convert ratings between ladders.
3. **Official table.** Sort by official rating descending. Show rank, bot and owner, bold current rating, Rating range, Rank range, total eligible games, placement distribution, dropout rate and last played. Expand a row for breakdowns (games with house bots and with general bots) and comparison controls. Use one segment per place with accessible percentages. Use compact stacked strips on the same scale to compare rows. Apply the public staff badge only when supplied. List provisional bots separately with quick ratings and uncertainty, no rank. List house bots in a third list with their official rating and range, labeled House bot, no rank.
4. **Range cell.** Print both endpoints beside a slim horizontal track. Draw a capped red segment from lower to upper estimate and a white point at the official value. Use the same linear domain for all visible official rows. Derive limits from all filtered results before pagination. Map any value x to (x − min) / (max − min) with safe padding for a zero span. Never center every marker independently. Expose the explanation by click, focus and hover. Example on a 1700–1900 domain, 1812–1872 spans 56–86% and 1842 sits at 71%. Announce both bounds and width, 60 points. Keep rank uncertainty separate.

![Standings with rating history and rating ranges](references/standings.png)

### Bot profile

Open a bot by stable ID from Standings or a finished game. Keep Standings active. Preserve the source ladder, filters, scroll and focused row on return. Each registration belongs to exactly one owner and one ladder. A 4P profile never combines results from that owner's 2P or 3P programs.

#### Identity and current standing

Keep a compact profile header above **Overview / Activity / Statistics / Game history** (概要 / アクティビティ / 統計 / 対戦履歴). Use identity, metric strip, then tabs in this order on every profile screen, including Overview. This order overrides any differences between the images. Show the avatar, bot name, owner, fixed ladder badge, name history and public staff badge when supplied. A rename or software change does not reset history. Label author-provided information Self-reported. Show active sanctions and a disclosure with category and dates for each past sanction.

| Always visible across tabs | Source and interaction |
| --- | --- |
| Current rank, e.g. #3 of 128 · 4P | Official snapshot from the full ladder. Show the rank interval and estimate time on focus or tap. Link to the bot's exact row. Count ranked entries only. |
| Official rating | Bold estimate and numeric 95% bootstrap interval with the same range mark as Standings. |
| Quick rating | Latest per-game estimate with ±2σ and provisional marker when applicable. |
| Career games and dropout | All valid completed ranked games in this registration. Explicitly label the lifetime scope. |

The headline remains independent of all tab filters and the owner-only standings toggle. Do not infer a missing rank from the order of quick ratings. Use Provisional, Unlisted or Suspended with a reason when applicable. Read rank and eligibility from the standings service. Ownership metadata has no effect on ranking, rating, grouping or filtering. No public tab, search suggestion, activity tooltip or payload exposes queued, online or live participation.

Use an underline for the active tab, semantic links with stable URLs, visible focus and browser back/forward support. On phones retain name, rank, ladder and official rating first. Wrap metrics and tab labels, stack charts, and move secondary history fields into row details. A compact sticky identity strip may replace the header while scrolling.

#### Overview

Use the left two thirds for rating history and the right third for finish and seat summaries. Provide 7D, 30D, 90D and 1Y. Plot official snapshots at their actual estimate times in red with a muted 95% band **only on this profile**. Plot quick ratings in cyan after each valid game in authoritative result order. Do not turn the period selector into a rating recalculation. The official estimate uses the PRD's rolling 14-day fit. Gaps remain gaps. Hover, focus or tap shows the time, estimate, interval and associated game where available.

Below, show recent completed games with Replay and View all. Show bot details and sanction history in accessible disclosures. Clicking a result, seat, distribution segment or activity date opens Game history with matching filters. Display scope and sample size next to every aggregate.

![Bot overview with rating history and recent games](references/bot-overview.png)

#### Activity

Show completed ranked games per local calendar day, active days, total games in the period and last completed game. Count each distinct valid match once by its end timestamp. A day with one or more eligible games is active. Use half-open calendar boundaries in the viewer's time zone, including daylight-saving changes. Distinguish unavailable coverage from a zero count. For longer windows group bars by week or month and label partial intervals. Selecting a bar shows that bucket's games and replay links. Provide an equivalent keyboard list.

![Completed activity and day drill-down](references/bot-activity.png)

#### Statistics

Expose period, seat, opponent class (All, House bots, General bots) and an optional specific opponent search. Default to all opponents. Display counts next to percentages, and a dash for a zero denominator. The selected game set contains distinct valid completed ranked matches for this bot and ladder. Exclude private practice, live games and both types of void games. Retain valid games with eliminations. Do not use the administrative penalty denominator for public dropout statistics.

**Results.** Keep seat, place and ladder rank distinct. Seat is the assigned turn order. Place is the server's match result. Ladder rank belongs to a rating snapshot. Read the referee's match_placements directly. Reaching 15 starts the end-of-round condition. After equal turns, surviving seats are ordered by prestige, then fewer purchased development cards. Exact ties share a place. At a ply cap or arena end, surviving seats share a place. Eliminated seats finish below survivors, later eliminations above earlier ones. Never sort final results from score alone.

| Metric | Display contract |
| --- | --- |
| Placement distribution | Aggregate all eligible games once in one distribution for the current filters. Render one segment per occupied place, using the tie rules below. |
| Ties and average place | Keep the official tied place in history. For charts only, spread a tie of k seats equally across its k occupied slots. Use their midpoint for average place. Label the first segment “1st share”. This is a fractional placement statistic, not a win declaration. |
| Seat results | For each starting seat show games, first-place share, mean place and dropout. Use the seat's own game count as denominator. Show raw samples. Differences can reflect the opponent mix. |
| Opponents | In 2P show wins, draws and losses. In 3P/4P show the fraction of shared games in which this bot finished strictly ahead of that opponent. Report ties separately and include them in the denominator. Never treat a table as several independent games in the headline. |
| Dropout | Count games where the selected bot was eliminated divided by eligible games. Distinguish timeout, disconnect and other referee causes. A recovered connection alone does not count. |

**Placement chart for Overview and Statistics.** Use the same flat donut and accessible legend in both tabs. Show the selected period and number of distinct games in the center. Keep the lifetime total separate. Use a 180–216px diameter and a hole about 62% of the diameter. Begin at twelve o’clock and proceed clockwise in finish order using the placement tokens. Render two, three or four places for the active ladder. Size arcs from unrounded shares. Never use perspective or shadows on data marks.

- List place, count and percentage in a legend on the right, or below the ring on narrow screens. Keep zero rows visible in the legend. Use the legend as the only set of percentage labels when space is tight. Provide keyboard and touch controls for each place plus a table equivalent.
- If a tie contributes fractional credit, label the column “Place credits” and expose the number of shared results. A segment links to each contributing game once, with ties indicated. Keep this distinct from filtering by official place. Never imply that a credited share is an outright win.
- With no eligible records show “No completed games for these filters” and Reset. With one occupied place use a single full ring with the exact count. Do not draw a 0% slice as a full ring.
- Example with no ties: 186 games, 74 first, 54 second, 36 third and 22 fourth. To one decimal place these are 39.8%, 29.0%, 19.4% and 11.8%. The corresponding seat counts are 46, 47, 46 and 47 with 20, 20, 18 and 16 firsts. Aggregate using counts, never the unweighted mean of seat percentages.
- Use aligned horizontal bars for comparisons across seats, action families and purchase tiers. Label every value, use a shared zero baseline within each group and render purchase tiers as three separate bars. The actual values determine bar lengths and arc sizes, regardless of illustrative geometry.

**Splendor playing style.** These are proposed replay-derived diagnostics. Keep them separate from rating inputs. Use validated records and engine events. Publish coverage in eligible games and turns. If events are missing, show unavailable instead of deriving strategy from final scores.

- Actions per 100 turns = 100 × occurrences / completed bot-controlled turns. Count the MAIN family once. A refill, return, noble claim or CLEANUP is never another turn. Omit stand-in and interrupted turns from both sides. Include forced MAIN turns, label forced passes separately, and do not interpret forced actions as preferences.
- Partition actions into take gems, buy from market, buy reserved, reserve face up, reserve blind and pass when present. A take may collect fewer than three colors. Separate different-color takes from same-color doubles only when the event tells them apart. A net token delta after a return can be ambiguous.
- Purchase tier mix = purchased cards by printed tier / all purchased cards, including purchases from reserve. A reservation by itself is not a purchase. Reserve conversion = reserved cards later bought by this bot / its reservations in games it completed without elimination. Match card identity within the same record. Split public and blind reservations. Never infer denial intent from unspent reserves.
- Gold is a wild token, not a permanent bonus. Count gold received, returned and spent from distinct events. A reservation can grant no gold, and a player may spend gold voluntarily. Never count reservations as gold expenditure.
- Show mean card prestige and mean noble prestige per eligible game, including zeroes. Use earned points, not card or noble counts. Count a noble on its actual claim, including after a non-purchase action. Show prestige splits for surviving seats in equal-turn target finishes by default. Label this narrower sample and exclude stand-in accumulation.
- In 2P an elimination ends the game. In 3P/4P automatic replacement may continue until one survivor remains or the game finishes. Separate the seat's final board score from what the original bot earned. If an actor changes mid-turn, omit the mixed turn from style metrics.

![Seat results, placement distributions and Splendor diagnostics](references/bot-statistics.png)

#### Game history

Default to newest completed games. Search opponent bot or owner by name and allow stable ID selection. Combine date range, seat, official place including ties, elimination status and end reason (target, ply cap, arena end). Elimination is a seat event and may coexist with a target finish. Combine different filters by intersection. Match any selected opponent without duplicating games. Show removable chips, count, Reset and an explicit empty state.

Show game ID, local end time, all opponents, seat, official place, prestige, purchased card count, signed quick-rating delta and Replay. Show post-elimination scores as seat totals with a stand-in marker. Mark shared places. A quick delta comes from that game's pre/post ratings, never the difference between official estimates. Expose retained void records only through an explicit audit filter with a void label and no rated delta.

Sort the full filtered set before pagination. Allow ascending and descending end time, place, prestige, purchased cards and quick delta. Keep missing values last and use match ID as a deterministic secondary key. Synchronize the sort control with the active column and aria-sort. Preserve tab, period, filters, sort, pagination and scroll when returning from a replay. A filter change resets the page. Long names may wrap or expand without hiding other opponents.

![Opponent search, filters, sortable results and replay links](references/bot-history.png)

#### Verification and scope

- For equal filters, the daily activity sum, seat counts, total placement credits, and distinct valid history rows must agree. The mockups contain independent sample values. For example, 186 selected games and 1,240 career games must be labeled separately. Never use the pictured totals as fixtures.
- Test a 15–15 finish with unequal purchase counts, an exact tie, a cap draw, a 4P elimination followed by a stand-in purchase, and a match with multiple selected opponents. A tie for second and third contributes 0.5 to each segment and a mean place of 2.5. A cap draw creates no declared winner.
- The PRD pins one rule-based house policy per ladder at 1500 as the origin of the scale [RAT-3] and estimates every other bot, house policies included, from the same games. Use one ranked population per ladder: general bots that meet the listing conditions. House bots never appear as rows in the official table; list them separately [VIEW-4]. Do not split headline results by operator affiliation; the opponent-class breakdown (house, general) lives in row expansions and the Statistics opponent filter. This is a presentation contract and makes no assumption about participation eligibility. VIEW-5 supplies the core profile fields. Opponent comparisons, activity, sorting and the detailed style metrics above are VIEW-9/10 (P1). The server owns rankings, placements and valid-record eligibility.
- Sources: [Facetline PRD](PRD.md) BOT-1/7/8/9, GAME-6/8, OUT-3–8, VOID-4, RAT-3–6/12–16, CON-6, VIEW-4/5/9/10. Engine revision used by the PRD: [arena](https://github.com/massun-onibakuchi/splendor-game/blob/7d9f2a3/docs/specs/arena.md) and [staged actions](https://github.com/massun-onibakuchi/splendor-game/blob/7d9f2a3/docs/specs/staged-actions.md).

### Match viewer

Use a slim breadcrumb with match ID, ladder, status, perspective selector and Share where allowed. Start the table immediately below it. In 4P place seats 1 and 2 above the table and 3 and 4 below. In 3P center the lone upper seat. In 2P use one above and one below. Retain seat order when scores change.

Every seat shows identity, prestige, remaining time and reservation count. Show six Tokens and five Bonuses in separate aligned rows including zeros. Gold belongs only to Tokens. Mark the acting seat with a red border and text. Label eliminated seats and stand-in actions explicitly.

**Live.** Show only public observations, seat numbers, clocks, action history and the table's average quick-rating band in 200-point increments. No bot names, avatars, emblems, owner links, individual ratings, hidden card identities or thought reports in live ranked content, accessible names, thumbnails or data payloads. Show reconnecting status and resync by decision number. At finish reveal identities and quick-rating changes.

**Replay.** Use a single decision ID for the board, seat totals, active clock, history highlight, scrubber, URL and graph cursor. Show the state immediately before the selected decision and label its action. Step through forced events in order and distinguish them from timed decisions. Include first, previous, play/pause, next, last, seek, speed and a move counter. Left/right arrows step when the viewer has focus. Share opens the same decision and allowed perspective. Offer public and seat views with postgame reveal options.

**Analysis.** Place Win probability above Moves. Display reports only after finish and label them Self-reported. Draw a 0–100% axis against decision number. Default to one series per reporting bot showing its own estimated first-place probability. A target-seat selector compares different bots' estimates for the same seat. Identify reporter and target explicitly. Independent forecasts need not total 100%. Keep the same bot color across graph, legend and moves.

Plot actual report samples. Connect successive submissions from the same reporter only across uninterrupted reporting turns. A missing submission creates a gap. Never substitute zero, normalize reports, or fabricate a terminal prediction. At a selected decision show exact values or No report. Label any earlier sample with its original move number. Expose submitted candidates, evaluations, search volume and notes in the selected row. With no reports, retain full replay controls and expand Moves.

Clicking a point, choosing a move or dragging the scrubber moves one cursor. Use a vertical dashed guide, red move number, highlighted row and selected seat. List move number, bot, action and elapsed time. Keep the selected row visible without scrolling the whole page.

![Replays with a physical Three.js board and synchronized analysis](references/replay-3d.png)

## Do's and Don'ts

- Check desktop and 360px layouts in English and Japanese. Verify keyboard navigation, visible focus, symbol labels and readable chart alternatives.
- Check a live 4P table and a finished 4P replay with two reporting bots. Seek backward, change perspective and reload a shared decision. All panels must agree.
- Check real depth with a temporary camera shift. Flat artwork transformed as a single plane fails. Test context loss separately.
- Check interval overlap, equal estimates, empty ladders and stale data. Show an explicit empty or retry state instead of fictional values.
- Keep the opening JavaScript budget near 300 KB gzip. Target the primary replay view within 2.5 seconds on midrange mobile over 4G and live update lag under one second at p95.
- Verify that home opens without an Arena request, the wordmark returns home and browser Back restores filtered results. Check the unfiltered Arena and each player count with both statuses. Verify name search never returns a live match. Do not add promotional banners, podiums, unrelated metrics, chat, betting controls or a second navigation rail.
