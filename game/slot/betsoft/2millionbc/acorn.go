package twomillionbc

import "github.com/slotopol/server/game/slot"

const (
	Eacorn = 11.0
	Dacorn = 36.0
)

var MgAcorn = slot.MiniGame{
	ID:   acbn,
	E:    Eacorn / 3,
	D:    Dacorn / 3,
	Line: false,
	Name: "acorn",
}

// len = 12, E = 11, D = 36
var Acorn = [...]float64{
	4, 5, 6, 7, 8, 10, 10, 10, 12, 15, 20, 25,
}

func AcornSpawn(rng *slot.Rand, acornbet float64) (pay float64) {
	var mult = Acorn[rng.N(len(Acorn))]
	return acornbet * mult
}

func CalcAcorn() (µ float64, D float64) {
	var N = float64(len(Acorn))
	var S, Q float64
	for _, v := range Acorn {
		S += float64(v)
		Q += float64(v * v)
	}
	µ = S / N
	D = Q/N - µ*µ
	return
}
