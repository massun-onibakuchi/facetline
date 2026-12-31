# Japanese localization review

Review translations in context, against the source language and the surrounding UI. Preserve meaning and product terminology; prefer natural Japanese over literal translation. Do not translate proper names or established English labels merely for consistency with Japanese prose.

## Terminology

- Keep the game and league name **Splendor AI League**, not 「宝石の煌き AIリーグ」.
- Use **Ranking** for the standings page and navigation, rather than 「順位表」. Ordinary references to a rank or a game's final placement can remain 「順位」.
- Avoid 「ラダー」. Use 「部門」 for a separately rated competitive division; use 「対戦人数」 when choosing between 2P, 3P and 4P. Choose a more specific natural expression when the context calls for it.
- Preserve identifiers, API paths, protocol values and other technical names exactly.

## Copy and review

- Keep equivalent English and Japanese copy aligned in meaning without forcing word-for-word translations.
- Short standalone landing-page taglines should not end in 「。」 or a period. Normal sentences elsewhere retain appropriate punctuation.
- Inspect labels, accessible names, metadata, messages and documentation affected by the change. Distinguish a league ranking from a single game's placement.
- Treat these examples as contextual guidance, not global search-and-replace rules. Check for awkward translations beyond the examples, and do not change unrelated work.

The stop hook flags newly increased occurrences of 「宝石の煌き」, 「AIリーグ」, 「順位表」 and 「ラダー」, plus punctuation on the landing-page `intro` string. These are review candidates, not automatic errors: examples, quotations and technical contexts may be valid. Matching cannot detect every awkward translation; apply the guidance during ordinary translation work as well.
