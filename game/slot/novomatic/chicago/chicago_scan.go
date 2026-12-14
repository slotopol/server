package chicago

import (
	"context"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game/slot"
)

const (
	Em  = (1 + 2 + 3 + 5 + 10) / 5.0 // average multiplier
	Em2 = (1*1 + 2*2 + 3*3 + 5*5 + 10*10) / 5.0
	Em3 = (1*1*1 + 2*2*2 + 3*3*3 + 5*5*5 + 10*10*10) / 5.0
	Em4 = (1*1*1*1 + 2*2*2*2 + 3*3*3*3 + 5*5*5*5 + 10*10*10*10) / 5.0
	Dm  = Em2 - Em*Em
)

// custom parsheet
func Parsheet(w io.Writer, sp *slot.ScanPar, s *slot.StatSnap) (float64, float64) {
	const L float64 = 12.0

	// Shared reel statistics
	var cost = s.Cost()
	var µr, Dr float64 = slot.EvD(s)
	var p float64 = s.Cfg() / s.N()
	var µt float64 = 0.0
	if s.Cfg() > 0 {
		µt = s.Stf / s.Cfg() / cost
	}
	var Ctr float64 = p * (µt - µr)

	// Single free spin parameters (X_fg = M * X)
	var µfg float64 = Em * µr
	var Dfg float64 = Em2*(s.Q/s.N()/cost/cost) - µfg*µfg
	var Ctf float64 = Em * Ctr

	// Aggregate cycle EV and DX
	var denom float64 = 1.0 - L*p
	var Lt float64 = L / denom
	var EK float64 = p * L
	var q float64 = EK / denom
	var EV float64 = µr + q*µfg

	var µsf float64 = (L * µfg) / denom
	var Dbf float64 = (Dfg + p*(1.0-p)*µsf*µsf + 2.0*Ctf*µsf) / denom
	var µbon float64 = Lt * µfg
	var Dbon float64 = L * Dbf
	var DX float64 = Dr + p*Dbon + p*(1.0-p)*µbon*µbon + 2.0*Ctr*µbon

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/p, EK, q)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µfg*100, EV*100)
	}
	slot.Print_all(w, sp, s, EV, DX)
	slot.Print_bonusbuy(w, sp, s, EV, 1, µfg, EK)
	return EV, DX
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	var g = NewGame(sp.Sel)
	var s = slot.NewSnapFlat(sn, 5).SetCost(g.Cost())

	var calc = func(w io.Writer) (float64, float64) {
		return Parsheet(w, sp, s)
	}

	return slot.ScanReels(ctx, sp, s, g, calc)
}
