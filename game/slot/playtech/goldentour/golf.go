package goldentour

import "github.com/slotopol/server/game/slot"

// calculation see at generator/prov/playtech/goldentour.lua
const (
	Egolf = 16.0
	Dgolf = 130.0
)

var MgGolf = slot.MiniGame{
	ID:   golfbon,
	E:    Egolf,
	D:    Dgolf,
	Line: false,
	Name: "golf",
}

// Average gain = 16
var Golf = [...]float64{
	5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 18, 20, 25, 30, 50, // E = 16
	// 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 20, 25, 40, 50, 100, // E = 20
}

func GolfSpawn(rng *slot.Rand, totalbet float64) (pay float64) {
	var mult = Golf[rng.N(len(Golf))]
	return totalbet * mult
}

// Welford's algorithm
func CalcGolf() (µ float64, D float64) {
	var N, cm, m2 float64
	for _, v := range Golf {
		N++
		var delta1 = v - cm
		cm += delta1 / N
		var delta2 = v - cm
		m2 += delta1 * delta2
	}
	µ = cm
	D = m2 / (N - 1)
	return
}
