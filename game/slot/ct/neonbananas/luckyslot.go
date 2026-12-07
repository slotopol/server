package neonbananas

import "github.com/slotopol/server/game/slot"

// calculation see at generator/prov/ct/neonbananas.lua
const (
	Els = 125.0
	Dls = 65392.857142857
)

var MgSpin1 = slot.MiniGame{
	ID:   lsb1,
	E:    Els * 1,
	D:    Dls * 1,
	Line: true,
	Name: "spin1",
}
var MgSpin3 = slot.MiniGame{
	ID:   lsb3,
	E:    Els * 3,
	D:    Dls * 3,
	Line: true,
	Name: "spin3",
}
var MgSpin6 = slot.MiniGame{
	ID:   lsb6,
	E:    Els * 6,
	D:    Dls * 6,
	Line: true,
	Name: "spin6",
}

// Win multipliers for Lucky Slot
// (this reel helps to increase frequency of Lucky Slot bonuses)
var LuckySlotMult = [...]float64{
	10, 10, 10, 10, 10, 25, 25, 25, 50, 50, 50, 100, 200, 300, 1000,
}

func LuckySlotSpawn(rng *slot.Rand, bet float64, spins int) (any, float64) {
	var cash float64
	var res = make([]float64, spins)
	for i := range res {
		res[i] = LuckySlotMult[rng.N(len(LuckySlotMult))]
		cash += res[i]
	}
	return res, bet * cash
}

// Welford's algorithm
func CalcLuckySlot() (µ float64, D float64) {
	var N, cm, m2 float64
	for _, pay := range LuckySlotMult {
		N++
		var delta1 = pay - cm
		cm += delta1 / N
		var delta2 = pay - cm
		m2 += delta1 * delta2
	}
	µ = cm
	D = m2 / (N - 1)
	return
}
