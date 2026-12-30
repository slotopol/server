package beetlemania

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)
	// custom parsheet
	var r3 = g.GetReels(sp.MRTP)[2]
	var njb float64
	for _, sym := range r3 {
		if sym == jazz {
			njb++
		}
	}
	var Pjb = njb * 3 / float64(len(r3))
	const L = 10.0
	var calc = func(w io.Writer) (float64, float64) {
		var µ, Dsym = slot.EvD(s)
		var HRfg, _, _ = slot.Efs(s)
		var p = Pjb
		var mjb = (math.Pow(1+p, L) - 1) / p
		var md = math.Pow(1+3*p, L)
		var Wavg = µ * mjb
		var rtp = µ + HRfg*Wavg
		var Vbon = L*L*µ*µ*(md-math.Pow(1+p, 2*L)) + md*L*Dsym
		var D = Dsym + HRfg*(Vbon+(Wavg-µ)*(Wavg-µ))
		if sp.IsMain() {
			fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(Dsym))
			fmt.Fprintf(w, "free: HRfg = 1/%.5g\n", 1/HRfg)
			fmt.Fprintf(w, "jazzbee: HRjb = 1/%.5g, mjb = %.5g\n", 1/p, mjb)
			fmt.Fprintf(w, "average bonus win: Wavg = %.5g\n", Wavg)
			fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(fg) = %.8g%%\n", µ*100, HRfg, Wavg*100, rtp*100)
		}
		slot.Print_all(w, sp, s, rtp, D)
		return rtp, D
	}
	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
