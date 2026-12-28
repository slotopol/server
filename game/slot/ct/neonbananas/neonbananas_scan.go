package neonbananas

import (
	"context"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

const (
	Ebb = 1 // bananas bonus expectation
	Dbb = 0 // bananas bonus variance
)

var MgBananas = slot.MiniGame{
	ID:   bbid,
	E:    Ebb,
	D:    Dbb,
	Line: false,
	Name: "bananas",
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_simplebon(w, sp, s, []slot.MiniGame{
			MgSpin1,
			MgSpin3,
			MgSpin6,
			MgBananas,
		})
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewStatSnap(1, sn, 5, lsb6, 0).MakeSym(scat2, 6)
	}
}
