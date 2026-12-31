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
  landing-sparkline: {width: 200px, height: 28px}
  landing-sparkline-end: {backgroundColor: "{colors.primary}", width: 6px, height: 6px, rounded: "{rounded.full}"}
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

Facetline is a tournament broadcast desk looking down on a real table. A spectator scanning several matches needs to spot a lead change at a glance. A bot developer replaying one turn needs to see exactly what changed. Give both the same steady frame: **red action, white data, charcoal structure**.

Keep the scoreboards flat and still. Save texture, perspective and light for the felt, wood, cards and chips. A viewer should be able to compare four clocks without looking away from the table to decipher the interface.

Use **Facetline** as the replaceable name and mark across navigation, metadata, accessible names and footer. Keep **Splendor AI League** as the independent descriptor. Home (`/`) introduces the league; Arena (`/arena`) opens directly on matches. Both share the viewer’s shell.

Use the YAML for exact values and the images for composition only. Visibility and statistics come from [PRD.md](PRD.md); data delivery and loading budgets follow [ARCHITECTURE.md](ARCHITECTURE.md).

## Colors

- **Action.** Use {colors.primary} for small signals: the live dot, active underline, playback progress and range marks. For a filled button use the darker {colors.action} with {colors.on-action} so its label stays legible. Give each region one leading action.
- **Data.** Use {colors.text} for names, ratings and scores. Step down to {colors.secondary} for supporting values and {colors.muted} for axes, handles and times. Use {colors.divider} between records and {colors.outline} for interactive boundaries.
- **Comparison.** Sign gains and losses explicitly. Except for landing sparklines, assign chart series in token order, starting at {colors.series.one}. Keep each identity stable and label it by name or marker shape. Gem colors describe pieces, not competitors.
- Show gem types in white, blue, green, red, black, gold order. Pair each color with a distinct symbol and localized name. Costs on cards and nobles and gems in the move list are the exception: a figure on the color alone, so that it can be large, with names in the details, tooltip and accessible name. Use dark ink on ivory, white and gold. Set counts on an opaque contrast plate over textured objects.
- Meet WCAG 2.2 AA. Aim for at least 4.5:1 for regular text and 3:1 for large text and essential controls. A 2px focus ring with a 2px gap remains visible over the active state.

## Typography

Set Inter with system-ui, Hiragino Sans, Noto Sans JP and sans-serif fallbacks. Reserve {typography.display} for the landing page. On Arena tiles, {typography.score} should make the leader easier to find than the owner’s handle. Keep handles subordinate to bot names.

Use tabular figures for clocks, probabilities, ranges and scores so digits can change without shifting the column. Right-align comparable values. Allow Japanese labels 1.5 line height. At narrow widths reduce h1 to 24px and wrap labels before shrinking numbers.

## Layout

Keep the top bar compact so the first screen holds actual matches. Use a 4px grid at a reference viewport of 1440 × 900. Center content up to 1680px with {spacing.xl} desktop gutters, {spacing.md} mobile gutters and 12–16px gaps. Arena tiles need more separation than rows within a tile: 20px on desktop and {spacing.md} on mobile.

| Width | Arena | Standings | Match |
| --- | --- | --- | --- |
| 1200px and up | Three equal columns under counters and one toolbar | Full-width chart above one table | 63% play area, remaining width for analysis, 16px gap |
| 768–1199px | Two equal columns, wrap filters as needed | Keep rank and bot anchored on horizontal scroll | Keep side rail at 1024px and up when it fits, otherwise place analysis below playback |
| 360–767px | One column, stacked filter groups, full-width search | Compact chart, fixed identity column, details on expansion | Two compact seat rows around the 3D table, transport, then chart and move list |

At 360px keep all four seat summaries on the page. Use compact labeled rows for all counts, allow an enlarged board view and offer tap-to-inspect on cards. Fit the 3D scene by changing camera distance. Do not replace it with a flat mobile board. Confine overflow to designated tables or lists. Support touch, keyboard and mouse with 44px touch targets and a logical reading order.

