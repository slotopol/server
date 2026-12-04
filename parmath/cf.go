package parmath

import (
	"errors"
	"math"
)

// CornishFisherNcrit returns the minimum number of spins,
// such that for all n > Ncrit, the Cornish–Fisher expansion
// is strictly monotonic (dw/dz > 0) for a given quantile z.
// If the expansion is monotonic for any n >= 1, it returns 1.
func CornishFisherNcrit(z, γ1, γ2 float64) float64 {
	var z2 = z * z
	var A = ((z2-1.0)/8.0)*γ2 - ((6.0*z2-5.0)/36.0)*(γ1*γ1)
	var B = (z / 3.0) * γ1

	// Linear case (A ≈ 0)
	if math.Abs(A) < 1e-12 {
		if B >= 0 {
			return 1.0
		}
		var t = -1.0 / B
		return math.Max(1.0, 1.0/(t*t))
	}

	var disc = B*B - 4.0*A
	if disc < 0 {
		// No real roots (possible only if A > 0),
		// the parabola lies entirely above zero -> monotonic everywhere.
		return 1.0
	}

	var sqrtDisc = math.Sqrt(disc)
	var t1 = (-B - sqrtDisc) / (2.0 * A)
	var t2 = (-B + sqrtDisc) / (2.0 * A)

	// We look for the smallest positive root t > 0
	// (it corresponds to the maximum n = 1/t^2)
	var minPosT = math.Inf(1)
	if t1 > 0 && t1 < minPosT {
		minPosT = t1
	}
	if t2 > 0 && t2 < minPosT {
		minPosT = t2
	}

	if math.IsInf(minPosT, 1) {
		return 1.0 // Both roots <= 0 -> no intersections in the region t > 0
	}

	return math.Max(1.0, 1.0/(minPosT*minPosT))
}

// CornishFisherCoeffs returns first- and second-order coefficients c1 and c2
// for the expansion w(z, n) = z + c1/sqrt(n) + c2/n.
func CornishFisherCoeffs(z, γ1, γ2 float64) (float64, float64) {
	var z2 = z * z
	var z3 = z2 * z
	var c1 = ((z2 - 1.0) / 6.0) * γ1
	var c2 = ((z3-3.0*z)/24.0)*γ2 - ((2.0*z3-5.0*z)/36.0)*(γ1*γ1)
	return c1, c2
}

// CornishFisherQuantile evaluates the second-order Cornish-Fisher quantile at horizon n > 0.
func CornishFisherQuantile(z, γ1, γ2, n float64) float64 {
	var c1, c2 = CornishFisherCoeffs(z, γ1, γ2)
	return z + c1/math.Sqrt(n) + c2/n
}

// CornishFisherDerivative evaluates dw/dz at horizon n > 0 for quantile z.
func CornishFisherDerivative(z, γ1, γ2, n float64) float64 {
	if n <= 0 {
		return -1.0
	}
	var z2 = z * z
	return 1.0 +
		(z/3.0)*γ1/math.Sqrt(n) +
		((z2-1.0)/8.0)*γ2/n -
		((6.0*z2-5.0)/36.0)*(γ1*γ1)/n
}

// CFBRplayer computes the required player bankroll over horizon spins > 0
// using the Cornish-Fisher adjusted lower quantile (-Zone).
func CFBRplayer(conf, µ, σ, γ1, γ2, N float64) float64 {
	if µ >= 1.0 {
		return math.NaN()
	}

	var z = Zone(conf)
	var wLow = CornishFisherQuantile(-z, γ1, γ2, N)
	var bankroll = N*(1.0-µ) - wLow*σ*math.Sqrt(N)
	return max(bankroll, 0)
}

