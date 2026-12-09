package diamonddogs

import "github.com/slotopol/server/game/slot"

const (
	Epick = 300
	Dpick = 66360
)

var MgPick = slot.MiniGame{
	ID:   pick,
	E:    Epick,
	D:    Dpick,
	Line: true,
	Name: "pick",
}

var Pays = [...]float64{
	10, 20, 20, 40, 40, 80, 120, 120, 450,
}

// PickSpawn returns array with shuffled pays, where first element
// always non-zero and others anywhere can be zero (3 zero total).
// On average it returns 3 elements before zero.
// E = 3*M = 3*100 = 300
func PickSpawn(rng *slot.Rand, bet float64) (any, float64) {
	var res [12]float64
	copy(res[:], Pays[:])
	var first = rng.N(9)
	res[0], res[first] = res[first], res[0]
	rng.Shuffle(11, func(i, j int) {
		res[i+1], res[j+1] = res[j+1], res[i+1]
	})
	var pay float64
	for _, v := range res {
		pay += v
		if v == 0 {
			break
		}
	}
	return res, pay
}
