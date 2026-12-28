package slot

import (
	"fmt"
	"io"
	"math"
)

type MiniGame struct {
	ID   int
	E, D float64
	Line bool
	Name string
}

// Parsheet for simple slot model (without free games and bonuses).
func Parsheet_simple(w io.Writer, sp *ScanPar, s MathSimulator) (float64, float64) {
	var µ, D = EvD(s)
	if sp.IsMain() {
		fmt.Fprintf(w, "RTP = %.8g%%\n", µ*100)
	}
	Print_all(w, sp, s, µ, D)
	return µ, D
}

// Parsheet_simplebon computes EV and DX for a single-reel slot with
// bonus mini-games and no free spins.
func Parsheet_simplebon(w io.Writer, sp *ScanPar, ss MathSimulator, mg []MiniGame) (float64, float64) {
	var N = ss.N()
	var sel = float64(sp.Sel)
	var µ, D = EvD(ss)

	// mini-games
	var µmini, Dmini, cb float64
	for _, b := range mg {
		var c = ss.Cb(b.ID)
		var p = c / N
		var µbet = b.E
		var Dbet = b.D
		if b.Line {
			µbet /= sel
			Dbet /= sel * sel
		}
		µmini += p * µbet
		Dmini += p * (Dbet + µbet*µbet)
		cb += c
	}
	Dmini -= µmini * µmini

	var HRmini = cb / N
	var µb = 0.0
	if HRmini > 0 {
		µb = µmini / HRmini
	}
	var µtb = ss.MuTB()

	// exact covariance between base reel payout and mini-game payout
	var Cxy = HRmini*µtb*µb - µ*µmini

	// result
	var EV = µ + µmini
	var DX = D + Dmini + 2*Cxy

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		for _, b := range mg {
			var p = ss.Cb(b.ID) / N
			var µbet = b.E
			var Dbet = b.D
			if b.Line {
				µbet /= sel
				Dbet /= sel * sel
			}
			var µi = p * µbet
			var Di = p * (Dbet + (1-p)*µbet*µbet)
			fmt.Fprintf(w, "%s: HRbon = 1/%.5g, µ[bon] = %.5g%%, σ[bon] = %.5g, Cbuy = %.5g\n",
				b.Name, 1/p, µi*100, math.Sqrt(Di), b.E/EV)
		}
		if len(mg) > 1 {
			fmt.Fprintf(w, "HRmini = 1/%.5g, µ[mini] = %.5g%%, σ[mini] = %.5g\n",
				1/HRmini, µmini*100, math.Sqrt(Dmini))
		}
		fmt.Fprintf(w, "RTP = %.5g + %.5g = %.8g%%\n", µ*100, µmini*100, EV*100)
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of the spins\n", D, D/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) mini-game variance per spin\n", Dmini, Dmini/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance between reel wins and mini-games\n", 2*Cxy, 2*Cxy/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	Print_all(w, sp, ss, EV, DX)
	return EV, DX
}

// Parsheet for model with identical rules and symbol payout structures
// between base paid spins and free bonus spins, recursive re-triggers
// during free spins, and a global multiplier `m` applied during bonus rounds.
func Parsheet_singlereelrecur(w io.Writer, sp *ScanPar, s MathSimulator, m float64) (float64, float64) {
	var µ, D = EvD(s)
	var HRfg, EK, EK2 = Efs(s)
	var Leff = EK / HRfg
	var VarK = EK2 - EK*EK
	var SEK = 1 / (1 - EK)
	var q = EK * SEK
	var VarNfg = VarK * SEK * SEK * SEK
	var µtf = s.MuTF()
	var Ctr = HRfg * (µtf - µ)
	var Cxk = Leff * Ctr

	var EV = µ * (1 + m*q)
	var DX1 = D * (1 + q*m*m)                   // primary contribution of the reels
	var DX2 = m * m * µ * µ * VarNfg            // contribution of run-length variation
	var DX3 = 2 * m * µ * SEK * Cxk * (1 + q*m) // covariance contribution of the trigger
	var DX = DX1 + DX2 + DX3

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		if HRfg > 0 {
			fmt.Fprintf(w, "free: HRfg = 1/%.5g, <L> = %.5g, q = %.5g\n", 1/HRfg, Leff, q)
		}
		if m > 1 {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g*%.5g) = %.8g%%\n", µ*100, q, m, EV*100)
		} else {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g) = %.8g%%\n", µ*100, q, EV*100)
		}
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) primary contribution of the reels\n", DX1, DX1/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) contribution of run-length variation\n", DX2, DX2/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance contribution of the trigger\n", DX3, DX3/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	Print_all(w, sp, s, EV, DX)
	Print_bonusbuy(w, sp, s, EV, m, µ, EK)
	return EV, DX
}

