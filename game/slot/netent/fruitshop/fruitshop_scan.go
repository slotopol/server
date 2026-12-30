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
	var gf = NewGame()
	gf.FSR = 5 // set free spins mode
	var idf = slot.RawBonID(aid, sp)
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame()
	var idr = slot.RawRegLID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecur(w, sp, sr, sf)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	slot.MakeRouter[aid+"/raw/bon/**"] = func() any {
		return NewStatBon()
	}
	slot.MakeRouter[aid+"/raw/reg/**"] = func() any {
		return NewStatReg()
	}
}
