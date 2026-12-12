package redroo

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) free games calculations\n")
	var gf = NewGame()
	var sf = slot.NewSnapFlat(sn, 5).SetCost(gf.Cost())
	gf.FSR = 12 // set free spins mode
	gf.MW = [3]float64{2.5, 2.5, 2.5}
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame()
	var sr = slot.NewSnapFlat(sn, 5).SetCost(gr.Cost())
	gr.MW = [3]float64{1, 1, 1}
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecur(w, sp, sr, sf)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
