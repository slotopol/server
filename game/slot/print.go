package slot

import (
	"fmt"
	"io"
	"math"
	"sort"

	"github.com/slotopol/server/game"
	pm "github.com/slotopol/server/parmath"
	"github.com/slotopol/server/util"
)

func Print_delta(w io.Writer, sp *ScanPar, ss MathSimulator, µ, D float64) {
	if !sp.IsVI() {
		return
	}
	if math.IsNaN(D) || D == 0 {
		return
	}
	if sp.Method == game.CMbruteforce {
		return
	}
	var σ = math.Sqrt(D)
	var vi = pm.Ztwo(sp.Conf) * σ
	var N = ss.N()
	var Δ = vi / math.Sqrt(N)
	fmt.Fprintf(w, "Δ[%.4g%%] = %.4g%%, {%.8g...%.8g}\n", sp.Conf*100, Δ*100, (µ-Δ)*100, (µ+Δ)*100)
}

func Print_vi(w io.Writer, sp *ScanPar, µ, D float64) {
	if !sp.IsVI() {
		return
	}
	if math.IsNaN(D) || D == 0 {
		fmt.Fprintln(w, "volatility is N/A")
		return
	}
	var σ = math.Sqrt(D)
	var vi = pm.Ztwo(sp.Conf) * σ
	var cv = σ / µ
	fmt.Fprintf(w, "σ = %.6g, CV = %.6g, VI[%.4g%%] = %.6g (%s)\n", σ, cv, sp.Conf*100, vi, pm.VIname5[pm.VIclass5(σ)])
}

func Print_skew(w io.Writer, sp *ScanPar, ss MathSimulator, µ, D float64) {
	if !sp.IsSkew() {
		return
	}
	if math.IsNaN(D) || D == 0 {
		fmt.Fprintln(w, "skewness and kurtosis is N/A")
		return
	}
	var m3, m4 = ss.Tail()
	var µ3 = m3 - 3*µ*D - µ*µ*µ
	var µ4 = m4 - 4*µ*µ3 - 6*µ*µ*D - µ*µ*µ*µ
	var σ = math.Sqrt(D)
	var γ1 = µ3 / σ / σ / σ // Skewness
	var β2 = µ4 / D / D     // Kurtosis
	var γ2 = β2 - 3         // Excess Kurtosis
	fmt.Fprintln(w)
	fmt.Fprintf(w, "skewness and kurtosis:\n")
	fmt.Fprintf(w, "µ3 = %.5g, µ4 = %.5g\n", µ3, µ4)
	fmt.Fprintf(w, "γ1 = %.5g, γ2 = %.5g\n", γ1, γ2)
	fmt.Fprintf(w, "Ncrit[%.4g%%] = %d\n", sp.Conf*100, int(pm.CornishFisherNcrit(pm.Ztwo(sp.Conf), γ1, γ2)+0.5))
}

func Print_ci(w io.Writer, sp *ScanPar, µ, D float64) {
	if !sp.IsCI() {
		return
	}
	if µ > pm.RTPconv {
		return
	}
	if math.IsNaN(D) || D == 0 {
		fmt.Fprintln(w, "convergence index is N/A")
		return
	}
	var σ = math.Sqrt(D)
	var z = pm.Zone(sp.Conf)
	var Nmax = pm.BRcasinoNmax(z, µ, σ)
	var BRmax = pm.BRcasinoMax(z, µ, σ)
	var ci = pm.CI(z, µ, σ)
	var BRci = pm.BRplayerCI(z, µ, σ)
	fmt.Fprintln(w)
	fmt.Fprintf(w, "bankroll and convergence:\n")
	fmt.Fprintf(w, "for casino: Nmax[%.4g%%] = %d, BR[Nmax] = %.8g\n", sp.Conf*100, int(Nmax+0.5), BRmax)
	fmt.Fprintf(w, "for player: CI[%.4g%%] = 4Nmax = %d, BR[CI] = %.8g\n", sp.Conf*100, int(ci+0.5), BRci)
}

func Print_cicf(w io.Writer, sp *ScanPar, ss MathSimulator, µ, D float64) {
	if !sp.IsCICF() {
		return
	}
	if µ > pm.RTPconv {
		return
	}
	if math.IsNaN(D) || D == 0 {
		return
	}
	var σ = math.Sqrt(D)
	var γ1, γ2 = Skew(ss, µ, D)
	var ciCF = pm.CFCI(sp.Conf, µ, σ, γ1, γ2)
	var NmaxCF = pm.CFBRcasinoNmax(sp.Conf, µ, σ, γ1, γ2)
	var BRciCF = pm.CFBRplayer(sp.Conf, µ, σ, γ1, γ2, ciCF)
	var BRmaxCF = pm.CFBRcasinoMax(sp.Conf, µ, σ, γ1, γ2)
	fmt.Fprintln(w)
	fmt.Fprintf(w, "skew-adjusted bankroll and convergence:\n")
	fmt.Fprintf(w, "for casino: Nmax[%.4g%%@CF] = %d, BR[Nmax@CF] = %.8g\n", sp.Conf*100, int(NmaxCF+0.5), BRmaxCF)
	fmt.Fprintf(w, "for player: CI[%.4g%%@CF] = %d, BR[CI@CF] = %.8g\n", sp.Conf*100, int(ciCF+0.5), BRciCF)
}

