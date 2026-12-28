package magicjewels

import (
	"context"
	"io"

	"github.com/slotopol/server/game"
	"github.com/slotopol/server/game/slot"
)

type Stat struct {
	*slot.StatSnap
}

func NewStat() *Stat {
	return &Stat{
		StatSnap: slot.NewSnapCascade(sn, 5),
	}
}

func (s *Stat) FGC() (Cfg, Cfs, Qfs float64) {
	var Cfg5 = float64(s.CascNum(4))
	var Cfg6 = float64(s.CascNum(5))
	var Cfg7 float64
	const L5 = 12 // number of free spins for 5 cascades
	const L6 = 20 // number of free spins for 6 cascades
	const L7 = 38 // number of free spins for 7 or more cascades
	for i := 6; i < slot.FallLimit; i++ {
		Cfg7 += float64(s.CascNum(i))
	}
	Cfg = Cfg5 + Cfg6 + Cfg7
	Cfs = Cfg5*L5 + Cfg6*L6 + Cfg7*L7
	Qfs = Cfg5*L5*L5 + Cfg6*L6*L6 + Cfg7*L7*L7
	return
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame()
	var id = slot.RawID(aid, sp, ReelsMap)
	var s = slot.GetSnap(id, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return slot.Parsheet_singlereelrecur(w, sp, s, 2)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}

func init() {
	game.MakeRouter[aid+"/raw/**"] = func() any {
		return NewStat()
	}
}
