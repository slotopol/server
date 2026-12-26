package nectarofpower

import (
	"context"
	_ "embed"
	"fmt"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

const (
	rawbonid = "ctinteractive/nectarofpower/raw/bon"
)

//go:embed nectarofpower_snap.yaml
var snap []byte

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame()
	gf.FSR = 15 // set free spins mode
	var sf = slot.GetSnap(rawbonid, sp)
	var calcf = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_affixonce(w, sp.Affix(), sf, 15, 100)
	}
	slot.ScanReels(ctx, sp, sf, gf, calcf)

	if ctx.Err() != nil {
		return 0, 0
	}

	fmt.Printf("\n(2/2) regular reels calculations\n")
	var gr = NewGame()
	var sr = slot.NewSnapCascade(sn, 5)
	var calcr = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_dualreelonce(w, sp, sr, sf, 15, 100)
	}
	return slot.ScanReels(ctx, sp, sr, gr, calcr)
}

func init() {
	game.MakeRouter[rawbonid] = func() any {
		return slot.NewSnapCascade(sn, 5)
	}
	game.LoadMap = append(game.LoadMap, snap)
}