func Print_spread(w io.Writer, sp *ScanPar, µ, D float64) {
	if !sp.IsSpread() {
		return
	}
	if math.IsNaN(D) || D == 0 {
		fmt.Fprintln(w, "RTP spread is N/A")
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "RTP spread for spins number with confidence %.4g%%:\n", sp.Conf*100)
	var N = []int{1e3, 1e4, 1e5, 1e6, 1e7}
	var σ = math.Sqrt(D)
	var z = pm.Ztwo(sp.Conf)
	var vi = z * σ
	var ci = pm.CI(z, µ, σ)
	if ci < 1e7 {
		N = append(N, int(ci+0.5))
		sort.Ints(N)
	}
	for _, n := range N {
		var Δ = vi / math.Sqrt(float64(n))
		fmt.Fprintf(w, "%8d: %.2f%% ... %.2f%%\n", n, (µ-Δ)*100, (µ+Δ)*100)
	}
}

func Print_casc_metrics(w io.Writer, sp *ScanPar, ss *StatSnap) {
	if !sp.IsCM() {
		return
	}
	if len(ss.A) <= 1 {
		return // no cascades
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "cascade metrics:\n")
	var N = ss.N()
	var Ni = float64(ss.A[1].N) // current number
	var HRi, Kf = Ni / N, Ni / N
	fmt.Fprintf(w, "N[1] = %.10g, HR[1] = Kf1 = 1/%.5g\n", Ni, 1/HRi)
	var Np float64 // previous number
	for cfn := 2; cfn < len(ss.A); cfn++ {
		Np = Ni
		Ni = float64(ss.A[cfn].N)
		if Ni == 0 {
			break
		}
		HRi, Kf = Ni/N, Ni/Np
		if 1/HRi < 1e5 {
			fmt.Fprintf(w, "N[%d] = %.10g, HR[%d] = 1/%.5g, Kf%d = 1/%.5g\n", cfn, Ni, cfn, 1/HRi, cfn, 1/Kf)
		} else {
			fmt.Fprintf(w, "N[%d] = %.10g, HR[%d] = 1/%d, Kf%d = 1/%.5g\n", cfn, Ni, cfn, int(1/HRi), cfn, 1/Kf)
		}
	}
	fmt.Fprintf(w, "Mcm = %.5g, Ncm = %d\n", ss.Mcm(), ss.Ncm())
	fmt.Fprintf(w, "ACL = %.5g, σ[cm] = %.5g, Kfading = 1/%.5g\n", ss.ACL(), ss.SigmaCasc(), ss.Kfading())
}

func Print_buckets(w io.Writer, sp *ScanPar, ss *StatSnap, µ float64) {
	if !sp.IsBucket() {
		return
	}
	var N = ss.N()
	var Σ = ss.Sd[1] + ss.Sd[2] + ss.Sd[3] + ss.Sd[4] + ss.Sd[5]
	var HR0 = float64(ss.Cd[0]) / N
	var HR1, R1 = float64(ss.Cd[1]) / N, ss.Sd[1] / Σ
	var HR2, R2 = float64(ss.Cd[2]) / N, ss.Sd[2] / Σ
	var HR3, R3 = float64(ss.Cd[3]) / N, ss.Sd[3] / Σ
	var HR4, R4 = float64(ss.Cd[4]) / N, ss.Sd[4] / Σ
	var HR5, R5 = float64(ss.Cd[5]) / N, ss.Sd[5] / Σ
	var HRwin = float64(ss.Cd[1]+ss.Cd[2]+ss.Cd[3]+ss.Cd[4]+ss.Cd[5]) / N
	fmt.Fprintln(w)
	fmt.Fprintf(w, "payout distribution buckets:\n")
	fmt.Fprintf(w, "     interval     hit-rate  rate%%  rtp%%\n")
	fmt.Fprintf(w, "   0 <dead spin>: 1/%#.5g, %s %s\n", 1/HR0, p5f(0), p5f(0))
	fmt.Fprintf(w, "  1x <lower bet>: 1/%#.5g, %s %s\n", 1/HR1, p5f(R1*100), p5f(R1*100*µ))
	fmt.Fprintf(w, "  5x <small win>: 1/%#.5g, %s %s\n", 1/HR2, p5f(R2*100), p5f(R2*100*µ))
	fmt.Fprintf(w, " 20x <midst win>: 1/%#.5g, %s %s\n", 1/HR3, p5f(R3*100), p5f(R3*100*µ))
	fmt.Fprintf(w, "100x < big win >: 1/%#.5g, %s %s\n", 1/HR4, p5f(R4*100), p5f(R4*100*µ))
	fmt.Fprintf(w, "mega <super win>: 1/%#.5g, %s %s\n", 1/HR5, p5f(R5*100), p5f(R5*100*µ))
	fmt.Fprintf(w, "HRwin = 1/%.5g\n", 1/HRwin)
}

