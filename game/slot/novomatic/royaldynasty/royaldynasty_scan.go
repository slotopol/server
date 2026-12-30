package royaldynasty

import (
	"context"
	"fmt"
	"io"

	"github.com/slotopol/server/game/slot"
)

type Stat struct {
	*slot.StatSnap
}

func NewStat() *Stat {
	return &Stat{
		StatSnap: slot.NewSnapFlat(sn, 5),
	}
}

func (s *Stat) FGC() (Cfg, Cfs, Qfs float64) {
	var sum, sum2 float64
	for _, Li := range Freegames {
		sum += float64(Li)
		sum2 += float64(Li * Li)
	}
	Cfg = float64(s.A[0].Cfg)
	Cfs = Cfg * sum / float64(len(Freegames))
	Qfs = Cfg * sum2 / float64(len(Freegames))
	return
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	fmt.Printf("\n(1/2) bonus reels calculations\n")
	var gf = NewGame(sp.Sel)
	gf.FSR = 35 // set free spins mode
	gf.TS = scat1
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
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return NewStat()
	}
}
