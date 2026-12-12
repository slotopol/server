package wizard

import (
	"context"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var s = slot.NewSnapFlat(sn, 5).MakeSym(scat, 12).SetCost(g.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp, s, 1)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}
