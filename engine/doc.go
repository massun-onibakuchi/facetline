// Package engine is the one authority on a Facetline game: the rules, the legal moves, what each
// seat may see, the clocks, eliminations, placements and the record of a refereed game.
//
// It does no I/O, starts no goroutines and never reads a clock or a random source of its own:
// callers pass the time and the randomness in. State and everything it holds are plain values, so
// copying a State is how a search branches, and none of State's operations allocates.
//
// The package implements the rulesets facetline-splendor-2p-v1, -3p-v1 and -4p-v1. A change of
// behaviour is a new ruleset in a package of its own: records name the ruleset they were played
// under and must replay to the same result forever.
package engine