func p5f(p float64) string {
	if p != 0 {
		return fmt.Sprintf("%5.2f", p)
	} else {
		return "    0"
	}
}

func Print_symbols_contrib(w io.Writer, sp *ScanPar, ss *StatSnap, µ float64) {
	if !sp.IsSym() {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "symbols contribution to payouts:\n")
	fmt.Fprintf(w, "sym rate%%  rtp%% |")
	for x := range ss.A[0].S[0] {
		fmt.Fprintf(w, " %5d", x+1)
	}
	fmt.Fprintf(w, "\n")
	var ln = []float64{}
	var sum = ss.SumPays()
	for sym, pays := range ss.A[0].S {
		var cs = ss.SymPays(Sym(sym+1)) / sum
		fmt.Fprintf(w, "%2d: %s %s |", sym+1, p5f(cs*100), p5f(µ*cs*100))
		for x := range pays {
			var cx float64
			for cfn := range ss.A {
				cx += ss.A[cfn].S[sym][x]
			}
			cx /= sum
			if x < len(ln) {
				ln[x] += cx
			} else {
				ln = append(ln, cx)
			}
			fmt.Fprintf(w, " %s", p5f(cx*100))
		}
		fmt.Fprintf(w, "\n")
	}
	fmt.Fprintf(w, " Σ:   100 %s |", p5f(µ*100))
	for _, cx := range ln {
		fmt.Fprintf(w, " %s", p5f(cx*100))
	}
	fmt.Fprintf(w, "\n")
}

func Print_falls_contrib(w io.Writer, sp *ScanPar, ss *StatSnap, µ float64) {
	if !sp.IsCasc() {
		return
	}
	if len(ss.A) <= 1 {
		return // no cascades
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "cascades contribution to payouts:\n")
	fmt.Fprintf(w, "cfn rate%%  rtp%%\n")
	var sum = ss.SumPays()
	for cfn := range ss.A {
		var c = ss.A[cfn].SumPays() / sum
		fmt.Fprintf(w, "%2d: %s %s\n", cfn, p5f(c*100), p5f(µ*c*100))
		if c == 0 {
			break
		}
	}
}

func Print_raw(w io.Writer, sp *ScanPar, s MathSimulator) {
	if !sp.IsRaw() {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "simulator raw data:\n")
	var b, err = MarshalStatYAML(s)
	if err != nil {
		fmt.Fprintln(w, err.Error())
		return
	}
	fmt.Fprintln(w, util.B2S(b))
}

// Print_all assembles all print functions of parsheets.
func Print_all(w io.Writer, sp *ScanPar, s MathSimulator, µ, D float64) {
	Print_delta(w, sp, s, µ, D)
	Print_vi(w, sp, µ, D)
	Print_skew(w, sp, s, µ, D)
	Print_ci(w, sp, µ, D)
	Print_cicf(w, sp, s, µ, D)
	Print_spread(w, sp, µ, D)
	switch snap := s.(type) {
	case *StatSnap:
		Print_casc_metrics(w, sp, snap)
		Print_buckets(w, sp, snap, µ)
		Print_symbols_contrib(w, sp, snap, µ)
		Print_falls_contrib(w, sp, snap, µ)
	}
	Print_raw(w, sp, s)
}

// "Feature Buy" calculation for freespins.
func Print_bonusbuy(w io.Writer, sp *ScanPar, s MathSimulator, EV, m, µf, EKf float64) {
	if !sp.IsBuy() {
		return
	}
	var Cfg, Cfs, _ = s.FGC()
	var Stf, _ = s.Stx()
	var Lmr = Cfs / Cfg
	var Wmtr = Stf / Cfs
	var Wfg = Wmtr + m*Lmr/(1-EKf)*µf
	var Cbuy = Wfg / EV
	fmt.Fprintln(w)
	fmt.Fprintf(w, "feature buy:\n")
	fmt.Fprintf(w, "<L> = %.5g, <Wtr> = %.5g, Wfg = %.5g, Cbuy = %.5g\n", Lmr, Wmtr, Wfg, Cbuy)
}
