package fairyqueen

import (
	"context"
	"fmt"
	"io"
	"math"
	"os"

	"github.com/slotopol/server/game/slot"
)

func BruteForce5x3es2(ctx context.Context, sp *slot.ScanPar, s slot.Simulator, g *Game, reels slot.Reelx) {
	var tn64 = uint64(sp.TN)
	var r3 = reels.Reel(3)
	var r4 = reels.Reel(4)
	var r5 = reels.Reel(5)

	var final = make(chan slot.Simulator)
	defer close(final)

	for ti := range tn64 {
		var local = s.Clone()
		var wgame = g.Clone()
		var N uint64
		go func() {
			var wins slot.Wins
			for i3 := range r3[:len(r3)-2] {
				wgame.SetCol(3, r3, i3)
				for i4 := range r4[:len(r4)-2] {
					wgame.SetCol(4, r4, i4)
					for i5 := range r5[:len(r5)-2] {
						N++
						if N&0xFFF == 0 {
							select {
							case <-ctx.Done():
								return
							default:
							}
						}
						if N%tn64 != ti {
							continue
						}
						wgame.SetCol(5, r5, i5)
						local.Simulate(wgame, &wins, sp.MRTP)
						wins.Reset()
					}
				}
			}
			final <- local
		}()
	}
	for range tn64 {
		select {
		case <-ctx.Done():
			return
		case local := <-final:
			s.Add(local)
		}
	}
}

func BruteForce5x3es3(ctx context.Context, sp *slot.ScanPar, s slot.Simulator, g *Game, reels slot.Reelx) {
	var tn64 = uint64(sp.TN)
	var r4 = reels.Reel(4)
	var r5 = reels.Reel(5)

	var final = make(chan slot.Simulator)
	defer close(final)

	for ti := range tn64 {
		var local = s.Clone()
		var wgame = g.Clone().(*Game)
		var N uint64
		go func() {
			var wins slot.Wins
			for i4 := range r4[:len(r4)-2] {
				wgame.SetCol(4, r4, i4)
				for i5 := range r5[:len(r5)-2] {
					N++
					if N&0xFFF == 0 {
						select {
						case <-ctx.Done():
							return
						default:
						}
					}
					if N%tn64 != ti {
						continue
					}
					wgame.SetCol(5, r5, i5)
					local.Simulate(wgame, &wins, sp.MRTP)
					wins.Reset()
				}
			}
			final <- local
		}()
	}
	for range tn64 {
		select {
		case <-ctx.Done():
			return
		case local := <-final:
			s.Add(local)
		}
	}
}

func RawBonID(aid string, sp *slot.ScanPar, es slot.Sym) string {
	return fmt.Sprintf(aid+"/raw/bon/%d/%d", sp.Sel, es)
}

func ScanReelsBon(ctx context.Context, sp *slot.ScanPar,
	ss slot.Simulator, g *Game, calc slot.CalcFunc) (float64, float64) {
	var ctx2, cancel2 = context.WithCancel(ctx)
	defer cancel2()
	var reels = g.GetReels(sp.MRTP)
	switch ReelNumBon[g.ES-1] {
	case 2:
		sp.Total = uint64(len(reels.Reel(3))-2) * uint64(len(reels.Reel(4))-2) * uint64(len(reels.Reel(5))-2)
		BruteForce5x3es2(ctx2, sp, ss, g, reels)
	case 3:
		sp.Total = uint64(len(reels.Reel(4))-2) * uint64(len(reels.Reel(5))-2)
		BruteForce5x3es3(ctx2, sp, ss, g, reels)
	default:
		panic("no way to here")
	}
	return calc(io.Discard)
}

var wi [sn]float64

func setupw() {
	var N = float64(len(ReelExpSym))
	for _, sym := range ReelExpSym {
		wi[sym-1] += 1.0 / N
	}
}

