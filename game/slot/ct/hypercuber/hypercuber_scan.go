package hypercuber

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame()
	var sf = slot.NewSnapCascade(sn, 15).SetCost(gf.Cost())
	gf.FSR = 15                                     // set free spins mode
	gf.M = [5]float64{Mavr, Mavr, Mavr, Mavr, Mavr} // set multipliers to average value for RTP calculation
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame()
	var sr = slot.NewSnapCascade(sn, 15).SetCost(gr.Cost())
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecur(w, sp, sr, sf)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
