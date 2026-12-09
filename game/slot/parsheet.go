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

func Parsheet_simplebon(w io.Writer, sp *ScanPar, ss *StatSnap, mg []MiniGame) (float64, float64) {
	var N = ss.N()
	var µ, D = EvD(ss)
	var _, Etb = Etx(ss)
	// mini-games
	var µmini, Dmini, cb float64
	for _, b := range mg {
		var c = ss.Cb(b.ID)
		var p = c / N
		if b.Line {
			p /= float64(sp.Sel)
		}
		µmini += p * b.E
		Dmini += p * (b.D + b.E*b.E)
		cb += c
	}
	Dmini -= µmini * µmini
	var HRmini = cb / N
	var µb = µmini / HRmini
	// covariance
	var Cxy = Etb*µb - µ*µmini
	// result
	var EV = µ + µmini
	var DX = D + Dmini + 2*Cxy
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		for _, b := range mg {
			var p = ss.Cb(b.ID) / N
			if b.Line {
				p /= float64(sp.Sel)
			}
			var µi = p * b.E
			var Di = p * b.D
			var HRi = ss.Cb(b.ID) / N
			fmt.Fprintf(w, "%s: HRbon = 1/%.5g, µ[bon] = %.5g%%, σ[bon] = %.5g, Cbuy = %.5g\n", b.Name, 1/HRi, µi*100, math.Sqrt(Di), b.E/EV)
		}
		if len(mg) > 1 {
			fmt.Fprintf(w, "HRmini = 1/%.5g, µ[mini] = %.5g%%, σ[mini] = %.5g\n", 1/HRmini, µmini*100, math.Sqrt(Dmini))
		}
		fmt.Fprintf(w, "RTP = %.5g + %.5g = %.8g%%\n", µ*100, µmini*100, EV*100)
	}
	Print_all(w, sp, ss, EV, DX)
	return EV, DX
}

// Parsheet for model with identical rules and symbol payout structures
// between base paid spins and free bonus spins, recursive re-triggers
// during free spins, and a global multiplier `m` applied during bonus rounds.
func Parsheet_solereelrecur(w io.Writer, sp *ScanPar, s MathSimulator, m float64) (float64, float64) {
	var µ, D = EvD(s)
	var HRfg, EK, EK2 = Efs(s)
	var Etf, _ = Etx(s)
	var VarK = EK2 - EK*EK
	var SEK = 1 / (1 - EK)
	var q = EK * SEK
	var VarNfg = VarK * SEK * SEK * SEK
	var Cxk = Etf - µ*EK
	var EV = µ * (1 + m*q)
	var DX = D*(1+q*m*m) + m*m*µ*µ*VarNfg + 2*m*µ*SEK*Cxk*(1+q*m)
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EK, q)
		if m > 1 {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g*%.5g) = %.8g%%\n", µ*100, q, m, EV*100)
		} else {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g) = %.8g%%\n", µ*100, q, EV*100)
		}
	}
	Print_all(w, sp, s, EV, DX)
	Print_bonusbuy(w, sp, s, EV, m, µ, EK)
	return EV, DX
}

