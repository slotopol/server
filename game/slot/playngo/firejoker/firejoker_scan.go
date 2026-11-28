package firejoker

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) free games calculations\n")
	var gf = NewGame(sp.Sel)
	var sf = slot.NewSnapFlat(sn, 5, gf.Cost())
	gf.FSR = 10 // set free spins mode
	var reels = gf.GetReels(sp.MRTP)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_affixsimple(w, sp, sf, gf.Cost())
	}

	func() {
		var ctx2, cancel2 = context.WithCancel(ctx)
		defer cancel2()
		slot.BruteForce5x3Big(ctx2, sp, sf, gf, reels.Reel(1), BonusReel, reels.Reel(5))
	}()
	calcf(os.Stdout)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame(sp.Sel)
	var sr = slot.NewSnapFlat(sn, 5, gr.Cost())
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecur(w, sp, sr, sf, gr.Cost())
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
