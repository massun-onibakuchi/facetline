# Handoff: Gemgate PRD

Status as of 2026-12-21. The next step is waiting on a user decision (see "Open decision").

## Task

Define the product spec (PRD) for Gemgate, a persistent arena where remotely hosted Splendor AI bots play ranked games, satisfying `CONCEPT.md`. The user is the product owner; the assistant owns the design and edits the docs. The user writes in Japanese (sometimes romaji); reply in Japanese. `PRD.md` is written in Japanese.

## Files and repos

| Path | State |
| --- | --- |
| `~/dev/gemgate/` | Canonical repo and working directory. Remote `origin` = `github.com/massun-onibakuchi/gemgate` (private). `CONCEPT.md`, `PRD.md`. HEAD `68457fff71`, not pushed. This `HANDOFF.md` is uncommitted. |
| `/tmp/sg-full` | Shallow clone of the canonical engine `massun-onibakuchi/splendor-game` at `7d9f2a3` (C++, GPL-3.0). Re-clone if missing. |

The docs were first written in `~/dev/gem-arena/`, which the user is deleting. Do not reference or expect it; all work happens in `gemgate`. The user asked for commits explicitly each time, and never asked for a push.

Commit with the eval `commit` namespace (`d = await commit.draft(); await d.commit(subject, [body])`), not `git add`/`git commit`.

## Fixed premises (from the user; do not reopen)

- Bot developers may be malicious.
- Canonical game truth is the C++ `Referee` and `match_placements` in splendor-game. The production server is Go and must not reimplement rules, clock or placements.
- Compute differences are out of scope; developers bring their own machines.
- Fischer clock. MAIN and CLEANUP share one turn's clock; the increment is added once, only on turns that involve a decision.
- Games over WebSocket (WSS in public); developer management API is REST.
- 2P, 3P and 4P all ship in P0, with queue, ranked games, leaderboard and rating separated per player count.
- GitHub OAuth is mandatory; one GitHub account maps to one account.
- Target clients: Windows/macOS/Linux/iOS/Android; Firefox/Chromium/Edge/Safari.

## User decisions made during the session

- Draw-seeking via the ply cap is not a concern with the engine's current default: the leader almost always wins before a stall reaches the cap. Recorded as threat T14 and in [LAD-5].
- Server source code will be published ([OPS-4]).
- Version labels and "comparison with past versions" are removed from both documents.
- Challenge mode (naming an opponent) is removed from both documents. Game types are ranked and practice only.
- Developers will keep updating a bot under the same token. The rating design must assume this ([BOT-7]).
- Rating history graph is P0 ([VIEW-5]).

## Key design decisions in `PRD.md` (assistant's calls; all numbers are unmeasured initial values)

- Requirements carry IDs such as `[RAT-5]`; 135 IDs, sequential per prefix.
- Bot belongs to one ladder; 3 bots per ladder per account; ranked play needs a GitHub account at least 30 days old.
- Time control 120 s + 3 s, same for all ladders. Ply cap 160/240/320 (80 turns per seat). The engine has no single default constant: 160 is used for 2P everywhere, host tests scale by seats, the benchmark uses flat 160. The 3P/4P values are the assistant's reading and were flagged to the user.
- Elimination (timeout, 30 s disconnect on own turn, 3 illegal submissions, disqualification): 2P ends immediately; 3P/4P continue with a uniform-random stand-in. The game stays rated; eliminated seats rank below all others.
- Ranked games are anonymous until the game ends; no resign, no abort; waiting bots are not listed.
- Matchmaking: band widens with wait; house bots fill after 20 s; same owner never shares a table; owner pair capped at 30 games per 24 h.
- Two ratings per ladder: live (Weng–Lin Plackett–Luce, per game, used for matchmaking) and official (batch Plackett–Luce over the last 14 days, hourly, 95% interval, used for the leaderboard). Listing needs 100 games in 14 days and 10 in the last 7.
- Penalties: automatic per-bot cooldowns escalating to re-validation; account-level sanctions decided by humans (void games, recompute, suspend 7 d / 30 d / permanent).

## Current state: rating review received, nothing fixed yet

A reviewer subagent audited chapters 6.3, 6.4, 7, 8, 9, 10. Verdict: not acceptable as is. 19 findings. `PRD.md` has not been changed in response.