func Parsheet_solereelrecurbon(w io.Writer, sp *ScanPar, ss *StatSnap, m float64, mg []MiniGame) (float64, float64) {
	var N = ss.N()
	var µ, D = EvD(ss)
	var HRfg, EK, EK2 = Efs(ss)
	var Etf, Etb = Etx(ss)
	// mini-games
	var µmini, Dmini, cb float64
	for _, b := range mg {
		var c = ss.Cb(b.ID)
		var p = c / N
		if b.Line {
			p /= float64(sp.Sel)
		}
		µmini += p * b.E
		Dmini += p * (b.D + b.E*b.E)
		cb += c
	}
	Dmini -= µmini * µmini
	var HRmini = cb / N
	var µb = µmini / HRmini
	// covariance
	var Cxy = Etb*µb - µ*µmini
	var Cxk = Etf - µ*EK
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
	var DX = Dspin*(1+q*m*m) + m*m*µspin*µspin*VarNfg + 2*m*µspin*SEK*(Cxk+Cyk)*(1+q*m)
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EK, q)
		for _, b := range mg {
			var p = ss.Cb(b.ID) / N
			if b.Line {
				p /= float64(sp.Sel)
			}
			var µi = p * b.E
			var Di = p * (b.D + b.E*b.E)
			var HRi = ss.Cb(b.ID) / N
			fmt.Fprintf(w, "%s: HRbon = 1/%.5g, µ[bon] = %.5g%%, σ[bon] = %.5g, Cbuy = %.5g\n", b.Name, 1/HRi, µi*100, math.Sqrt(Di), b.E/EV)
		}
		if len(mg) > 1 {
			fmt.Fprintf(w, "HRmini = 1/%.5g, µ[mini] = %.5g%%, σ[mini] = %.5g\n", 1/HRmini, µmini*100, math.Sqrt(Dmini))
		}
		if m > 1 {
			fmt.Fprintf(w, "RTP = (%.5g + %.5g)*(1 + %.5g*%.5g) = %.8g%%\n", µ*100, µmini*100, q, m, EV*100)
		} else {
			fmt.Fprintf(w, "RTP = (%.5g + %.5g)*(1 + %.5g) = %.8g%%\n", µ*100, µmini*100, q, EV*100)
		}
	}
	Print_all(w, sp, ss, EV, DX)
	Print_bonusbuy(w, sp, ss, EV, m, µ, EK)
	return EV, DX
}

// Parsheet for model with different reel lengths, independent counters
// for each set, recursive re-triggers within bonus spins (which evaluate
// on the bonus reel set), and a multiplier `m` applied to bonus spins.
func Parsheet_dualreelrecur(w io.Writer, sp *ScanPar, sr MathSimulator, sf MathSimulator) (float64, float64) {
	const m = 1
	// regular reels parameters
	var µr, Dr = EvD(sr)
	var HRfg, EKr, EK2r = Efs(sr)
	var Etfr, _ = Etx(sr)
	var VarKr = EK2r - EKr*EKr
	var Cxkr = Etfr - µr*EKr
	// bonus reels parameters
	var µf, Df = EvD(sf)
	var _, EKf, EK2f = Efs(sf)
	var Etff, _ = Etx(sf)
	var VarKf = EK2f - EKf*EKf
	var Cxkf = Etff - µf*EKf
	// aggregate parameters
	var SEK = 1 / (1 - EKf)
	var q = EKr * SEK
	var VarNfg = VarKr*SEK*SEK + VarKf*EKr*SEK*SEK*SEK
	var EV = µr + q*m*µf
	var DX = Dr + m*m*(µf*µf*VarNfg+q*Df) + 2*m*µf*SEK*(Cxkr+q*m*Cxkf)
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EKr, q)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µf*100, EV*100)
	}
	Print_all(w, sp, sr, EV, DX)
	Print_bonusbuy(w, sp, sr, EV, 1, µf, EKf)
	return EV, DX
}

