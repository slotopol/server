package slotopol

import (
	"github.com/slotopol/server/game/slot"
)

const (
	Emje = 106             // Eldorado game 1 spin calculated expectation
	Dmje = 49788.421052632 // Eldorado game 1 spin calculated variance
)

var MgSpin1 = slot.MiniGame{
	ID:   mje1,
	E:    Emje * 1,
	D:    Dmje * 1,
	Line: true,
	Name: "spin1",
}
var MgSpin3 = slot.MiniGame{
	ID:   mje3,
	E:    Emje * 3,
	D:    Dmje * 3,
	Line: true,
	Name: "spin3",
}
var MgSpin6 = slot.MiniGame{
	ID:   mje6,
	E:    Emje * 6,
	D:    Dmje * 6,
	Line: true,
	Name: "spin6",
}
var MgSpin9 = slot.MiniGame{
	ID:   mje9,
	E:    Emje * 9,
	D:    Dmje * 9,
	Line: true,
	Name: "spin9",
}

// Average gain = 106
var Eldorado = []float64{
	1000, // 1
	10,   // 2
	25,   // 3
	100,  // 4
	10,   // 5
	50,   // 6
	300,  // 7
	10,   // 8
	50,   // 9
	200,  // 10
	10,   // 11
	25,   // 12
	100,  // 13
	25,   // 14
	10,   // 15
	100,  // 16
	10,   // 17
	50,   // 18
	10,   // 19
	25,   // 20
}

type WinElSeg struct {
	Pos  int     `json:"pos" yaml:"pos" xml:"pos,attr"`    // segment number, starts from 1
	Pay  float64 `json:"pay" yaml:"pay" xml:"pay,attr"`    // pay by this segment
	Mult float64 `json:"mult" yaml:"mult" xml:"mult,attr"` // bet multiplier
}

func EldoradoSpawn(rng *slot.Rand, bet float64, spins int) (any, float64) {
	var res = make([]WinElSeg, spins)
	var pay float64
	for i := range res {
		var n = rng.N(len(Eldorado))
		res[i].Pos = n + 1
		res[i].Pay = bet * Eldorado[n]
		res[i].Mult = Eldorado[n]
		pay += res[i].Pay
	}
	return res, pay
}

// Welford's algorithm
func CalcEldorado() (µ float64, D float64) {
	var N, cm, m2 float64
	for _, pay := range Eldorado {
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
