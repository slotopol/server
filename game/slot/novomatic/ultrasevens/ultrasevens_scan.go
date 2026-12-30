package ultrasevens

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var id = slot.RawLID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)
	var ss = s.(*slot.StatSnap)

	var calc = func(w io.Writer) (float64, float64) {
		if sp.IsJack() {
			var N = s.N()
			for idj := range ss.A[0].Cj {
				var Cj = float64(ss.A[0].Cj[idj])
				var HRj = Cj / N
				fmt.Fprintf(w, "jackpot%d: count %g, hit rate 1/%.8g\n", idj+1, Cj, 1/HRj)
			}
		}
		return slot.Parsheet_simple(w, sp, s)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewStatSnap(1, sn, 5, 0, ssj3)
	}
}