func Parsheet_singlereelrecurbon(w io.Writer, sp *ScanPar, s MathSimulator, m float64, mg []MiniGame) (float64, float64) {
	var N = s.N()
	var sel = float64(sp.Sel)
	var µ, D = EvD(s)
	var HRfg, EK, EK2 = Efs(s)
	var Leff = EK / HRfg

	// mini-games
	var µmini, Dmini, cb float64
	for _, b := range mg {
		var c = s.Cb(b.ID)
		var p = c / N
		var µbet = b.E
		var Dbet = b.D
		if b.Line {
			µbet /= sel
			Dbet /= sel * sel
		}
		µmini += p * µbet
		Dmini += p * (Dbet + µbet*µbet)
		cb += c
	}
	Dmini -= µmini * µmini

	var HRmini = cb / N
	var µb = µmini / HRmini
	var µtb = s.MuTB()
	var µtf = s.MuTF()

	// covariance
	var Cxy = HRmini*µtb*µb - µ*µmini
	var Cxk = Leff * HRfg * (µtf - µ)
	var Cyk = -µmini * EK

	// variance
	var µspin = µ + µmini
	var Dspin = D + Dmini + 2*Cxy
	var VarK = EK2 - EK*EK
	var SEK = 1 / (1 - EK)
	var q = EK * SEK
	var VarNfg = VarK * SEK * SEK * SEK

	// result
	var EV = µspin * (1 + m*q)
	var DX1 = Dspin * (1 + q*m*m)                           // primary contribution of the reels
	var DX2 = m * m * µspin * µspin * VarNfg                // contribution of run-length variation
	var DX3 = 2 * m * µspin * SEK * (Cxk + Cyk) * (1 + q*m) // covariance contribution of the trigger
	var DX = DX1 + DX2 + DX3

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		if HRfg > 0 {
			fmt.Fprintf(w, "free: HRfg = 1/%.5g, <L> = %.5g, q = %.5g\n", 1/HRfg, Leff, q)
		}
		for _, b := range mg {
			var p = s.Cb(b.ID) / N
			var µbet = b.E
			var Dbet = b.D
			if b.Line {
				µbet /= sel
				Dbet /= sel * sel
			}
			var µi = p * µbet
			var Di = p * (Dbet + (1-p)*µbet*µbet)
			fmt.Fprintf(w, "%s: HRbon = 1/%.5g, µ[bon] = %.5g%%, σ[bon] = %.5g, Cbuy = %.5g\n",
				b.Name, 1/p, µi*100, math.Sqrt(Di), b.E/EV)
		}
		if len(mg) > 1 {
			fmt.Fprintf(w, "HRmini = 1/%.5g, µ[mini] = %.5g%%, σ[mini] = %.5g\n",
				1/HRmini, µmini*100, math.Sqrt(Dmini))
		}
		if m > 1 {
			fmt.Fprintf(w, "RTP = (%.5g + %.5g)*(1 + %.5g*%.5g) = %.8g%%\n", µ*100, µmini*100, q, m, EV*100)
		} else {
			fmt.Fprintf(w, "RTP = (%.5g + %.5g)*(1 + %.5g) = %.8g%%\n", µ*100, µmini*100, q, EV*100)
		}
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) primary contribution of the reels\n", DX1, DX1/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) contribution of run-length variation\n", DX2, DX2/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance contribution of the trigger\n", DX3, DX3/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	Print_all(w, sp, s, EV, DX)
	Print_bonusbuy(w, sp, s, EV, m, µ, EK)
	return EV, DX
}

// Parsheet for model with different reel lengths, independent counters
// for each set, recursive re-triggers within bonus spins (which evaluate
// on the bonus reel set), and a multiplier `m` applied to bonus spins.
func Parsheet_dualreelrecur(w io.Writer, sp *ScanPar, sr, sf MathSimulator) (float64, float64) {
	const m = 1

	// regular reels parameters
	var µr, Dr = EvD(sr)
	var pr, EKr, EK2r = Efs(sr)
	var Leffr = EKr / pr
	var VarKr = EK2r - EKr*EKr
	var µtfr = sr.MuTF()
	var Cxkr = Leffr * pr * (µtfr - µr)

	// bonus reels parameters
	var µf, Df = EvD(sf)
	var pf, EKf, EK2f = Efs(sf)
	var Lefff = EKf / pf
	var VarKf = EK2f - EKf*EKf
	var µtff = sf.MuTF()
	var Cxkf = Lefff * pf * (µtff - µf)

	// aggregate parameters
	var SEK = 1 / (1 - EKf)
	var q = EKr * SEK
	var VarNfg = VarKr*SEK*SEK + VarKf*EKr*SEK*SEK*SEK

	var EV = µr + q*m*µf
	var DX1 = Dr                                   // variance of the underlying spins
	var DX2 = q * m * m * Df                       // payout variance within free spins
	var DX3 = m * m * µf * µf * VarNfg             // variance in the length of and entries into bonus rounds
	var DX4 = 2 * m * µf * SEK * (Cxkr + q*m*Cxkf) // covariance contribution of trigger and re-trigger spins
	var DX = DX1 + DX2 + DX3 + DX4

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, <L> = %.5g, q = %.5g\n", 1/pr, Leffr, q)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µf*100, EV*100)
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of the underlying spins\n", DX1, DX1/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) payout variance within free spins\n", DX2, DX2/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of total free spin series length\n", DX3, DX3/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance of trigger and re-trigger spins\n", DX4, DX4/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	Print_all(w, sp, sr, EV, DX)
	Print_bonusbuy(w, sp, sr, EV, 1, µf, EKf)
	return EV, DX
}

