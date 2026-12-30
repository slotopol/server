package bookofra

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

func RawBonID(aid string, sp *slot.ScanPar, es slot.Sym) string {
	return fmt.Sprintf(aid+"/raw/bon/%d/%d", sp.Sel, es)
}

func CalcStatBon(ctx context.Context, sp *slot.ScanPar, s slot.Simulator, es slot.Sym) (float64, float64) {
	var g = NewGame(sp.Sel)
	g.FSR = 10 // set free spins mode
	g.ES = es
	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), s, 1)
	}
	return slot.ScanReels(ctx, sp, s, g, calc)
}

// custom parsheet
func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	const L = 10
	var g = NewGame(sp.Sel)
	var Σrtp, Σµ, Σµ2, ΣD float64
	var q, sq float64
	var es slot.Sym
	for es = 1; es < wsc; es++ {
		fmt.Printf("\n(%d/10) calculations for expanding symbol [%d]\n", es, es)
		var id = RawBonID(aid, sp, es)
		var s = slot.GetSnap(id, sp)
		var rtpi, _ = CalcStatBon(ctx, sp, s, es)
		if ctx.Err() != nil {
			return 0, 0
		}
		if es == 1 {
			_, q, _ = slot.Efs(s)
			sq = 1 / (1 - q)
		}
		var µ, D = slot.EvD(s)
		Σrtp += rtpi
		Σµ += µ
		Σµ2 += µ * µ
		ΣD += D
	}
	var rtpfs = Σrtp / 9
	var µB = Σµ / 9
	var DB = ΣD/9 + Σµ2/9 - µB
	var Vbon = (L*sq)*DB + L*µB*L*µB*q*sq*sq*sq
	var Ebon = (L * sq) * µB

	fmt.Printf("\n(10/10) regular reels calculations\n")
	var idr = slot.RawRegLID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)
	var calc = func(w io.Writer) (float64, float64) {
		var µr, Dsymr = slot.EvD(sr)
		var Pfg, qr, _ = slot.Efs(sr)
		var sqr = 1 / (1 - qr)
		var rtp = µr + qr*rtpfs
		var D = Dsymr + Pfg*(Vbon+(Ebon-µr)*(Ebon-µr))
		if sp.IsMain() {
			fmt.Fprintf(w, "RTP(fg) = %.8g%%\n", rtpfs*100)
			fmt.Fprintf(w, "symbols: µ = %.8g%%, σ[sym] = %.6g\n", µr*100, math.Sqrt(Dsymr))
			fmt.Fprintf(w, "free: HRfg = 1/%.5g, q = %.5g, sq = 1/(1-q) = %.5g\n", 1/Pfg, qr, sqr)
			fmt.Fprintf(w, "RTP = %.5g(sym) + %.5g*%.5g(fg) = %.8g%%\n", µr*100, qr, rtpfs*100, rtp*100)
		}
		slot.Print_all(w, sp, sr, rtp, D)
		return rtp, D
	}
	return slot.ScanReels(ctx, sp, sr, g, calc)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
