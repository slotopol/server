package wildhorses

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

type StatBon struct {
	*slot.StatSnap
}

func NewStatBon() *StatBon {
	return &StatBon{
		StatSnap: slot.NewSnapFlat(sn, 5),
	}
}

func (s *StatBon) FGC() (Cfg, Cfs, Qfs float64) {
	const p = 0.5 // probability of getting or not getting free spins is equal
	const L = 10  // number of free spins
	var N = s.N()
	var c = p * N / L
	Cfg = c
	Cfs = c * L
	Qfs = c * L * L
	return
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame(sp.Sel)
	gf.FSR = 10 // set free spins mode
	var idf = slot.RawBonID(aid, sp)
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame(sp.Sel)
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
		return slot.NewSnapFlat(sn, 5)
	}
}
