package engine

import "math/bits"

// Main is the main action a Move makes, or MainNone for a cleanup move.
type Main uint8

const (
	MainNone Main = iota
	Take
	Reserve
	ReserveDeck
	Buy
	BuyReserved
)

// Move answers one decision. Its fields are those of the 16-byte binary form, in order, and
// moves are ordered by those bytes. A field the move does not use holds None (Arg, Noble) or
// zeros (Gems), so equal moves are equal values.
type Move struct {
	Main  Main
	Arg   uint8 // market slot, deck tier or index of the reserved card
	Noble uint8
	_     uint8
	// Gems is the net change of a take, the payment of a purchase, or the tokens a
	// reservation or a cleanup returns.
	Gems [Colors]int8
	_    [6]uint8
}

// Pass is the only move of a seat that can neither take, reserve nor buy. No one is asked for it.
var Pass = Move{Arg: None, Noble: None}

// TakeMove changes the seat's tokens by delta.
func TakeMove(delta [Colors]int8) Move { return Move{Main: Take, Arg: None, Noble: None, Gems: delta} }

// ReserveMove reserves the card in a market slot.
func ReserveMove(slot int) Move { return Move{Main: Reserve, Arg: uint8(slot), Noble: None} }

// ReserveDeckMove reserves the unseen top card of a tier's deck.
func ReserveDeckMove(tier int) Move { return Move{Main: ReserveDeck, Arg: uint8(tier), Noble: None} }

// BuyMove buys the card in a market slot.
func BuyMove(slot int, pay [Colors]int8) Move {
	return Move{Main: Buy, Arg: uint8(slot), Noble: None, Gems: pay}
}

// BuyReservedMove buys the seat's reserved card at index.
func BuyReservedMove(index int, pay [Colors]int8) Move {
	return Move{Main: BuyReserved, Arg: uint8(index), Noble: None, Gems: pay}
}

// CleanupMove returns tokens and names the visiting noble; either part may be absent.
func CleanupMove(discard [Colors]int8, noble uint8) Move {
	return Move{Arg: None, Noble: noble, Gems: discard}
}

// A takeSet is a set of takes, as bits over the list takes. Which takes are legal depends on the
// bank's colors, on how many tokens of each color the seat could return and on the number it may
// end with. Each of these allows a set of takes that can be worked out beforehand, and the legal
// takes are what all of them allow: no search, and the list's order is the moves' order.
type takeSet [8]uint64

var (
	// takes lists every net change a take can make, in move order.
	takes []Move
	// takesPlain[a] are the takes that return nothing when the bank has gems of the colors a:
	// three different ones, or all if there are fewer. takesDouble[f] are the doubles of colors f.
	takesPlain, takesDouble [1 << Gems]takeSet
	// takesOnto[n] end at ten for a seat holding ten less n.
	takesOnto [3]takeSet
	// takesSingles[a] gain one gem only of colors in a, and takesPairs[f] two only of a color in f.
	takesSingles, takesPairs [1 << Gems]takeSet
	// takesWithin[c][n] return at most n tokens of color c.
	takesWithin [Colors][8]takeSet
)

func (s *takeSet) add(i int) { s[i/64] |= 1 << (i % 64) }

func init() {
	// Trying 0, 1, 2 and then the returns from the largest down is ascending order for signed bytes
	// compared as unsigned ones.
	var walk func(c int, delta [Colors]int8, gains, sum int)
	walk = func(c int, delta [Colors]int8, gains, sum int) {
		if c == Colors {
			// A take that returns nothing gains up to three; one that returns ends at ten from
			// eight, nine or ten.
			if plain := delta == positive(delta); plain && sum > 0 || !plain && 0 <= sum && sum <= 2 || sum == 0 && plain {
				takes = append(takes, TakeMove(delta))
			}
			return
		}
		walk(c+1, delta, gains, sum)
		if c != Gold && gains < 3 {
			delta[c] = 1
			walk(c+1, delta, gains+1, sum+1)
		}
		if c != Gold && gains == 0 {
			delta[c] = 2
			walk(c+1, delta, 3, sum+2)
		}
		for back := int8(3); back > 0; back-- {
			if delta[c] = -back; sum-int(back) >= -3 {
				walk(c+1, delta, gains, sum-int(back))
			}
		}
	}
	walk(0, [Colors]int8{}, 0, 0)
	for i, take := range takes {
		ones, twos, sum := 0, 0, 0
		for c, n := range take.Gems {
			sum += int(n)
			switch n {
			case 1:
				ones |= 1 << c
			case 2:
				twos |= 1 << c
			}
			for most := range takesWithin[c] {
				if -int(n) <= most {
					takesWithin[c][most].add(i)
				}
			}
		}
		if sum <= 2 {
			takesOnto[sum].add(i)
		}
		plain := take.Gems == positive(take.Gems)
		for colors := range 1 << Gems {
			if ones&^colors == 0 {
				takesSingles[colors].add(i)
			}
			if twos&^colors == 0 {
				takesPairs[colors].add(i)
			}
			if plain && twos == 0 && ones != 0 && ones&^colors == 0 && bits.OnesCount(uint(ones)) == min(3, bits.OnesCount(uint(colors))) {
				takesPlain[colors].add(i)
			}
			if plain && twos != 0 && twos&^colors == 0 {
				takesDouble[colors].add(i)
			}
		}
	}
}

func positive(delta [Colors]int8) [Colors]int8 {
	for c := range delta {
		delta[c] = max(0, delta[c])
	}
	return delta
}
