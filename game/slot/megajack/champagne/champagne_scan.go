package champagne

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var mg = []slot.MiniGame{
		MgFizz,
	}

	fmt.Printf("\n(1/2) bonus games calculations\n")
	var gf = NewGame(sp.Sel)
	gf.FSR = 15 // set free spins mode
	var sf = slot.NewStatSnap(1, sn, 5, mjap, mjj).SetCost(gf.Cost())
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_solereelrecurbon(w, sp.Affix(), sf, 1, mg)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame(sp.Sel)
	gr.FSR = 0 // no free spins
	var sr = slot.NewStatSnap(1, sn, 5, mjap, mjj).SetCost(gr.Cost())
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecurbon(w, sp, sr, sf, mg)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