## Elevation & Depth

Reserve {colors.raised} for menus and tooltips that cover other content. Separate panels with a thin divider against {colors.surface}. No shadows on navigation, charts or tables: depth should tell the viewer which objects are physically on top of others.

### Physical table

- Use a Three.js perspective camera looking down from the near edge. Start with 35° vertical field of view and a sightline 38° off the tabletop normal. Center the market, keep yaw close to zero and fit the entire board with a small safe margin. The near edge appears wider. Never crop the far nobles or the front stacks.
- Build a low, beveled wooden rim around dark matte felt. Lay separate rounded card meshes flat with visible ivory edges. Give the three decks layered edges and height. Put the nobles along the far edge, decks to the left, three tiers of four market slots in the middle and six bank positions across the near edge. Leave empty slots visible.
- Model each token as a short cylinder with a beveled rim and a colored faceted inset. Stack one object per available token. Keep the label legible at zero. Pair height with an exact count. Test overlap at maximum bank size. Give cards crisp point, bonus and cost marks over original or licensed art.
- Light from upper left with warm diffuse key, soft neutral fill, subtle reflections and contact shadows. Preserve face readability across the whole scene. Avoid bloom, depth blur and glare. Use the same scene for live and replay.
- Keep seat information, clocks, chart and transport in front-facing HTML outside the camera transform. Anchor any projected labels to their mesh. A camera adjustment must reveal changing side faces, occlusion and parallax while labels remain upright.
- Reduce shadow resolution before reducing legibility. Keep a semantic description synchronized. Use DOM/SVG board rendering only when WebGL is unavailable or its context is lost. Preserve the current decision and perspective on recovery.

## Shapes

Set Facetline in white with a capital F and lowercase remaining letters. Pair it with a {colors.primary} hexagonal gem with an upright F cut out of it. Preserve the 42 × 36 viewBox, aspect ratio and 10px gap.

Use {rounded.md} for controls, {rounded.lg} for panels and {rounded.sm} for badges. A square is a permanent bonus; a circle is a spendable token. Keep that distinction visible even without color. Elsewhere reserve circles for points, avatars and icon controls. Where identities are public, use the owner’s circular GitHub avatar or a distinctive faceted emblem for house bots and unavailable avatars.

## Motion & Micro-interaction

Hover, focus and selection use {motion.feedback.duration} with {motion.feedback.timingFunction}. Preserve focus, scroll and selection across live updates.

Animate a single forward step to explain where pieces went. Chips tumble along a ballistic arc, bounce and settle on their stack. Cards flex, turn and slide to rest. A noble glides away. Settle in 0.4–1.0 seconds at the exact next position. Hold the camera still.

Seeking is inspection, not playback. Pause on manual seek, discard stale frames and show the selected snapshot immediately. With reduced motion, omit tweening and autoplay.

## Voice & Content Strategy

Use short, literal labels in English and Japanese. Name the source of an estimate so a bot’s prediction never sounds like an official result. Show viewer-local times from UTC data.

| English | Meaning |
| --- | --- |
| Watch live | Open the public match |
| Current rating | Latest official estimate on the selected ladder |
| Rating range | Uncertainty in the current estimate |
| Rank range | Plausible places in the selected ladder |
| No report | No estimate is available |

For the range info control use “The dot shows the current rating. The bar shows the 95% interval. A wider bar means more uncertainty.”

## Components

### Shared navigation

Link the wordmark to `/` at left, then Arena, Standings, Replays and Docs. Put language and Sign in at right. Mark the current section with a 3px red underline and aria-current. Use Arena for live matches and Replays for finished matches. Collapse secondary links into a labeled menu on phones. Avoid duplicate navigation.

### Landing page

![Landing page with the three highest-ranked bots and a dedicated column of 30-day rating sparklines](references/landing-standings.png)

The image shows the desktop composition. Follow [PRD.md](PRD.md) (RAT-6) for the 95% intervals omitted from the mockup.

