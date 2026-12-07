package cashfarm

import (
	"context"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame()
	var s = slot.NewStatSnap(slot.FallLimit, sn, 5, farmbn, 0).SetCost(g.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simplebon(w, sp, s, []slot.MiniGame{
			MgFarm,
		})
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}