// custom parsheet
func Parsheet(w io.Writer, sp *slot.ScanPar, sr slot.MathSimulator, sf []slot.MathSimulator) (float64, float64) {
	const Lr, Lf = 10.0, 10.0
	// regular reels parameters
	var µr, Dr = slot.EvD(sr)
	var pr, _, _ = slot.Efs(sr)
	var HRfg = pr
	var µtr = sr.MuTF()
	var Ctr = pr * (µtr - µr)
	// bonus reels parameters
	var µfg, Dfg float64
	var pf, µtfSum float64
	for i, s := range sf {
		if s == nil {
			continue
		}
		var µfi = s.RM1()
		µfg += wi[i] * µfi
		var pfi, _, _ = slot.Efs(s)
		pf += wi[i] * pfi
		var µtfi = s.MuTF()
		µtfSum += wi[i] * pfi * µtfi
		Dfg += wi[i] * s.RM2()
	}
	var µtf float64
	if pf > 0 {
		µtf = µtfSum / pf
	}
	Dfg -= µfg * µfg
	var Ctf = pf * (µtf - µfg)

	// aggregate parameters
	var Lt = Lr / (1 - Lf*pf)
	var EK = Lt * pf
	var q = pr * Lt
	var EV = µr + q*µfg
	var µsf = Lf * µfg / (1 - Lf*pf)
	var Dbf = (Dfg + pf*(1-pf)*µsf*µsf + 2*Ctf*µsf) / (1 - Lf*pf)
	var µbon = Lt * µfg
	var Dbon = Lr * Dbf
	var DX1 = Dr
	var DX2 = pr*Dbon + pr*(1-pr)*µbon*µbon
	var DX3 = 2 * Ctr * µbon
	var DX = DX1 + DX2 + DX3

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EK, q)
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
	slot.Print_all(w, sp, sr, EV, DX)
	if sp.IsBuy() {
		var cost = sr.Cost()
		var Wtr = cost * µtr
		var Wfg = Wtr + cost*µbon
		var Cbuy = Wfg / EV
		fmt.Fprintln(w)
		fmt.Fprintf(w, "feature buy:\n")
		fmt.Fprintf(w, "<L> = %.5g, <Wtr> = %.5g, Wfg = %.5g, Cbuy = %.5g\n", Lr, Wtr, Wfg, Cbuy)
	}
	return EV, DX
}

func CalcStat(ctx context.Context, sp *slot.ScanPar) (float64, float64) {
	setupw()
	var stage int
	var sf = make([]slot.MathSimulator, sn)
	var es slot.Sym
	for es = 2; es <= sn; es++ {
		stage++
		fmt.Printf("\n(%d/%d) free games for expanding symbol [%d]\n", stage, sn, es)
		var gf = NewGame(sp.Sel)
		gf.FSR = 10 // set free spins mode
		gf.ES = es
		var x slot.Pos
		for x = 1; x <= ReelNumBon[es-1]; x++ {
			if es != scat {
				gf.SetSym(x, 1, es)
				gf.SetSym(x, 2, es)
				gf.SetSym(x, 3, es)
			} else {
				gf.SetSym(x, 1, 0)
				gf.SetSym(x, 2, scat)
				gf.SetSym(x, 3, 0)
			}
		}
		var id = RawBonID(aid, sp, es)
		var s = slot.GetSnap(id, sp)
		sf[es-1] = s
		var calcf = func(w io.Writer) (float64, float64) {
			if sp.IsMain() {
				fmt.Fprintf(w, "w[%d] = 1/%.5g\n", es, 1/wi[es-1])
			}
			return slot.Parsheet_singlereelrecur(w, sp.Affix(), s, 1)
		}
		ScanReelsBon(ctx, sp, s, gf, calcf)
		calcf(os.Stdout)
	}

	stage++
	fmt.Printf("\n(%d/%d) regular reels calculations\n", stage, sn)
	var gr = NewGame(sp.Sel)
	var idr = slot.RawRegLID(aid, sp, ReelsMap)
	var sr = slot.GetSnap(idr, sp)

	var calc = func(w io.Writer) (float64, float64) {
		return Parsheet(w, sp, sr, sf)
	}

	return slot.ScanReels(ctx, sp, sr, gr, calc)
}

func init() {
	slot.MakeRouter[aid+"/raw/**"] = func() any {
		return slot.NewSnapFlat(sn, 5)
	}
}
