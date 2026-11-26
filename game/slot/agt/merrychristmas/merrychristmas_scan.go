package merrychristmas

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) free games calculations\n")
	var sf = slot.NewSnapFlat(sn, 3)
	{
		var g = NewGame(sp.Sel)
		g.FSR = 20 // set free spins mode
		var calc = func(w io.Writer) (float64, float64) {
			return slot.Parsheet_affixrecur(w, sp, sf, g.Cost())
		}
		slot.ScanReels(ctx, sp, sf, g, calc)
	}

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var sr = slot.NewSnapFlat(sn, 3)
	{
		var g = NewGame(sp.Sel)
		var calc = func(w io.Writer) (float64, float64) {
			return slot.Parsheet_dualreelrecur(w, sp, sr, sf, g.Cost())
		}
		return slot.ScanReels(ctx, sp, sr, g, calc)
	}
}
