package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
)

// Colors index every token array. The five gems come first: bonuses, costs and noble
// requirements have no gold.
const (
	White = iota
	Blue
	Green
	Red
	Black
	Gold

	Gems   = 5
	Colors = 6
)

// ColorNames are the names of the colors in the protocol, in index order.
var ColorNames = [Colors]string{"white", "blue", "green", "red", "black", "gold"}

const (
	// None stands for "no card", "no noble" and "no seat" in every one-byte field.
	None = 0xFF

	CardCount  = 90
	NobleCount = 10
	Tiers      = 3
	Columns    = 4
	Slots      = Tiers * Columns
	MaxSeats   = 4

	handLimit    = 10
	reserveLimit = 3
	targetScore  = 15
)

// Card is one development card of the catalog.
type Card struct {
	Tier     uint8 // 1 to 3
	Bonus    uint8 // color of the permanent bonus
	Prestige uint8
	Cost     [Gems]uint8
}

// Noble is one noble of the catalog.
type Noble struct {
	Prestige uint8
	Requires [Gems]uint8
}

// tierStart[t] is the id of the first card of tier t+1; ids are contiguous within a tier.
var tierStart = [Tiers + 1]int{0, 40, 70, CardCount}

// Cards are the development cards by id.
var Cards = [CardCount]Card{
	{1, Black, 0, [5]uint8{1, 1, 1, 1, 0}},
	{1, Black, 0, [5]uint8{1, 2, 1, 1, 0}},
	{1, Black, 0, [5]uint8{2, 2, 0, 1, 0}},
	{1, Black, 0, [5]uint8{0, 0, 1, 3, 1}},
	{1, Black, 0, [5]uint8{0, 0, 2, 1, 0}},
	{1, Black, 0, [5]uint8{2, 0, 2, 0, 0}},
	{1, Black, 0, [5]uint8{0, 0, 3, 0, 0}},
	{1, Black, 1, [5]uint8{0, 4, 0, 0, 0}},
	{1, Blue, 0, [5]uint8{1, 0, 1, 1, 1}},
	{1, Blue, 0, [5]uint8{1, 0, 1, 2, 1}},
	{1, Blue, 0, [5]uint8{1, 0, 2, 2, 0}},
	{1, Blue, 0, [5]uint8{0, 1, 3, 1, 0}},
	{1, Blue, 0, [5]uint8{1, 0, 0, 0, 2}},
	{1, Blue, 0, [5]uint8{0, 0, 2, 0, 2}},
	{1, Blue, 0, [5]uint8{0, 0, 0, 0, 3}},
	{1, Blue, 1, [5]uint8{0, 0, 0, 4, 0}},
	{1, White, 0, [5]uint8{0, 1, 1, 1, 1}},
	{1, White, 0, [5]uint8{0, 1, 2, 1, 1}},
	{1, White, 0, [5]uint8{0, 2, 2, 0, 1}},
	{1, White, 0, [5]uint8{3, 1, 0, 0, 1}},
	{1, White, 0, [5]uint8{0, 0, 0, 2, 1}},
	{1, White, 0, [5]uint8{0, 2, 0, 0, 2}},
	{1, White, 0, [5]uint8{0, 3, 0, 0, 0}},
	{1, White, 1, [5]uint8{0, 0, 4, 0, 0}},
	{1, Green, 0, [5]uint8{1, 1, 0, 1, 1}},
	{1, Green, 0, [5]uint8{1, 1, 0, 1, 2}},
	{1, Green, 0, [5]uint8{0, 1, 0, 2, 2}},
	{1, Green, 0, [5]uint8{1, 3, 1, 0, 0}},
	{1, Green, 0, [5]uint8{2, 1, 0, 0, 0}},
	{1, Green, 0, [5]uint8{0, 2, 0, 2, 0}},
	{1, Green, 0, [5]uint8{0, 0, 0, 3, 0}},
	{1, Green, 1, [5]uint8{0, 0, 0, 0, 4}},
	{1, Red, 0, [5]uint8{1, 1, 1, 0, 1}},
	{1, Red, 0, [5]uint8{2, 1, 1, 0, 1}},
	{1, Red, 0, [5]uint8{2, 0, 1, 0, 2}},
	{1, Red, 0, [5]uint8{1, 0, 0, 1, 3}},
	{1, Red, 0, [5]uint8{0, 2, 1, 0, 0}},
	{1, Red, 0, [5]uint8{2, 0, 0, 2, 0}},
	{1, Red, 0, [5]uint8{3, 0, 0, 0, 0}},
	{1, Red, 1, [5]uint8{4, 0, 0, 0, 0}},
	{2, Black, 1, [5]uint8{3, 2, 2, 0, 0}},
	{2, Black, 1, [5]uint8{3, 0, 3, 0, 2}},
	{2, Black, 2, [5]uint8{0, 1, 4, 2, 0}},
	{2, Black, 2, [5]uint8{0, 0, 5, 3, 0}},
	{2, Black, 2, [5]uint8{5, 0, 0, 0, 0}},
	{2, Black, 3, [5]uint8{0, 0, 0, 0, 6}},
	{2, Blue, 1, [5]uint8{0, 2, 2, 3, 0}},
	{2, Blue, 1, [5]uint8{0, 2, 3, 0, 3}},
	{2, Blue, 2, [5]uint8{5, 3, 0, 0, 0}},
	{2, Blue, 2, [5]uint8{2, 0, 0, 1, 4}},
	{2, Blue, 2, [5]uint8{0, 5, 0, 0, 0}},
	{2, Blue, 3, [5]uint8{0, 6, 0, 0, 0}},
	{2, White, 1, [5]uint8{0, 0, 3, 2, 2}},
	{2, White, 1, [5]uint8{2, 3, 0, 3, 0}},
	{2, White, 2, [5]uint8{0, 0, 1, 4, 2}},
	{2, White, 2, [5]uint8{0, 0, 0, 5, 3}},
	{2, White, 2, [5]uint8{0, 0, 0, 5, 0}},
	{2, White, 3, [5]uint8{6, 0, 0, 0, 0}},
	{2, Green, 1, [5]uint8{3, 0, 2, 3, 0}},
	{2, Green, 1, [5]uint8{2, 3, 0, 0, 2}},
	{2, Green, 2, [5]uint8{4, 2, 0, 0, 1}},
	{2, Green, 2, [5]uint8{0, 5, 3, 0, 0}},
	{2, Green, 2, [5]uint8{0, 0, 5, 0, 0}},
	{2, Green, 3, [5]uint8{0, 0, 6, 0, 0}},
	{2, Red, 1, [5]uint8{2, 0, 0, 2, 3}},
	{2, Red, 1, [5]uint8{0, 3, 0, 2, 3}},
	{2, Red, 2, [5]uint8{1, 4, 2, 0, 0}},
	{2, Red, 2, [5]uint8{3, 0, 0, 0, 5}},
	{2, Red, 2, [5]uint8{0, 0, 0, 0, 5}},
	{2, Red, 3, [5]uint8{0, 0, 0, 6, 0}},
	{3, Black, 3, [5]uint8{3, 3, 5, 3, 0}},
	{3, Black, 4, [5]uint8{0, 0, 0, 7, 0}},
	{3, Black, 4, [5]uint8{0, 0, 3, 6, 3}},
	{3, Black, 5, [5]uint8{0, 0, 0, 7, 3}},
	{3, Blue, 3, [5]uint8{3, 0, 3, 3, 5}},
	{3, Blue, 4, [5]uint8{7, 0, 0, 0, 0}},
	{3, Blue, 4, [5]uint8{6, 3, 0, 0, 3}},
	{3, Blue, 5, [5]uint8{7, 3, 0, 0, 0}},
	{3, White, 3, [5]uint8{0, 3, 3, 5, 3}},
	{3, White, 4, [5]uint8{0, 0, 0, 0, 7}},
	{3, White, 4, [5]uint8{3, 0, 0, 3, 6}},
	{3, White, 5, [5]uint8{3, 0, 0, 0, 7}},
	{3, Green, 3, [5]uint8{5, 3, 0, 3, 3}},
	{3, Green, 4, [5]uint8{0, 7, 0, 0, 0}},
	{3, Green, 4, [5]uint8{3, 6, 3, 0, 0}},
	{3, Green, 5, [5]uint8{0, 7, 3, 0, 0}},
	{3, Red, 3, [5]uint8{3, 5, 3, 0, 3}},
	{3, Red, 4, [5]uint8{0, 0, 7, 0, 0}},
	{3, Red, 4, [5]uint8{0, 3, 6, 3, 0}},
	{3, Red, 5, [5]uint8{0, 0, 7, 3, 0}},
}

