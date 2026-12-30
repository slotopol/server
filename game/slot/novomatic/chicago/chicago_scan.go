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
func Parsheet(w io.Writer, sp *slot.ScanPar, s slot.MathSimulator) (float64, float64) {
	const L = 12.0

	// Shared reel statistics
	var µr, Dr = slot.EvD(s)
	var p, _, _ = slot.Efs(s)
	var µt = s.MuTF()
	var Ctr = p * (µt - µr)

	// Single free spin parameters (X_fg = M * X)
	var µfg = Em * µr
	var Dfg = Em2*s.RM2() - µfg*µfg
	var Ctf = Em * Ctr

	// Aggregate cycle EV and DX
	var denom = 1.0 - L*p
	var Lt = L / denom
	var EK = p * L
	var q = EK / denom
	var EV = µr + q*µfg

	var µsf = (L * µfg) / denom
	var Dbf = (Dfg + p*(1.0-p)*µsf*µsf + 2.0*Ctf*µsf) / denom
	var µbon = Lt * µfg
	var Dbon = L * Dbf
	var DX1 = Dr
	var DX2 = p*Dbon + p*(1.0-p)*µbon*µbon
	var DX3 = 2.0 * Ctr * µbon
	var DX = DX1 + DX2 + DX3

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/p, EK, q)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µfg*100, EV*100)
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of the underlying spins\n", DX1, DX1/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) bonus series variance\n", DX2, DX2/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance of trigger spins\n", DX3, DX3/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	slot.Print_all(w, sp, s, EV, DX)
	slot.Print_bonusbuy(w, sp, s, EV, 1, µfg, EK)
	return EV, DX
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
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
