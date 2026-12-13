package suncity

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

// custom parsheet
func Parsheet(w io.Writer, sp *slot.ScanPar, sr, sf *slot.StatSnap) (float64, float64) {
	const m = 1.0
	// bonus reels parameters
	var µb, Db = slot.EvD(sf)
	var Pfgb, _, _ = slot.Efs(sf)
	// regular reels parameters
	var µr, Dr = slot.EvD(sr)
	var Pfgr, _, _ = slot.Efs(sr)
	// calculation
	var q = Pfgr / Pfgb
	var EV = µr + m*q*µb
	var EL = 1 / Pfgb
	var VL = (1 - Pfgb) / Pfgb / Pfgb
	var Vbon = m * m * (EL*Db + µb*µb*VL)
	var DX = Dr + Pfgr*Vbon + Pfgr*(1-Pfgr)*(EL*m*µb-µr)*(EL*m*µb-µr)
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, EL = %.5g, q = %.5g\n", 1/Pfgr, EL, q)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(fg) = %.8g%%\n", µr*100, q, µb*100, EV*100)
	}
	slot.Print_all(w, sp, sr, EV, DX)
	return EV, DX
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame(sp.Sel)
	var sf = slot.NewSnapFlat(sn, 5).SetCost(gf.Cost())
	gf.FSR = -1 // set free spins mode
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simple(w, sp, sf)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame(sp.Sel)
	var sr = slot.NewSnapFlat(sn, 5).SetCost(gr.Cost())
	var calcr = func(w io.Writer) (float64, float64) {
		return Parsheet(w, sp, sr, sf)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
