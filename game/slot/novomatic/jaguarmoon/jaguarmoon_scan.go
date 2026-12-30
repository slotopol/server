package jaguarmoon

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame()
	gf.FSR = 15 // set free spins mode
	gf.M = 1
	var idf = aid + "/raw/bon"
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simple(w, sp.Affix(), sf)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame()
	var idr = slot.RawRegID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)
	var ssr = sr.(*slot.StatSnap)
	// custom parsheet
	var calcr = func(w io.Writer) (float64, float64) {
		// bonus reels parameters
		var µb, Dsymb = slot.EvD(sf)
		// regular reels parameters
		var µr, Dsymr = slot.EvD(sr)
		var Nr = sr.N()
		// calculation
		var Pfg, PLm, PLm2, PL2m2 float64
		for i := range 6 {
			var Pfgi = float64(ssr.A[0].C[scat-1][i]) / Nr
			var L = float64(ScatFreespin[i])
			var m = float64(FreeMult[i])
			var plm = Pfgi * L * m
			Pfg += Pfgi
			PLm += plm
			PLm2 += plm * m
			PL2m2 += plm * L * m
		}
		var rtp = µr + PLm*µb
		var D = Dsymr + Dsymb*PLm2 + µb*µb*PL2m2
		if sp.IsMain() {
			fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dsymr))
			fmt.Fprintf(w, "free: HRfg = 1/%.5g, q = %.5g\n", 1/Pfg, PLm)
			fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(fg) = %.8g%%\n", µr*100, PLm, µb*100, rtp*100)
		}
		slot.Print_all(w, sp, sr, rtp, D)
		return rtp, D
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	slot.MakeRouter[aid+"/raw/bon/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
	slot.MakeRouter[aid+"/raw/reg/**"] = func() any {
		return slot.NewSnapFlat(sn, 5).MakeSym(scat, 6)
	}
}