func Parsheet_dualreelrecurbon(w io.Writer, sp *ScanPar, sr, sf MathSimulator, mg []MiniGame) (float64, float64) {
	const m = 1
	var sel = float64(sp.Sel)

	// regular reels parameters
	var Nr = sr.N()
	var µr, Dr = EvD(sr)
	var pr, EKr, EK2r = Efs(sr)
	var Leffr = EKr / pr
	var µtfr = sr.MuTF()
	var µtbr = sr.MuTB()
	var µminir, Dminir, cbr float64
	for _, b := range mg {
		var c = sr.Cb(b.ID)
		var p = c / Nr
		var µbet = b.E
		var Dbet = b.D
		if b.Line {
			µbet /= sel
			Dbet /= sel * sel
		}
		µminir += p * µbet
		Dminir += p * (Dbet + µbet*µbet)
		cbr += c
	}
	Dminir -= µminir * µminir

	var HRminir = cbr / Nr
	var µbr float64
	if cbr > 0 {
		µbr = µminir / HRminir
	}
	var Cxyr = HRminir*µtbr*µbr - µr*µminir
	var Cxkr = Leffr * pr * (µtfr - µr)
	var Cykr = -µminir * EKr

	var µspinr = µr + µminir
	var Dspinr = Dr + Dminir + 2*Cxyr
	var Cspinkr = Cxkr + Cykr
	var VarKr = EK2r - EKr*EKr

	// bonus reels parameters
	var Nf = sf.N()
	var µf, Df = EvD(sf)
	var pf, EKf, EK2f = Efs(sf)
	var Lefff = EKf / pf
	var µtff = sf.MuTF()
	var µtbf = sf.MuTB()
	var µminif, Dminif, cbf float64
	for _, b := range mg {
		var c = sf.Cb(b.ID)
		var p = c / Nf
		var µbet = b.E
		var Dbet = b.D
		if b.Line {
			µbet /= sel
			Dbet /= sel * sel
		}
		µminif += p * µbet
		Dminif += p * (Dbet + µbet*µbet)
		cbf += c
	}
	Dminif -= µminif * µminif

	var HRminif = cbf / Nf
	var µbf float64
	if cbf > 0 {
		µbf = µminif / HRminif
	}
	var Cxyf = HRminif*µtbf*µbf - µf*µminif
	var Cxkf = Lefff * pf * (µtff - µf)
	var Cykf = -µminif * EKf

	var µfg = m * (µf + µminif)
	var Dfg = m * m * (Df + Dminif + 2*Cxyf)
	var Cspinkf = m * (Cxkf + Cykf)
	var VarKf = EK2f - EKf*EKf

	// aggregate parameters
	var SEK = 1 / (1 - EKf)
	var q = EKr * SEK
	var VarNfg = VarKr*SEK*SEK + VarKf*EKr*SEK*SEK*SEK

	var EV = µspinr + q*µfg
	var DX1 = Dspinr                                // variance of the underlying spins
	var DX2 = q * Dfg                               // payout variance within free spins
	var DX3 = µfg * µfg * VarNfg                    // variance in the length of and entries into bonus rounds
	var DX4 = 2 * µfg * SEK * (Cspinkr + q*Cspinkf) // covariance contribution of trigger and re-trigger spins
	var DX = DX1 + DX2 + DX3 + DX4

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, <L> = %.5g, q = %.5g\n", 1/pr, Leffr, q)
		for _, b := range mg {
			var p = sr.Cb(b.ID) / Nr
			var µbet = b.E
			var Dbet = b.D
			if b.Line {
				µbet /= sel
				Dbet /= sel * sel
			}
			var µi = p * µbet
			var Di = p * (Dbet + (1-p)*µbet*µbet)
			fmt.Fprintf(w, "%s: HRbon = 1/%.5g, µ[bon] = %.5g%%, σ[bon] = %.5g, Cbuy = %.5g\n",
				b.Name, 1/p, µi*100, math.Sqrt(Di), b.E/EV)
		}
		if len(mg) > 1 {
			fmt.Fprintf(w, "HRmini = 1/%.5g, µ[mini] = %.5g%%, σ[mini] = %.5g\n",
				1/HRminir, µminir*100, math.Sqrt(Dminir))
		}
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µf*100, EV*100)
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of the underlying spins\n", DX1, DX1/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) payout variance within free spins\n", DX2, DX2/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of total free spin series length\n", DX3, DX3/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance of trigger and re-trigger spins\n", DX4, DX4/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	Print_all(w, sp, sr, EV, DX)
	Print_bonusbuy(w, sp, sr, EV, 1, µf, EKf)
	return EV, DX
}

