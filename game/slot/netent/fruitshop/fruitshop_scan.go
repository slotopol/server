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

func NewStatReg() *StatReg {
	return &StatReg{
		StatSnap: slot.NewSnapFlat(sn, 5),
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

func NewStatBon() *StatBon {
	return &StatBon{
		StatSnap: slot.NewSnapFlat(sn, 5),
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
	var sf = NewStatBon()
	{
		var g = NewGame()
		g.FSR = 5 // set free spins mode
		var calc = func(w io.Writer) (float64, float64) {
			return slot.Parsheet_affixrecur(w, sp, sf, g.Cost())
		}
		slot.ScanReels(ctx, sp, sf, g, calc)
	}

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var sr = NewStatReg()
	{
		var g = NewGame()
		var calc = func(w io.Writer) (float64, float64) {
			return slot.Parsheet_dualreelrecur(w, sp, sr, sf, g.Cost())
		}
		return slot.ScanReels(ctx, sp, sr, g, calc)
	}
}
