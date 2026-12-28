package luckycloverx3

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

// custom parsheet
func Parsheet(w io.Writer, sp *slot.ScanPar, ss slot.MathSimulator) (float64, float64) {
	var µ, D = slot.EvD(ss)
	var N = ss.N()
	var cbx2, cbx3 = ss.Cb(bonx2), ss.Cb(bonx3)
	var HRx2 = cbx2 / N
	var HRx3 = cbx3 / N
	var HRxx = (cbx2 + cbx3) / N
	if sp.IsMain() {
		fmt.Fprintf(w, "bonus mult: HRx2 = 1/%.5g, HRx3 = 1/%.5g, HRxx = 1/%.5g\n", 1/HRx2, 1/HRx3, 1/HRxx)
		fmt.Fprintf(w, "RTP = %.8g%%\n", µ*100)
	}
	slot.Print_all(w, sp, ss, µ, D)
	return µ, D
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return Parsheet(w, sp, s)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewStatSnap(1, sn, 5, bonx3, 0)
	}
}
