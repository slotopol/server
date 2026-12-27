package halloweenfruits

import (
	"context"
	_ "embed"
	"fmt"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

//go:embed halloweenfruits_snap.yaml
var snap []byte

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame(sp.Sel)
	gf.FSR = 15 // set free spins mode
	var idf = slot.RawBonID(aid, sp)
	var sf = slot.GetSnap(idf, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp.Affix(), sf, 1)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame(sp.Sel)
	var idr = slot.RawRegLID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelrecur(w, sp, sr, sf)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5).MakeSym(scat, 9)
	}
	game.LoadMap = append(game.LoadMap, snap)
}
