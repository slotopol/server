package fruitshop

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

type StatReg struct {
	*slot.StatSnap
}

func NewStatReg(cost float64) *StatReg {
	return &StatReg{
		StatSnap: slot.NewSnapFlat(sn, 5, cost),
	}
}

func (s *StatReg) FGC() (Cfg, Cfs, Qfs float64) {
	for sym, L := range LineFreespinReg {
		for i, Li := range L {
			var c = float64(s.A[0].C[sym][i])
			Cfg += c
			Cfs += c * float64(Li)
			Qfs += c * float64(Li*Li)
		}
	}
	return
}

type StatBon struct {
	*slot.StatSnap
}

func NewStatBon(cost float64) *StatBon {
	return &StatBon{
		StatSnap: slot.NewSnapFlat(sn, 5, cost),
	}
}

func (s *StatBon) FGC() (Cfg, Cfs, Qfs float64) {
	for sym, L := range LineFreespinBon {
		for i, Li := range L {
			var c = float64(s.A[0].C[sym][i])
			Cfg += c
			Cfs += c * float64(Li)
			Qfs += c * float64(Li*Li)
		}
	}
	return
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) free games calculations\n")
	var gf = NewGame()
	var sf = NewStatBon(gf.Cost())
	gf.FSR = 5 // set free spins mode
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_affixrecur(w, sp, sf, gf.Cost())
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame()
	var sr = NewStatReg(gr.Cost())
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecur(w, sp, sr, sf, gr.Cost())
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