// solveCubicMaxRealRoot finds the largest real root of a*u^3 + b*u^2 + c*u + d = 0.
func solveCubicMaxRealRoot(a, b, c, d float64) (float64, error) {
	if math.Abs(a) < 1e-15 {
		return 0, errors.New("cubic leading coefficient 'a' cannot be zero")
	}

	// Normalize to u^3 + p*u^2 + q*u + r = 0
	var p = b / a
	var q = c / a
	var r = d / a

	// Depress cubic via u = y - p/3 -> y^3 + P*y + Q = 0
	var p2 = p * p
	var P = q - p2/3.0
	var Q = (2.0*p2*p)/27.0 - (p*q)/3.0 + r

	var halfQ = Q / 2.0
	var thirdP = P / 3.0
	var disc = halfQ*halfQ + thirdP*thirdP*thirdP
	var shift = p / 3.0

	if disc > 0 {
		// One real root and two complex conjugate roots (Cardano formula)
		var sqrtDisc = math.Sqrt(disc)
		var u1 = math.Cbrt(-halfQ + sqrtDisc)
		var u2 = math.Cbrt(-halfQ - sqrtDisc)
		return (u1 + u2) - shift, nil
	}

	if math.Abs(disc) <= 1e-15 {
		// Repeated real roots
		if math.Abs(halfQ) <= 1e-15 {
			return -shift, nil
		}
		var u = math.Cbrt(-halfQ)
		var r1 = 2.0*u - shift
		var r2 = -u - shift
		return math.Max(r1, r2), nil
	}

	// Three distinct real roots (trigonometric Viete formula); k = 0 gives largest root
	var rho = math.Sqrt(-thirdP * thirdP * thirdP)
	var cosPhi = -halfQ / rho
	if cosPhi > 1.0 {
		cosPhi = 1.0
	} else if cosPhi < -1.0 {
		cosPhi = -1.0
	}
	var phi = math.Acos(cosPhi)
	var yMax = 2.0 * math.Sqrt(-thirdP) * math.Cos(phi/3.0)
	return yMax - shift, nil
}

// CFBankrollResult holds casino peak risk, player bankroll, and convergence
// metrics adjusted with the Cornish-Fisher expansion.
type CFBankrollResult struct {
	ZOne                float64 // One-sided normal quantile
	C1High              float64 // First-order Cornish-Fisher coefficient for upper tail (+ZOne)
	C2High              float64 // Second-order Cornish-Fisher coefficient for upper tail (+ZOne)
	C1Low               float64 // First-order Cornish-Fisher coefficient for lower tail (-ZOne)
	C2Low               float64 // Second-order Cornish-Fisher coefficient for lower tail (-ZOne)
	NMaxCLT             float64 // Classical CLT casino peak risk horizon
	BRMaxCLT            float64 // Classical CLT peak casino bankroll
	CICLT               float64 // Classical CLT convergence interval
	BRPlayerAtNMaxCLT   float64 // Classical CLT player bankroll at NMaxCLT
	BRPlayerAtCICLT     float64 // Classical CLT player bankroll at CICLT
	NMaxCF              float64 // Cornish-Fisher adjusted casino peak risk horizon
	BRMaxCF             float64 // Cornish-Fisher adjusted peak casino bankroll
	CICF                float64 // Cornish-Fisher adjusted convergence interval
	BRPlayerAtNMaxCF    float64 // Cornish-Fisher adjusted player bankroll at NMaxCF
	BRPlayerAtCICF      float64 // Cornish-Fisher adjusted player bankroll at CICF
	RatioAtNMaxCF       float64 // Player-to-casino bankroll ratio at NMaxCF
	MonotonicPeakHigh   bool    // Monotonicity check (dw/dz > 0) for upper tail at NMaxCF
	MonotonicCIHigh     bool    // Monotonicity check (dw/dz > 0) for upper tail at CICF
	MonotonicPlayerNMax bool    // Monotonicity check (dw/dz > 0) for lower tail at NMaxCF
	MonotonicPlayerCI   bool    // Monotonicity check (dw/dz > 0) for lower tail at CICF
}

