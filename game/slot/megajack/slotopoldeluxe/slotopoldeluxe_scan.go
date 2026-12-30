package slotopoldeluxe

import (
	"context"
	"io"

	"github.com/slotopol/server/game/slot"
	"github.com/slotopol/server/game/slot/megajack/slotopol"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simplebon(w, sp, s, []slot.MiniGame{
			slotopol.MgSpin1,
			slotopol.MgSpin3,
			slotopol.MgSpin6,
			slotopol.MgMonopoly,
		})
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewStatSnap(1, sn, 5, mjap, 0)
	}
}
