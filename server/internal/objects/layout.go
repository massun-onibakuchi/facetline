package objects

import "strconv"

// Practice is what the names of a practice game's files begin with, in the private bucket.
const Practice = "practice/"

// RecordKey and the like name a game's files, as api/openapi.yaml publishes them.
func RecordKey(game int64) string  { return "records/" + strconv.FormatInt(game, 10) + ".json" }
func ReplayKey(game int64) string  { return "replays/v1/" + strconv.FormatInt(game, 10) + ".json" }
func ReportsKey(game int64) string { return "reports/v1/" + strconv.FormatInt(game, 10) + ".json" }

// CatalogKey names a card catalog by its SHA-256 in hexadecimal digits.
func CatalogKey(sum string) string { return "catalogs/" + sum + ".json" }
