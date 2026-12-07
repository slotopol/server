package slotopol

import (
	"context"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	CalcMonopoly()
	var g = NewGame(sp.Sel)
	var s = slot.NewStatSnap(1, sn, 5, mjap, mjj).SetCost(g.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simplebon(w, sp, s, []slot.MiniGame{
			MgSpin9, MgMonopoly,
		})
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}
