package slot

import (
	"fmt"
	"io"
	"math"
)

// Parsheet for simple slot model (without free games and bonuses).
func Parsheet_simple(w io.Writer, sp *ScanPar, s MathSimulator, cost float64) (float64, float64) {
	var µ, D = EvD(s, cost)
	if sp.IsMain() {
		fmt.Fprintf(w, "RTP = %.8g%%\n", µ*100)
	}
	Print_all(w, sp, s, µ, D)
	return µ, D
}

// Parsheet for model with identical rules and symbol payout structures
// between base paid spins and free bonus spins, recursive re-triggers
// during free spins, and a global multiplier `m` applied during bonus rounds.
func Parsheet_solereelrecur(w io.Writer, sp *ScanPar, s MathSimulator, cost float64, m float64) (float64, float64) {
	var µ, D = EvD(s, cost)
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
		fmt.Fprintf(w, "base: µ = %.8g%%, sigma(base) = %.6g\n", µ*100, math.Sqrt(D))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EK, q)
		if m > 1 {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g*%.5g) = %.8g%%\n", µ*100, q, m, EV*100)
		} else {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g) = %.8g%%\n", µ*100, q, EV*100)
		}
	}
	Print_all(w, sp, s, EV, DX)
	return EV, DX
}

// Parsheet to calculate bonus reel in dual-reel set model on simple case.
func Parsheet_affixsimple(w io.Writer, sp *ScanPar, s MathSimulator, cost float64) (float64, float64) {
	var µ, D = EvD(s, cost)
	if sp.IsFG() {
		fmt.Fprintf(w, "RTP = %.8g%%\n", µ*100)
	}
	Print_delta(w, sp, s, µ, D)
	Print_vi(w, sp, D)
	Print_ci(w, sp, µ, D)
	return µ, D
}

// Parsheet to calculate bonus reel in dual-reel set model with recursive re-triggers.
func Parsheet_affixrecur(w io.Writer, sp *ScanPar, s MathSimulator, cost float64) (float64, float64) {
	const m = 1
	var µ, D = EvD(s, cost)
	var HRfg, EK, EK2 = Efs(s)
	var Etf, _ = Etx(s)
	var VarK = EK2 - EK*EK
	var SEK = 1 / (1 - EK)
	var q = EK * SEK
	var VarNfg = VarK * SEK * SEK * SEK
	var Cxk = Etf - µ*EK
	var EV = µ * (1 + m*q)
	var DX = D*(1+q*m*m) + m*m*µ*µ*VarNfg + 2*m*µ*SEK*Cxk*(1+q*m)
	if sp.IsFG() {
		fmt.Fprintf(w, "base: µ = %.8g%%, sigma(base) = %.6g\n", µ*100, math.Sqrt(D))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EK, q)
		if m > 1 {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g*%.5g) = %.8g%%\n", µ*100, q, m, EV*100)
		} else {
			fmt.Fprintf(w, "RTP = %.5g*(1 + %.5g) = %.8g%%\n", µ*100, q, EV*100)
		}
	}
	Print_delta(w, sp, s, EV, DX)
	Print_vi(w, sp, DX)
	Print_ci(w, sp, EV, DX)
	return EV, DX
}

// Parsheet for model with different reel lengths, independent counters
// for each set, recursive re-triggers within bonus spins (which evaluate
// on the bonus reel set), and a multiplier `m` applied to bonus spins.
func Parsheet_dualreelrecur(w io.Writer, sp *ScanPar, sr MathSimulator, sb MathSimulator, cost float64) (float64, float64) {
	const m = 1
	// regular reels parameters
	var µr, Dr = EvD(sr, cost)
	var HRfg, EKr, EK2r = Efs(sr)
	var VarKr = EK2r - EKr*EKr
	// bonus reels parameters
	var µb, Db = EvD(sb, cost)
	var _, EKb, EK2b = Efs(sb)
	var VarKb = EK2b - EKb*EKb
	// aggregate parameters
	var a = 1 / (1 - EKb)
	var q = EKr * a
	var VarNfg = VarKr*a*a + VarKb*EKr*a*a*a
	var EV = µr + q*m*µb
	var DX = Dr + m*m*(µb*µb*VarNfg+q*Db)
	if sp.IsMain() {
		fmt.Fprintf(w, "µ = %.8g%%, sigma(base) = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EKr, q)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µb*100, EV*100)
	}
	Print_all(w, sp, sr, EV, DX)
	return EV, DX
}

// Parsheet to calculate bonus reel in dual-reel set model.
func Parsheet_affixonce(w io.Writer, sp *ScanPar, s MathSimulator, cost float64, Lr, Lb float64) (float64, float64) {
	const m = 1
	var µ, D = EvD(s, cost)
	var HRfg, EK, EK2 = Efs(s)
	var pb = HRfg                    // P
	var Pre = 1 - math.Pow(1-pb, Lr) // P(A)=1−(1−P)^N
	var EV = m * µ * (1 + Pre*Lb/Lr)
	var Etotal = Lr + Lb*Pre
	var Vlen = µ * µ * Lb * Lb * Pre * (1 - Pre)
	var DX = m * m * (Etotal*D + Vlen)
	if sp.IsFG() {
		fmt.Fprintf(w, "symbols: µ = %.8g%%, sigma(sym) = %.6g\n", µ*100, math.Sqrt(D))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, E[K2] = %.5g\n", 1/HRfg, EK, EK2)
		fmt.Fprintf(w, "RTP = %.5g*(1+%.5g) = %.8g%%\n", µ*100, Pre*Lb/Lr, EV*100)
	}
	Print_delta(w, sp, s, EV, DX)
	Print_vi(w, sp, DX)
	Print_ci(w, sp, EV, DX)
	return µ, D
}

// Parsheet for model utilizing two independent reel sets under the constraint
// that Free Spins can re-trigger at most once during a bonus feature.
func Parsheet_dualreelonce(w io.Writer, sp *ScanPar, sr MathSimulator, sb MathSimulator, cost float64, Lr, Lb float64) (float64, float64) {
	const m = 1
	// regular reels parameters
	var µr, Dr = EvD(sr, cost)
	var HRfg, EKr, EK2r = Efs(sr)
	var VarKr = EK2r - EKr*EKr
	// bonus reels parameters
	var µb, Db = EvD(sb, cost)
	var pb, _, _ = Efs(sb)
	// aggregate parameters
	var Pre = 1 - math.Pow(1-pb, Lr)
	var q = EKr + HRfg*Lb*Pre
	var VarLex = HRfg*Lb*Lb*Pre*(1-Pre) + Pre*Pre*Lb*Lb*HRfg*(1-HRfg)
	var CovKrLex = Lr * Lb * Pre * HRfg * (1 - HRfg)
	var VarNfg = VarKr + 2*CovKrLex + VarLex
	var EV = µr + q*m*µb
	var DX = Dr + m*m*(µb*µb*VarNfg+q*Db)
	if sp.IsMain() {
		fmt.Fprintf(w, "µ = %.8g%%, sigma(base) = %.6g\n", µr*100, math.Sqrt(Dr))
		fmt.Fprintf(w, "free: HRfg = 1/%.5g, E[K] = %.5g, q = %.5g\n", 1/HRfg, EKr, q)
		fmt.Fprintf(w, "Pb = %.6g, Pre = %.6g, E[Lex] = %.5g\n", pb, Pre, Lb*Pre)
		fmt.Fprintf(w, "RTP = %.5g(r) + %.5g*%.5g(b) = %.8g%%\n", µr*100, q, µb*100, EV*100)
	}
	Print_all(w, sp, sr, EV, DX)
	return EV, DX
}