// Parsheet to calculate bonus reel in dual-reel set model.
func Parsheet_affixonce(w io.Writer, sp *ScanPar, s MathSimulator, Lr, Lf float64) (float64, float64) {
	const m = 1
	var µ, D = EvD(s)
	var HRfg, EK, EK2 = Efs(s)
	var pf = HRfg                    // P
	var Pre = 1 - math.Pow(1-pf, Lr) // P(A)=1−(1−P)^N
	var EV = m * µ * (1 + Pre*Lf/Lr)
	var Etotal = Lr + Lf*Pre
	var Vlen = µ * µ * Lf * Lf * Pre * (1 - Pre)
	var DX = m * m * (Etotal*D + Vlen)
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, E[K2] = %.5g\n", 1/HRfg, EK, EK2)
		fmt.Fprintf(w, "RTP = %.5g*(1+%.5g) = %.8g%%\n", µ*100, Pre*Lf/Lr, EV*100)
	}
	Print_all(w, sp, s, EV, DX)
	return µ, D
}

// Parsheet for model utilizing two independent reel sets under the constraint
// that Free Spins can re-trigger at most once during a bonus feature.
func Parsheet_dualreelonce(w io.Writer, sp *ScanPar, sr, sf MathSimulator, Lr, Lf float64) (float64, float64) {
	const m = 1
	// regular reels parameters
	var µr, Dr = EvD(sr)
	var pr, EKr, EK2r = Efs(sr)
	var Lmr = EKr / pr
	var VarKr = EK2r - EKr*EKr
	var µtfr = sr.MuTF()
	var Cxkr = Lmr * pr * (µtfr - µr)
	// bonus reels parameters
	var µf, Df = EvD(sf)
	var pf, EKf, _ = Efs(sf)
	var µtff = sf.MuTF()
	var Cxkf = Lf * pf * (µtff - µf)
	// aggregate parameters
	var Pre = 1 - math.Pow(1-pf, Lmr)
	var q = EKr + pr*Lf*Pre

	var VarLex = pr*Lf*Lf*Pre*(1-Pre) + Pre*Pre*Lf*Lf*pr*(1-pr)
	var CovKrLex = Lr * Lf * Pre * pr * (1 - pr)
	var VarNfg = VarKr + 2*CovKrLex + VarLex
	var CovXrY = m * µf * (1 + Lf*Pre/Lmr) * Cxkr
	var Covint = pr * (Pre / pf) * (m * Cxkf) * (m * µf)

	var EV = µr + q*m*µf
	var DX1 = Dr                       // variance of the underlying spins
	var DX2 = q * m * m * Df           // payout variance within free spins
	var DX3 = m * m * µf * µf * VarNfg // variance of the bonus feature
	var DX4 = 2 * CovXrY               // covariance between regular and bonus features
	var DX5 = 2 * Covint               // covariance within the bonus feature
	var DX = DX1 + DX2 + DX3 + DX4 + DX5

	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, <L> = %.5g, q = %.5g\n", 1/pr, Lmr, q)
		fmt.Fprintf(w, "Pb = %.6g, Pre = 1/%.6g, E[Lex] = %.5g\n", pf, 1/Pre, Lf*Pre)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µf*100, EV*100)
	}
	if sp.IsDX() {
		fmt.Fprintln(w)
		fmt.Fprintf(w, "dispersion contribution by components:\n")
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of the underlying spins\n", DX1, DX1/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) payout variance within free spins\n", DX2, DX2/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) variance of the bonus feature\n", DX3, DX3/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance between regular and bonus\n", DX4, DX4/DX*100)
		fmt.Fprintf(w, "%.5g (%.3g%%) covariance within the bonus feature\n", DX5, DX5/DX*100)
		fmt.Fprintf(w, "%.8g (100%%) total dispersion\n", DX)
	}
	Print_all(w, sp, sr, EV, DX)
	Print_bonusbuy(w, sp, sr, EV, 1, µf, EKf)
	return EV, DX
}