func Parsheet_dualreelrecurbon(w io.Writer, sp *ScanPar, sr *StatSnap, sf *StatSnap, mg []MiniGame) (float64, float64) {
	const m = 1
	// regular reels parameters
	var Nr = sr.N()
	var µr, Dr = EvD(sr)
	var HRfg, EKr, EK2r = Efs(sr)
	var Etfr, Etbr = Etx(sr)
	var µminir, Dminir, cbr float64
	for _, b := range mg {
		var c = sr.Cb(b.ID)
		var p = c / Nr
		if b.Line {
			p /= float64(sp.Sel)
		}
		µminir += p * b.E
		Dminir += p * (b.D + b.E*b.E)
		cbr += c
	}
	Dminir -= µminir * µminir
	var HRminir = cbr / Nr
	var µbr float64
	if cbr > 0 {
		µbr = µminir / HRminir
	}
	var Cxyr = Etbr*µbr - µr*µminir
	var Cxkr = Etfr - µr*EKr
	var Cykr = -µminir * EKr
	var µspinr = µr + µminir
	var Dspinr = Dr + Dminir + 2*Cxyr
	var Cspinkr = Cxkr + Cykr
	var VarKr = EK2r - EKr*EKr
	// bonus reels parameters
	var Nf = sf.N()
	var µf, Df = EvD(sf)
	var _, EKf, EK2f = Efs(sf)
	var Etff, Etbf = Etx(sf)
	var µminif, Dminif, cbf float64
	for _, b := range mg {
		var c = sf.Cb(b.ID)
		var p = c / Nf
		if b.Line {
			p /= float64(sp.Sel)
		}
		µminif += p * b.E
		Dminif += p * (b.D + b.E*b.E)
		cbf += c
	}
	Dminif -= µminif * µminif
	var HRminif = cbf / Nf
	var µbf float64
	if cbf > 0 {
		µbf = µminif / HRminif
	}
	var Cxyf = Etbf*µbf - µf*µminif
	var Cxkf = Etff - µf*EKf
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
	var DX = Dspinr + q*Dfg + µfg*µfg*VarNfg + 2*µfg*SEK*(Cspinkr+q*Cspinkf)
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EKr, q)
		for _, b := range mg {
			var p = sr.Cb(b.ID) / Nr
			if b.Line {
				p /= float64(sp.Sel)
			}
			var µi = p * b.E
			var Di = p * (b.D + b.E*b.E)
			var HRi = sr.Cb(b.ID) / Nr
			fmt.Fprintf(w, "%s: HRbon = 1/%.5g, µ[bon] = %.5g%%, σ[bon] = %.5g, Cbuy = %.5g\n", b.Name, 1/HRi, µi*100, math.Sqrt(Di), b.E/EV)
		}
		if len(mg) > 1 {
			fmt.Fprintf(w, "HRmini = 1/%.5g, µ[mini] = %.5g%%, σ[mini] = %.5g\n", 1/HRminir, µminir*100, math.Sqrt(Dminir))
		}
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µf*100, EV*100)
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
	if sp.IsFG() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µ*100, math.Sqrt(D))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, E[K2] = %.5g\n", 1/HRfg, EK, EK2)
		fmt.Fprintf(w, "RTP = %.5g*(1+%.5g) = %.8g%%\n", µ*100, Pre*Lf/Lr, EV*100)
	}
	Print_all(w, sp, s, EV, DX)
	return µ, D
}

// Parsheet for model utilizing two independent reel sets under the constraint
// that Free Spins can re-trigger at most once during a bonus feature.
func Parsheet_dualreelonce(w io.Writer, sp *ScanPar, sr MathSimulator, sf MathSimulator, Lr, Lf float64) (float64, float64) {
	const m = 1
	// regular reels parameters
	var µr, Dr = EvD(sr)
	var HRfg, EKr, EK2r = Efs(sr)
	var Etfr, _ = Etx(sr)
	var VarKr = EK2r - EKr*EKr
	var Cxkr = Etfr - µr*EKr
	// bonus reels parameters
	var µf, Df = EvD(sf)
	var pf, EKf, _ = Efs(sf)
	var Etff, _ = Etx(sf)
	var Cxkf = Etff - µf*pf*Lf
	// aggregate parameters
	var Pre = 1 - math.Pow(1-pf, Lr)
	var q = EKr + HRfg*Lf*Pre
	var CovXrY = m * µf * (1 + Lf*Pre/Lr) * Cxkr
	var Covint = HRfg * (Pre / pf) * (m * Cxkf) * (m * µf)
	var VarLex = HRfg*Lf*Lf*Pre*(1-Pre) + Pre*Pre*Lf*Lf*HRfg*(1-HRfg)
	var CovKrLex = Lr * Lf * Pre * HRfg * (1 - HRfg)
	var VarNfg = VarKr + 2*CovKrLex + VarLex
	var EV = µr + q*m*µf
	var DX = Dr + m*m*(µf*µf*VarNfg+q*Df) + 2*CovXrY + 2*Covint
	if sp.IsMain() {
		fmt.Fprintf(w, "base: µ = %.8g%%, σ[base] = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EKr, q)
		fmt.Fprintf(w, "Pb = %.6g, Pre = %.6g, E[Lex] = %.5g\n", pf, Pre, Lf*Pre)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µf*100, EV*100)
	}
	Print_all(w, sp, sr, EV, DX)
	Print_bonusbuy(w, sp, sr, EV, 1, µf, EKf)
	return EV, DX
}
