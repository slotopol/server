package copsnrobbers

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
	gf.FSR = Efs // set free spins mode
	gf.M = 1
	var idf = slot.RawBonID(aid, sp)
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simple(w, sp.Affix(), sf)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame(sp.Sel)
	var idr = slot.RawRegLID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)

	// custom parsheet
	var calcr = func(w io.Writer) (float64, float64) {
		// bonus reels parameters
		var µb, Dsymb = slot.EvD(sf)
		// regular reels parameters
		var µr, Dsymr = slot.EvD(sr)
		// calculation
		var EL, EL2 float64
		for _, m := range Freegames {
			var m = float64(m)
			EL += m
			EL2 += m * m
		}
		EL /= float64(len(Freegames))
		EL2 /= float64(len(Freegames))
		var Em = 2*Pmfs + 1*(1-Pmfs)
		var Em2 = 2*2*Pmfs + 1*1*(1-Pmfs)
		var Pfg, _, _ = slot.Efs(sr)
		var q = Pfg * EL
		var rtp = µr + q*Em*µb
		var Vbon = Em2*EL*Dsymb + µb*µb*(Em2*EL2-Em*EL*Em*EL)
		var D = Dsymr + Pfg*Vbon + Pfg*(1-Pfg)*(µb-µr)*(µb-µr)

		if sp.IsMain() {
			fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dsymr))
			fmt.Fprintf(w, "free: HRfg = 1/%.5g, q = %.5g\n", 1/Pfg, q)
			fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(fg) = %.8g%%\n", µr*100, q, Em*µb*100, rtp*100)
		}
		slot.Print_all(w, sp, sr, rtp, D)
		return rtp, D
	}

	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
