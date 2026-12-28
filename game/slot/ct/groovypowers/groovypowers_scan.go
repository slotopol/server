package groovypowers

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus games calculations\n")
	var gf = NewGame(sp.Sel)
	gf.BM = true // set bonus mode
	var idf = slot.RawBonID(aid, sp)
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simple(w, sp.Affix(), sf)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame(sp.Sel)
	var idr = slot.RawRegLID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)

	// custom parsheet
	var calcr = func(w io.Writer) (float64, float64) {
		// bonus reels parameters
		var µb, Dsymb = slot.EvD(sf)
		// regular reels parameters
		var µr, Dsymr = slot.EvD(sr)
		var rtp = µr*(1-Pbm) + µb*Pbm
		var D = (1-Pbm)*Dsymr + Pbm*Dsymb + Pbm*(1-Pbm)*(µb-µr)*(µb-µr)
		if sp.IsMain() {
			fmt.Fprintf(w, "bon symbols: µb = %.8g%%, σ[sym]b = %.6g\n", µb*100, math.Sqrt(Dsymb))
			fmt.Fprintf(w, "reg symbols: µr = %.8g%%, σ[sym]r = %.6g\n", µr*100, math.Sqrt(Dsymr))
			fmt.Fprintf(w, "RTP = %.5g(reg)*%.5g + %.5g(bm)*%.5g = %.8g%%\n", µr*100, 1-Pbm, µb*100, Pbm, rtp*100)
		}
		slot.Print_all(w, sp, sr, rtp, D)
		return rtp, D
	}

	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
