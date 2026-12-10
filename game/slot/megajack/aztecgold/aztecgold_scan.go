package aztecgold

import (
	"context"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var s = slot.NewStatSnap(1, sn, 5, mjap, mjj).SetCost(g.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simplebon(w, sp, s, []slot.MiniGame{
			MgPyramid,
		})
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}