// CalcCFBankrollAndConvergence computes CI_CF, Nmax_CF, casino peak bankroll,
// and player bankroll metrics with Cornish-Fisher adjustments.
func CalcCFBankrollAndConvergence(ev, dx, γ1, γ2, conf float64) (CFBankrollResult, error) {
	var houseEdge float64 = 1.0 - ev
	if houseEdge <= 0 {
		return CFBankrollResult{}, errors.New("house edge (1 - EV) must be positive")
	}
	if dx <= 0 {
		return CFBankrollResult{}, errors.New("variance DX must be positive")
	}

	var σ = math.Sqrt(dx)
	var zOne = Zone(conf)
	var c1High, c2High = CornishFisherCoeffs(zOne, γ1, γ2)
	var c1Low, c2Low = CornishFisherCoeffs(-zOne, γ1, γ2)

	// Classical CLT baseline metrics
	var z2 = zOne * zOne
	var ciCLT = (z2 * dx) / (houseEdge * houseEdge)
	var nMaxCLT = ciCLT / 4.0
	var brMaxCLT = (z2 * dx) / (4.0 * houseEdge)
	var brPlayerNMaxCLT = (3.0 * z2 * dx) / (4.0 * houseEdge)
	var brPlayerCICLT = (2.0 * z2 * dx) / houseEdge

	// Solve cubic for CI_CF: houseEdge*u^3 - (zOne*sigma)*u^2 - (c1High*sigma)*u - (c2High*sigma) = 0
	var uCI, errCI = solveCubicMaxRealRoot(
		houseEdge,
		-zOne*σ,
		-c1High*σ,
		-c2High*σ,
	)
	if errCI != nil {
		return CFBankrollResult{}, errCI
	}
	var ciCF = uCI * uCI

	// Solve cubic for Nmax_CF: 2*houseEdge*u^3 - (zOne*sigma)*u^2 + (c2High*sigma) = 0
	var uPeak, errPeak = solveCubicMaxRealRoot(
		2.0*houseEdge,
		-zOne*σ,
		0.0,
		c2High*σ,
	)
	if errPeak != nil {
		return CFBankrollResult{}, errPeak
	}
	var nMaxCF float64 = uPeak * uPeak

	// Casino peak bankroll at Nmax_CF
	var brMaxCF float64 = σ * (0.5*zOne*uPeak + c1High + (1.5*c2High)/uPeak)
	if brMaxCF < 0 {
		brMaxCF = 0.0
	}

	// Player bankroll at Nmax_CF and CI_CF
	var brPlayerNMaxCF = CFBRplayer(conf, ev, σ, γ1, γ2, nMaxCF)
	var brPlayerCICF = CFBRplayer(conf, ev, σ, γ1, γ2, ciCF)

	var ratioNMax float64
	if brMaxCF > 0 {
		ratioNMax = brPlayerNMaxCF / brMaxCF
	}

	// Monotonicity checks (dw/dz > 0) for upper and lower quantiles
	var monoPeakHigh = CornishFisherDerivative(zOne, γ1, γ2, nMaxCF) > 0
	var monoCIHigh = CornishFisherDerivative(zOne, γ1, γ2, ciCF) > 0
	var monoPlayerNMax = CornishFisherDerivative(-zOne, γ1, γ2, nMaxCF) > 0
	var monoPlayerCI = CornishFisherDerivative(-zOne, γ1, γ2, ciCF) > 0

	return CFBankrollResult{
		ZOne:                zOne,
		C1High:              c1High,
		C2High:              c2High,
		C1Low:               c1Low,
		C2Low:               c2Low,
		NMaxCLT:             nMaxCLT,
		BRMaxCLT:            brMaxCLT,
		CICLT:               ciCLT,
		BRPlayerAtNMaxCLT:   brPlayerNMaxCLT,
		BRPlayerAtCICLT:     brPlayerCICLT,
		NMaxCF:              nMaxCF,
		BRMaxCF:             brMaxCF,
		CICF:                ciCF,
		BRPlayerAtNMaxCF:    brPlayerNMaxCF,
		BRPlayerAtCICF:      brPlayerCICF,
		RatioAtNMaxCF:       ratioNMax,
		MonotonicPeakHigh:   monoPeakHigh,
		MonotonicCIHigh:     monoCIHigh,
		MonotonicPlayerNMax: monoPlayerNMax,
		MonotonicPlayerCI:   monoPlayerCI,
	}, nil
}
