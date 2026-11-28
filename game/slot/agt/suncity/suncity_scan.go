package suncity

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame(sp.Sel)
	var sf = slot.NewSnapFlat(sn, 5, gf.Cost())
	gf.FSR = -1 // set free spins mode
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simple(w, sp, sf, gf.Cost())
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame(sp.Sel)
	var cost = gr.Cost()
	var sr = slot.NewSnapFlat(sn, 5, cost)
	// custom parsheet
	var m = 1.0
	var calcr = func(w io.Writer) (float64, float64) {
		// bonus reels parameters
		var µb, Dsymb = slot.EvD(sf, cost)
		var Pfgb, _, _ = slot.Efs(sf)
		// regular reels parameters
		var µr, Dsymr = slot.EvD(sr, cost)
		var Pfgr, _, _ = slot.Efs(sr)
		// calculation
		var q = Pfgr / Pfgb
		var rtp = µr + m*q*µb
		var EL = 1 / Pfgb
		var VL = (1 - Pfgb) / Pfgb / Pfgb
		var Vbon = m * m * (EL*Dsymb + µb*µb*VL)
		var D = Dsymr + Pfgr*Vbon + Pfgr*(1-Pfgr)*(EL*m*µb-µr)*(EL*m*µb-µr)
		if sp.IsFG() {
			fmt.Fprintf(w, "*bonus reels*\n")
			fmt.Fprintf(w, "RTP(fg) = %.8g%%\n", µb*100)
		}
		if sp.IsMain() {
			fmt.Fprintf(w, "*regular reels*\n")
			fmt.Fprintf(w, "symbols: µ = %.8g%%, sigma(sym) = %.6g\n", µr*100, math.Sqrt(Dsymr))
			fmt.Fprintf(w, "free games: HRfg = 1/%.5g, EL = %.5g, q = %.5g\n", 1/Pfgr, EL, q)
			fmt.Fprintf(w, "RTP = %.5g(sym) + %.5g*%.5g(fg) = %.8g%%\n", µr*100, q, µb*100, rtp*100)
		}
		slot.Print_all(w, sp, sr, rtp, D)
		return rtp, D
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
