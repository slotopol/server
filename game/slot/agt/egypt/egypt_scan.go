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

func (s *Stat) Tail() (m3, m4 float64) {
	var cost = s.Cost()
	var N = float64(s.A[0].N)
	m3 = Em3 * s.S3 / N / cost / cost / cost
	m4 = Em4 * s.S4 / N / cost / cost / cost / cost
	return
}

// custom parsheet
func Parsheet(w io.Writer, sp *slot.ScanPar, s slot.MathSimulator) (float64, float64) {
	var µx, Dx = slot.EvD(s)
	var EV = Em * µx
	var DX = Dm*Dx + Dm*µx*µx + Em*Em*Dx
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
	var s = NewStat()
	s.SetCost(g.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		return Parsheet(w, sp, s)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}
