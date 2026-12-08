package fortuneteller

import "github.com/slotopol/server/game/slot"

const (
	Ecards = 40.703125
	Dcards = 16128.021240234375
)

var MgCards = slot.MiniGame{
	ID:   cards,
	E:    Ecards,
	D:    Dcards,
	Line: false,
	Name: "cards",
}

const (
	type1 = 1
	type2 = 2
	type3 = 3
	type4 = 4
)

func CardsWin(c1, c2, c3 int) float64 {
	if c1 == c2 && c2 == c3 && c1 == c3 {
		switch c1 {
		case type1:
			return 1000
		case type2:
			return 200
		case type3:
			return 50
		case type4:
			return 20
		}
	}
	if c1 == c2 || c2 == c3 || c1 == c3 {
		switch c1 {
		case type1:
			return 100
		case type2:
			return 20
		case type3:
			return 10
		case type4:
			return 5
		}
	}
	return 5
}

func CardsSpawn(rng *slot.Rand, bet float64) (any, float64) {
	var c1 = rng.N(4) + 1
	var c2 = rng.N(4) + 1
	var c3 = rng.N(4) + 1
	var pay = CardsWin(c1, c2, c3)
	return [3]int{c1, c2, c3}, bet * pay
}

// total = 64, E = 40.703125, D = 16128.021240234375, σ = 126.99614655663524
func CalcCards() (µ float64, D float64) {
	const N = 4 * 4 * 4
	var S, Q float64
	for c1 := 1; c1 <= 4; c1++ {
		for c2 := 1; c2 <= 4; c2++ {
			for c3 := 1; c3 <= 4; c3++ {
				var pay = CardsWin(c1, c2, c3)
				S += pay
				Q += pay * pay
			}
		}
	}
	µ = S / N
	D = Q/N - µ*µ
	return
}
