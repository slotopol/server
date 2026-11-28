package sapphirelagoon

import (
	"context"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var s = slot.NewSnapFlat(sn, 5, g.Cost()).MakeSym(scat, 15)

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_solereelrecur(w, sp, s, g.Cost(), 2)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}
