package twomillionbc

import "github.com/slotopol/server/game/slot"

const (
	Edl = 175.0
	Ddl = 5625.0
)

var MgLion = slot.MiniGame{
	ID:   dlbn,
	E:    Edl,
	D:    Ddl,
	Line: true,
	Name: "lion",
}

// len = 26, E = 175, D = 5625
var DiamondLion = [...]float64{
	50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 150, 160, 170, 180, 190, 200, 210, 220, 230, 240, 250, 260, 270, 280, 290, 300,
}

func DiamondLionSpawn(rng *slot.Rand, bet float64) float64 {
	var mult = DiamondLion[rng.N(len(DiamondLion))]
	return bet * mult
}

func CalcDiamondLion() (µ float64, D float64) {
	var N = float64(len(DiamondLion))
	var S, Q float64
	for _, v := range DiamondLion {
		S += float64(v)
		Q += float64(v * v)
	}
	µ = S / N
	D = Q/N - µ*µ
	return
}
