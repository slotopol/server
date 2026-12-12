package simsalabim

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
	"github.com/slotopol/server/game/slot/netent/diamonddogs"
)

func CalcStatReg(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var mg = []slot.MiniGame{
		diamonddogs.MgPick,
	}

	fmt.Printf("\n(1/2) bonus games calculations\n")
	var gf = NewGame(sp.Sel)
	gf.FSR = 10 // set free spins mode
	var sf = slot.NewSnapFlat(sn, 5).SetCost(gf.Cost())
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame(sp.Sel)
	var sr = slot.NewStatSnap(1, sn, 5, pick, 0).SetCost(gr.Cost())

	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecurbon(w, sp, sr, sf, mg)
	}

	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}
