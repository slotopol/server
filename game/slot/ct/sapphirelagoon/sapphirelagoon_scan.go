package sapphirelagoon

import (
	"context"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp, s, 2)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5).MakeSym(scat, 15)
	}
}
