package smileyxwild

import (
	"context"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	g.M2 = 3 // average wild multiplier on 2 reel
	g.M4 = 3 // average wild multiplier on 4 reel
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simple(w, sp, s)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
