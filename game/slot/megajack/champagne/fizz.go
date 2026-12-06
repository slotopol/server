package champagne

import "github.com/slotopol/server/game/slot"

const (
	Emjc = 168   // Bottle game calculated expectation
	Dmjc = 24136 // Bottle game calculated variance
)

var MgFizz = slot.MiniGame{
	ID:   mjc,
	M:    Emjc,
	D:    Dmjc,
	Name: "fizz",
}

// len = 5, count = 10, avr bottle gain = 68, M = 168
var Bottles = [...]float64{
	10, 10, 20, 150, 150,
}

type WinBottle struct {
	Mult float64 `json:"mult" yaml:"mult" xml:"mult,attr"` // bet multiplier
	Pay  float64 `json:"pay" yaml:"pay" xml:"pay,attr"`    // pay by this cell
}

func ChampagneSpawn(rng *slot.Rand, bet float64) (any, float64) {
	var res [5]WinBottle
	var cash float64

	var p = Bottles
	rng.Shuffle(len(p), func(i, j int) {
		p[i], p[j] = p[j], p[i]
	})
	for i := range res {
		res[i].Mult = p[i]
		res[i].Pay = bet * p[i]
	}
	cash = p[0] + p[1]
	if p[0] == p[1] {
		cash *= 2
	}
	return res, bet * cash
}

func CalcFizz() (µ float64, D float64) {
	var N, S, Q float64
	for i := 0; i < len(Bottles); i++ {
		for j := i + 1; j < len(Bottles); j++ {
			var pay float64
			if Bottles[i] == Bottles[j] {
				pay = float64(Bottles[i]) * 4
			} else {
				pay = float64(Bottles[i] + Bottles[j])
			}
			N++
			S += pay
			Q += pay * pay
		}
	}
	µ = S / N
	D = Q/N - µ*µ
	return µ, D
}