// Nobles are the nobles by id.
var Nobles = [NobleCount]Noble{
	{3, [5]uint8{3, 3, 0, 0, 3}},
	{3, [5]uint8{0, 3, 3, 3, 0}},
	{3, [5]uint8{3, 0, 0, 3, 3}},
	{3, [5]uint8{0, 0, 4, 4, 0}},
	{3, [5]uint8{0, 4, 4, 0, 0}},
	{3, [5]uint8{0, 0, 0, 4, 4}},
	{3, [5]uint8{4, 0, 0, 0, 4}},
	{3, [5]uint8{3, 3, 3, 0, 0}},
	{3, [5]uint8{0, 0, 3, 3, 3}},
	{3, [5]uint8{4, 4, 0, 0, 0}},
}

// CatalogJSON is the published form of the catalog. Its bytes are what CatalogSHA256 names.
func CatalogJSON() []byte {
	b := []byte(`{"cards":[`)
	for id, card := range Cards {
		if id > 0 {
			b = append(b, ',')
		}
		b = append(b, `{"id":`...)
		b = strconv.AppendInt(b, int64(id), 10)
		b = append(b, `,"tier":`...)
		b = strconv.AppendInt(b, int64(card.Tier), 10)
		b = append(b, `,"bonus":"`...)
		b = append(b, ColorNames[card.Bonus]...)
		b = append(b, `","prestige":`...)
		b = strconv.AppendInt(b, int64(card.Prestige), 10)
		b = append(b, `,"cost":`...)
		b = appendCounts(b, card.Cost[:])
		b = append(b, '}')
	}
	b = append(b, `],"nobles":[`...)
	for id, noble := range Nobles {
		if id > 0 {
			b = append(b, ',')
		}
		b = append(b, `{"id":`...)
		b = strconv.AppendInt(b, int64(id), 10)
		b = append(b, `,"prestige":`...)
		b = strconv.AppendInt(b, int64(noble.Prestige), 10)
		b = append(b, `,"requires":`...)
		b = appendCounts(b, noble.Requires[:])
		b = append(b, '}')
	}
	return append(b, "]}\n"...)
}

// CatalogSHA256 identifies the catalog in rulesets, records and replay bundles.
var CatalogSHA256 = func() string {
	sum := sha256.Sum256(CatalogJSON())
	return hex.EncodeToString(sum[:])
}()
