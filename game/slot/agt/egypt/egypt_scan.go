package egypt

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

// Minislot expectation and raw moments calculation:
// total combinations: 3*3*3 = 27
//
//	x1 = 27-3=24
//	x3 = 1
//	x6 = 1
//	x9 = 1
const (
	Em  = (24*1 + 1*3 + 1*6 + 1*9) / 27.0
	Em2 = (24*1*1 + 1*3*3 + 1*6*6 + 1*9*9) / 27.0
	Em3 = (24*1*1*1 + 1*3*3*3 + 1*6*6*6 + 1*9*9*9) / 27.0
	Em4 = (24*1*1*1*1 + 1*3*3*3*3 + 1*6*6*6*6 + 1*9*9*9*9) / 27.0
	Dm  = Em2 - Em*Em
)

type Stat struct {
	*slot.StatSnap
}

func NewStat() *Stat {
	return &Stat{
		StatSnap: slot.NewSnapFlat(sn, 5),
	}
}

// Raw moment of 1st order µ = S/N (sum of pays by spin) normalized by spin cost.
func (ss *Stat) RM1() float64 {
	var cost = ss.Cost()
	return Em * ss.S() / (ss.N() * cost)
}

// Raw moment of 2nd order (sum of squares of pays by spin) normalized by spin cost.
func (ss *Stat) RM2() float64 {
	var cost = ss.Cost()
	return Em2 * ss.Q() / (ss.N() * cost * cost)
}

// Raw moment of 3rd order (sum of cubes of pays by spin) normalized by spin cost.
func (ss *Stat) RM3() float64 {
	var cost = ss.Cost()
	return Em3 * ss.S3 / (ss.N() * cost * cost * cost)
}

// Raw moment of 4th order (sum of 4th powers of pays by spin) normalized by spin cost.
func (ss *Stat) RM4() float64 {
	var cost = ss.Cost()
	return Em4 * ss.S4 / (ss.N() * cost * cost * cost * cost)
}

// custom parsheet
func Parsheet(w io.Writer, sp *slot.ScanPar, s *Stat) (float64, float64) {
	var µx, Dx = slot.EvD(s.StatSnap)
	var EV, DX = slot.EvD(s)
	if sp.IsMain() {
		fmt.Fprintf(w, "mult: µm = %.6g, σm = %.6g\n", Em, math.Sqrt(Dm))
		fmt.Fprintf(w, "base: µx = %.8g%%, σx = %.6g\n", µx*100, math.Sqrt(Dx))
		fmt.Fprintf(w, "RTP = %.5g*%.5g = %.8g%%\n", Em, µx*100, EV*100)
	}
	slot.Print_all(w, sp, s, EV, DX)
	return EV, DX
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return Parsheet(w, sp, s.(*Stat))
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return NewStat()
	}
}
