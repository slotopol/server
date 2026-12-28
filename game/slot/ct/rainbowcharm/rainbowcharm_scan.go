package rainbowcharm

import (
	"context"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame()
	g.M = [5]float64{4, 4, 4, 4, 4} // set multipliers to average value for RTP calculation
	var id = slot.RawID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simple(w, sp, s)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 15)
	}
}
