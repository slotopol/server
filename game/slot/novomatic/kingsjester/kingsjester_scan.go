package kingsjester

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
			var _, q, _ = slot.Efs(s)
			var sq = 1 / (1 - q)
			for idj, cj := range ss.A[0].Cj {
				var Cj = float64(cj) / float64(sp.Sel)
				var HRj = Cj * (1 + q*sq) / N
				fmt.Fprintf(w, "jackpot%d: count per line %g, hit rate 1/%.8g\n", idj+1, Cj, 1/HRj)
			}
		}
		return slot.Parsheet_singlereelrecur(w, sp, s, 1)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewStatSnap(1, sn, 5, 0, kjj2)
	}
}