Critical:

1. Disconnected match graph leaves the official scale undetermined; groups that never meet house bots are placed near 1500 by the prior alone. ([RAT-3] [RAT-5])
2. A bot can be listed from house-bot games only; the "caps near the strongest house bot" claim in T9 is false. ([MM-10] [RAT-5])
3. Batch fit treats a bot as one strength per window. If B is swapped to a stronger build after losing to A, A's official rating rises retroactively. Exploitable by colluders; also happens with honest updates. ([BOT-7] [RAT-5])

Major:

4. Tie handling in Plackett–Luce is undefined; implementations would disagree. ([RAT-1])
5. Fixing the house-bot mean does not hold the scale when house policies are replaced. ([RAT-3] [BOT-8])
6. "Same scale" for live and official is not a computation rule. ([RAT-2])
7. Concurrent games of one house policy make live recomputation order ambiguous. ([BOT-8] [RAT-8])
8. The "rating reset" sanction contradicts "rating is a pure function of valid games". (10.2 vs [RAT-8])
9. After voiding, the refund is not exactly the points lost, and past displayed deltas diverge. ([RAT-8] [RAT-9])
10. The stand-in can reach 15 points and fix the survivors' order; uniform random is not neutral. ([OUT-5])
11. T4's "quitting means last place" is wrong: with two seats already out in 4P, the leader can drop out, take 2nd and hand 1st to the last seat. ([GAME-6])
12. The pair cap does not stop a closed group: 4 owners playing 25 games a day for 4 days all get listed. ([MM-3])
13. Running the same program in 3 slots and keeping the luckiest one biases the leaderboard. ([BOT-2], T7)
14. After passing re-validation the "4 eliminations in the last 20" condition still holds, so a clean game can re-trigger the penalty. (10.1)
15. In 2P, a timeout and a disqualification of the other seat at the same instant eliminates both and the disqualified seat ranks first, because `Referee::forfeit` calls `adjudicate` first. ([OUT-3])

Minor:

16. Ordering of sigma floor, provisional threshold and inactivity reset is unspecified. ([RAT-4] [RAT-7] [RAT-11])
17. Prior, 95% interval and rank-range methods are unspecified.
18. Whether void games count toward pair cap, listing and automatic penalties is inconsistent.
19. The table's average rating band lets a player infer the opponent's rating. ([VIEW-2])

Assistant's assessment given to the user: 15 and 11 match the engine source; 8 and 14 are plain contradictions in the PRD text. The rest were not independently verified, but 1, 2 and 3 look sound.

## Open decision (asked, not yet answered)

- How far to fix: all findings per the reviewer's proposals, or a subset.
- Direction for finding 3:
  - time-varying batch model (per-day strength linked by a prior), which rebuilds the official rating; or
  - drop the official rating and keep only the live one, losing interval quality and order independence.
- For findings 1 and 2, the proposed fix adds "games against at least N general owners" and "games against house bots" to the listing condition. Consequence: with few participants, nobody may be listed.

## Next steps

1. Get the user's answer on the open decision.
2. Apply the fixes to `~/dev/gemgate/PRD.md`. Keep IDs unique and sequential; update the threat table (T1–T14), the acceptance mapping in chapter 15 and the risk table in chapter 16 when a requirement changes.
3. Re-run the integrity check: no duplicate, undefined or skipped IDs; section references resolve; no stale numbers.
4. Commit only when asked.

## Working conventions the user has shown

- Terse directives; act on them directly and state any side decisions taken.
- When a `CONCEPT.md` item is dropped, the user wants it deleted from `CONCEPT.md` too, but asks for that explicitly.
- Flag anything changed beyond the literal request so it can be reverted.
- Do not push.

## References

- Engine specs: `/tmp/sg-full/docs/specs/arena.md`, `src/match.cpp`, `src/referee.cpp`, `src/clock.cpp`.
- Borrowed designs: <https://riichi.dev/docs/rating>, <https://riichi.dev/docs/matchmaking>, <https://wdoor.c.u-tokyo.ac.jp/shogi/docs/floodgate/>, <https://sv-ai-arena.dev/>, Lichess playban (`lila/modules/playban`).
