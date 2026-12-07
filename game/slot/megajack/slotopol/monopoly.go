package slotopol

import (
	"fmt"
	"math"

	"github.com/slotopol/server/game/slot"
)

const (
	Emjm = 286.605974222687   // Monopoly game calculated expectation
	Dmjm = 15529.196502660126 // Monopoly game calculated variance
)

var MgMonopoly = slot.MiniGame{
	ID:   mjm,
	E:    Emjm,
	D:    Dmjm,
	Line: true,
	Name: "monopoly",
}

type MonCell struct {
	Mult float64 `json:"mult" yaml:"mult" xml:"mult,attr"` // bet multiplier
	Jump int     `json:"jump" yaml:"jump" xml:"jump,attr"` // jump position, or 0 if no jump
	Dice bool    `json:"dice" yaml:"dice" xml:"dice,attr"` // is here multiply on dice value
}

// monopoly: N = 279936, Nz = 1, HR[zero] = 1/279936
// monopoly: µ = 286.605974222687, D = 15529.196502660126, σ = 124.61619679102763
var Monopoly = []MonCell{
	{5, 0, false},   //  1, x5
	{15, 0, false},  //  2, x15
	{15, 0, false},  //  3, x15
	{30, 0, false},  //  4, x30
	{30, 0, false},  //  5, x30
	{10, 0, true},   //  6, x10
	{0, 0, false},   //  7,  0
	{0, 1, false},   //  8,  0
	{50, 0, false},  //  9, x50
	{50, 0, false},  // 10, x50
	{0, 0, false},   // 11,  0
	{20, 0, true},   // 12, x20
	{0, 4, false},   // 13,  0
	{80, 0, false},  // 14, x80
	{80, 0, false},  // 15, x80
	{30, 0, true},   // 16, x30
	{0, 7, false},   // 17,  0
	{120, 0, false}, // 18, x120
	{120, 0, false}, // 19, x120
	{200, 0, false}, // 20, x200
}

type WinMonCell struct {
	MonCell `yaml:",inline"`
	Pos     int     `json:"pos" yaml:"pos" xml:"pos,attr"` // cell number, starts from 1
	Pay     float64 `json:"pay" yaml:"pay" xml:"pay,attr"` // pay by this cell
}

func MonopolySpawn(rng *slot.Rand, bet float64) (any, float64) {
	var res [7]WinMonCell
	var cash float64

	var pos = 0
	for i := range res {
		var dice = rng.N(6) + 1
		pos = (pos + dice) % len(Monopoly)
		var mult float64
		if Monopoly[pos].Jump > 0 {
			mult = Monopoly[Monopoly[pos].Jump-1].Mult
		} else {
			mult = Monopoly[pos].Mult
		}
		if Monopoly[pos].Dice {
			mult *= float64(dice)
		}
		res[i].Mult = mult
		res[i].Jump = Monopoly[pos].Jump
		res[i].Dice = Monopoly[pos].Dice
		res[i].Pos = pos + 1
		res[i].Pay = bet * mult
		cash += mult
		if Monopoly[pos].Jump > 0 {
			pos = Monopoly[pos].Jump - 1
		}
	}
	if cash == 0 {
		cash = 5000
	}
	return res, bet * cash
}

// Welford's algorithm
func CalcMonopoly() (µ float64, D float64) {
	var dices = [7]int{1, 1, 1, 1, 1, 1, 1}
	var Nz float64
	var N, cm, m2 float64
	var pos int
	var win, sum float64
	for i1 := 1; i1 <= 6; i1++ {
		for i2 := 1; i2 <= 6; i2++ {
			for i3 := 1; i3 <= 6; i3++ {
				for i4 := 1; i4 <= 6; i4++ {
					for i5 := 1; i5 <= 6; i5++ {
						for i6 := 1; i6 <= 6; i6++ {
							for i7 := 1; i7 <= 6; i7++ {
								pos, sum = 1, 0
								for j := 0; j < 7; j++ {
									pos = (pos+dices[j]-1)%20 + 1
									if Monopoly[pos-1].Jump > 0 {
										win = Monopoly[Monopoly[pos-1].Jump-1].Mult
									} else {
										win = Monopoly[pos-1].Mult
									}
									if Monopoly[pos-1].Dice {
										win *= float64(dices[j])
									}
									if Monopoly[pos-1].Jump > 0 {
										pos = Monopoly[pos-1].Jump
									}
									sum += win
								}
								if sum == 0 {
									sum += 5000
									Nz++
								}
								N++
								var delta1 = sum - cm
								cm += delta1 / N
								var delta2 = sum - cm
								m2 += delta1 * delta2

								dices[6] = dices[6]%6 + 1
							}
							dices[5] = dices[5]%6 + 1
						}
						dices[4] = dices[4]%6 + 1
					}
					dices[3] = dices[3]%6 + 1
				}
				dices[2] = dices[2]%6 + 1
			}
			dices[1] = dices[1]%6 + 1
		}
		dices[0] = dices[0]%6 + 1
	}
	µ = cm
	D = m2 / (N)
	fmt.Printf("monopoly: N = %g, Nz = %g, HR[zero] = 1/%d\n", N, Nz, int(N/Nz+0.5))
	fmt.Printf("monopoly: µ = %g, D = %g, σ = %g\n", µ, D, math.Sqrt(D))
	return
}
