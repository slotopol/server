package champagne

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

func CalcStatBon(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var gf = NewGame(sp.Sel)
	gf.FSR = 15 // set free spins mode
	var sf = slot.NewStatSnap(1, sn, 5, mjap, mjj).SetCost(gf.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		var N, S, _ = sf.NSQ()
		var µ = S / N
		var HRfg, q, _ = slot.Efs(sf)
		var sq = 1 / (1 - q)
		var HRmjc = sf.Cb(mjc) / N
		var qmjc = HRmjc / float64(gf.Sel)
		var rtpmjc = Emjc * qmjc
		var rtp = sq * (µ + rtpmjc)
		fmt.Fprintf(w, "symbols: µ = %.8g%%\n", µ*100)
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, q = %.5g, sq = 1/(1-q) = %.5g\n", 1/HRfg, q, sq)
		fmt.Fprintf(w, "champagne bonus: hit rate 1/%.5g, rtp = %.8g%%\n", 1/HRmjc, rtpmjc*100)
		if jn := sf.A[0].Cj[mjj-1]; jn > 0 {
			var HRj = float64(jn) / N
			fmt.Fprintf(w, "jackpot: count %d, hit rate 1/%.8g\n", jn, 1/HRj)
		}
		fmt.Fprintf(w, "RTP = sq*(rtp(sym)+rtp(mjc)) = %.5g*(%.5g+%.5g) = %.8g%%\n", sq, µ*100, rtpmjc*100, rtp*100)
		return rtp, math.NaN()
	}

	return slot.ScanReels(ctx, sp, sf, gf, calc)
}

func CalcStatReg(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("*free games calculations*\n")
	var rtpfs, _ = CalcStatBon(ctx, sp)
	if ctx.Err() != nil {
		return 0, 0
	}
	fmt.Printf("\n*regular games calculations*\n")
	var gr = NewGame(sp.Sel)
	gr.FSR = 0 // no free spins
	var sr = slot.NewStatSnap(1, sn, 5, mjap, mjj).SetCost(gr.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		var N, S, _ = sr.NSQ()
		var µ = S / N
		var HRfg, q, _ = slot.Efs(sr)
		var sq = 1 / (1 - q)
		var HRmjc = sr.Cb(mjc) / N
		var qmjc = HRmjc / float64(gr.Sel)
		var rtpmjc = Emjc * qmjc
		var rtp = µ + rtpmjc + q*rtpfs
		fmt.Fprintf(w, "symbols: µ = %.8g%%\n", µ*100)
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, q = %.5g, sq = 1/(1-q) = %.5g\n", 1/HRfg, q, sq)
		fmt.Fprintf(w, "champagne bonus: hit rate 1/%.5g, rtp = %.8g%%\n", 1/HRmjc, rtpmjc*100)
		if jn := sr.A[0].Cj[mjj-1]; jn > 0 {
			var HRj = float64(jn) / N
			fmt.Fprintf(w, "jackpot: count %d, hit rate 1/%.8g\n", jn, 1/HRj)
		}
		fmt.Fprintf(w, "RTP = rtp(sym) + rtp(mjc) + q*rtp(fg) = %.5g + %.5g + %.5g*%.5g = %.8g%%\n", µ*100, rtpmjc*100, q, rtpfs*100, rtp*100)
		return rtp, math.NaN()
	}

	return slot.ScanReels(ctx, sp, sr, gr, calc)
}
