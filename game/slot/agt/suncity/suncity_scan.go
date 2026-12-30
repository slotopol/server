package suncity

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

// custom parsheet
func Parsheet(w io.Writer, sp *slot.ScanPar, sr, sf slot.MathSimulator) (float64, float64) {
	// regular reels statistics
	var µr, Dr = slot.EvD(sr)
	var pr, _, _ = slot.Efs(sr)
	var µtr = sr.MuTF()
	var Ctr = pr * (µtr - µr)

	// bonus reels statistics (stop event on 2 scatters with probability pf)
	var µf, Df = slot.EvD(sf)
	var pf, _, _ = slot.Efs(sf)
	var µstop = sf.MuTF()

	// geometric series length L ~ Geom(pf) on {1, 2, ...} including stop spin
	var Lavg = 1.0 / pf
	var q = pr * Lavg
	var µbon = Lavg * µf
	var EV = µr + q*µf

	// continuing vs stopping free-spin components
	var pfinv = 1.0 - pf
	var µcont = (µf - pf*µstop) / pfinv
	var m2f = Df + µf*µf
	var m2cont = (m2f - pf*µstop*µstop) / pfinv
	var Dcont = m2cont - µcont*µcont
	var Dstop = 0.0

	var Dbon = Dstop + (pfinv/pf)*Dcont + (pfinv/(pf*pf))*µcont*µcont
	var DX1 = Dr
	var DX2 = pr*Dbon + pr*(1.0-pr)*µbon*µbon
	var DX3 = 2.0 * Ctr * µbon
	var DX = DX1 + DX2 + DX3

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, <L> = %.5g, q = %.5g\n", 1.0/pr, Lavg, q)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µf*100, EV*100)
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of the underlying spins\n", DX1, DX1/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) bonus series variance\n", DX2, DX2/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance of trigger spins\n", DX3, DX3/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	slot.Print_all(w, sp, sr, EV, DX)
	if sp.IsBuy() {
		var cost = sr.Cost()
		var Wtr = cost * µtr
		var Wfg = Wtr + cost*µbon
		var Cbuy = Wfg / EV
		fmt.Fprintln(w)
		fmt.Fprintf(w, "feature buy:\n")
		fmt.Fprintf(w, "<L> = %.5g, <Wtr> = %.5g, Wfg = %.5g, Cbuy = %.5g\n", Lavg, Wtr, Wfg, Cbuy)
	}
	return EV, DX
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame(sp.Sel)
	gf.FSR = -1 // set free spins mode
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
	var calcr = func(w io.Writer) (float64, float64) {
		return Parsheet(w, sp, sr, sf)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
