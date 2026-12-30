package redroo

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) free games calculations\n")
	var gf = NewGame()
	gf.FSR = 12 // set free spins mode
	gf.MW = [3]float64{2.5, 2.5, 2.5}
	var idf = aid + "/raw/bon"
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular games calculations\n")
	var gr = NewGame()
	gr.MW = [3]float64{1, 1, 1}
	var idr = slot.RawRegID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecur(w, sp, sr, sf)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
