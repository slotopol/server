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
	var idf = slot.RawBonID(aid, sp)
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame(sp.Sel)
	var idr = slot.RawRegLID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecurbon(w, sp, sr, sf, mg)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	slot.MakeRouter[aid+"/raw/bon/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
	slot.MakeRouter[aid+"/raw/reg/**"] = func() any {
		return slot.NewStatSnap(1, sn, 5, pick, 0)
	}
}