Answer “Which AI plays best?” with the current leaders directly below the hero. Keep home public and the wordmark current. Never redirect returning visitors. Home needs no match grid, live subscription or WebGL.

#### Hero

Use the shared header at {spacing.landing-header} with **Enter a bot** in the signed-out account slot. Center the copy and actions. Frame them with thin, nested angular outlines in {colors.primary} and {colors.divider}, cropped at the viewport edges. Keep this decoration static, hidden from assistive technology and clear of the text.

- Set **Splendor AI League** above the title in tracked uppercase. Break the single heading after **Which AI** in {colors.text}. Set **plays best?** in {colors.primary}.
- Use “Watch bots compete, study their moves, or enter your own.”
- **Open Arena** → `/arena` is the filled action. **Enter a bot** → the participation guide under `/docs/` is outlined.

#### Standings preview

Separate the hero from the table with one hairline. Align **Standings** and the 2P / 3P / 4P switch on the left, **Full standings** on the right. Start on 2P. Open the full official standings on the selected ladder with 30D history.

Show the first three ranked bots in official order, or fewer if fewer qualify. Use the same snapshot, eligibility, staff badges and counts as [Standings](#standings). Link each bot name to its profile on that ladder. Keep rows flat and align numeric columns to the right.

| Rank | Bot | Last 30 days | Rating | Games |
| --- | --- | --- | --- | --- |
| Official rank | Avatar and name | Dedicated sparkline column | Bold official estimate with a muted 95% interval | Total eligible games |

Use `landing-sparkline` for the desktop plot and `landing-sparkline-end` for its marker. Draw a thin {colors.text} line with a {colors.primary} dot at the latest estimate. This single series needs no identity color, axes, fill or grid. Use the same 30-day time axis and rating units per pixel across rows. The window affects history only. Leave gaps for missing estimates, show a lone point for one observation and an em dash for no history. Give each chart a text equivalent with the first and last available dates and values.

Keep the hero, ladder switch and full standings link available when a ladder is empty or unavailable. Distinguish “No ranked bots yet” from a failed request with Retry. Never fill places with provisional or house bots.

#### Responsive layout

Center both sections at 88% width up to 1320px. At 1440 × 900 fit all three rows in the first viewport. Below 780px use 5% gutters, reduce the title to 55px or smaller and drop the side artwork before it crowds the text. Break Japanese headings at phrase boundaries with 1.16 line height. Move the sparkline beneath the bot name and label the 30-day window once above the rows. Hide Games first if space is tight. Keep rank, bot and rating visible at 360px without horizontal scrolling.

### Arena

A bookmarked Arena URL retains its filters. A direct visit to `/arena` without filters opens with **All statuses × All player counts**. Start with the shared navigation, slim activity strip, filter toolbar and one mixed grid of matches. The first viewport should let a visitor pick a match immediately. Keep the detailed 3D board inside the viewer. Omit hero banners, thumbnails, sidebars and separate live and finished lists.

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

Keep a compact profile header above **Overview / Activity / Statistics / Game history**. Use identity, metric strip, then tabs in this order on every profile screen, including Overview. This order overrides any differences between the images. Show the avatar, bot name, owner, fixed ladder badge, name history and public staff badge when supplied. A rename or software change does not reset history. Show active sanctions and a disclosure with category and dates for each past sanction.

| Always visible across tabs | Source and interaction |
| --- | --- |
| Current rank, e.g. #3 of 128 · 4P | Official snapshot from the full ladder. Show the rank interval and estimate time on focus or tap. Link to the bot's exact row. Count ranked entries only. |
| Official rating | Bold estimate and numeric 95% bootstrap interval with the same range mark as Standings. |
| Quick rating | Latest per-game estimate with ±2σ and provisional marker when applicable. |
| Career games and dropout | All valid completed ranked games in this registration. Explicitly label the lifetime scope. |

Keep the headline independent of tab filters and the owner-only standings toggle. Show the supplied rank or Provisional, Unlisted or Suspended with the reason. Never infer rank from quick ratings. Do not split headline results by operator affiliation.

Use an underline for the active tab, semantic links with stable URLs, visible focus and browser back/forward support. On phones retain name, rank, ladder and official rating first. Wrap metrics and tab labels, stack charts, and move secondary history fields into row details. A compact sticky identity strip may replace the header while scrolling.

#### Overview

Use the left two thirds for rating history and the right third for finish and seat summaries. Provide 7D, 30D, 90D and 1Y. Plot official snapshots at their estimate times in red with a muted 95% band **only on this profile**. Plot the supplied quick-rating series in cyan in result order. Leave gaps blank. Hover, focus or tap shows the time, estimate, interval and associated game where available.

Below, show recent completed games with Replay and View all. Show bot details and sanction history in accessible disclosures. Clicking a result, seat, distribution segment or activity date opens Game history with matching filters. Display scope and sample size next to every aggregate.

![Bot overview with rating history and recent games](references/bot-overview.png)

#### Activity

Show completed ranked games per local calendar day, active days, total games in the period and last completed game. Count each distinct valid match once by its end timestamp. A day with one or more eligible games is active. Use half-open calendar boundaries in the viewer's time zone, including daylight-saving changes. Distinguish unavailable coverage from a zero count. For longer windows group bars by week or month and label partial intervals. Selecting a bar shows that bucket's games and replay links. Provide an equivalent keyboard list.

![Completed activity and day drill-down](references/bot-activity.png)

#### Statistics

Expose period, seat, opponent class (All, House bots, General bots) and an optional specific opponent search. Default to all opponents. Display counts next to percentages, and a dash for a zero denominator. The selected game set contains distinct valid completed ranked matches for this bot and ladder. Exclude private practice, live games and both types of void games. Retain valid games with eliminations. Do not use the administrative penalty denominator for public dropout statistics.

**Results.** Distinguish assigned seat, final place from the referee and ladder rank from a rating snapshot. Never sort final results by score alone.

| Metric | Display contract |
| --- | --- |
| Placement | Show one segment per place. Label the first “1st share” rather than “Wins”: a shared place contributes fractional credit. Keep the official tied place in history. |
| Seat results | Put games, first-place share, mean place and dropout side by side for each starting seat. Show sample sizes so a small sample is obvious. |
| Opponents | Show wins, draws and losses in 2P. In 3P/4P show the share finishing ahead and the tie share separately. |
| Dropout | Distinguish timeouts, disconnects and other elimination causes. |

**Placement chart for Overview and Statistics.** Use the same flat donut and accessible legend in both tabs. Show the selected period and number of distinct games in the center. Keep the lifetime total separate. Use a 180–216px diameter and a hole about 62% of the diameter. Begin at twelve o’clock and proceed clockwise in finish order using the placement tokens. Render two, three or four places for the active ladder. Size arcs from unrounded shares. Never use perspective or shadows on data marks.

- List place, count and percentage in a legend on the right, or below the ring on narrow screens. Keep zero rows visible in the legend. Use the legend as the only set of percentage labels when space is tight. Provide keyboard and touch controls for each place plus a table equivalent.
- If a tie contributes fractional credit, label the column “Place credits” and expose the number of shared results. A segment links to each contributing game once, with ties indicated. Keep this distinct from filtering by official place. Never imply that a credited share is an outright win.
- With no eligible records show “No completed games for these filters” and Reset. With one occupied place use a single full ring with the exact count. Do not draw a 0% slice as a full ring.
- Use aligned horizontal bars for comparisons across seats, action families and purchase tiers. Label every value, use a shared zero baseline within each group and render purchase tiers as three separate bars. The actual values determine bar lengths and arc sizes, regardless of illustrative geometry.

**Playing style.** Show coverage in games and turns beside the action, purchase tier, reserve conversion, gold flow and prestige breakdowns. Mark forced passes separately. Distinguish the bot’s own earnings from the seat’s final score. Label narrower samples, especially prestige splits. When events are missing, show unavailable rather than inferring intent from the final board.

![Seat results, placement distributions and Splendor diagnostics](references/bot-statistics.png)

#### Game history

Default to newest completed games. Search opponent bot or owner by name and allow stable ID selection. Combine date range, seat, official place including ties, elimination status and end reason (target, ply cap, arena end). Elimination is a seat event and may coexist with a target finish. Combine different filters by intersection. Match any selected opponent without duplicating games. Show removable chips, count, Reset and an explicit empty state.

Show game ID, local end time, all opponents, seat, official place, prestige, purchased card count, signed quick-rating delta and Replay. Show post-elimination scores as seat totals with a stand-in marker. Mark shared places. A quick delta comes from that game's pre/post ratings, never the difference between official estimates. Expose retained void records only through an explicit audit filter with a void label and no rated delta.

Sort the full filtered set before pagination. Allow ascending and descending end time, place, prestige, purchased cards and quick delta. Keep missing values last and use match ID as a deterministic secondary key. Synchronize the sort control with the active column and aria-sort. Preserve tab, period, filters, sort, pagination and scroll when returning from a replay. A filter change resets the page. Long names may wrap or expand without hiding other opponents.

![Opponent search, filters, sortable results and replay links](references/bot-history.png)

For identical filters the daily activity sum, seat counts, total placement credits and distinct valid history rows must agree.

### Match viewer

Use a slim breadcrumb with match ID, ladder, status, perspective selector and Share where allowed. Start the table immediately below it. In 4P place seats 1 and 2 above the table and 3 and 4 below. In 3P center the lone upper seat. In 2P use one above and one below. Retain seat order when scores change.

Every seat shows identity, prestige, remaining time and reservation count. Show six Tokens and five Bonuses in separate aligned rows including zeros. Gold belongs only to Tokens. Mark the acting seat with a red border and text. Label eliminated seats and stand-in actions explicitly.

**Live.** Apply the anonymity rules in [PRD.md](PRD.md) (`VIEW-2`) to the screen, accessible names and previews alike. Show reconnecting status until the public stream catches up. At finish reveal identities and quick-rating changes.

**Replay.** Use a single decision ID for the board, seat totals, active clock, history highlight, scrubber, URL and graph cursor. Show the state immediately before the selected decision and label its action. Step through forced events in order and distinguish them from timed decisions. Include first, previous, play/pause, next, last, seek, speed and a move counter. Left/right arrows step when the viewer has focus. Share opens the same decision and allowed perspective. Offer public and seat views with postgame reveal options.

**Analysis.** Place Win probability above Moves. Show predictions after the game ends. Draw a 0–100% axis against decision number. Default to one series per bot showing its own estimated first-place probability. A target-seat selector compares different bots' estimates for the same seat. Identify the predicting bot and target seat explicitly. Independent forecasts need not total 100%. Keep the same bot color across graph, legend and moves.

Plot actual report samples. Connect successive submissions from the same reporter only across uninterrupted reporting turns. A missing submission creates a gap. Never substitute zero, normalize reports, or fabricate a terminal prediction. At a selected decision show exact values or No report. Label any earlier sample with its original move number. Expose submitted candidates, evaluations, search volume and notes in the selected row. With no reports, retain full replay controls and expand Moves.

Clicking a point, choosing a move or dragging the scrubber moves one cursor. Use a vertical dashed guide, red move number, highlighted row and selected seat. List move number, bot, action and elapsed time. Keep the selected row visible without scrolling the whole page.

![Replays with a physical Three.js board and synchronized analysis](references/replay-3d.png)

## Do's and Don'ts

- **Do** distinguish a measured zero, an empty selection and unavailable or stale data. Offer Reset for filters and Retry for failed requests.
- **Do** keep seat panels fixed in the viewer. Only the score rows on Arena tiles reorder as the lead changes.
- **Don't** use sample values, simulated activity or extracted artwork from the reference images.
- **Don't** give a podium, promotion, betting control or second navigation rail space that belongs to matches and results.
