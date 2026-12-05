package parmath

import (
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

// Break-even convergence horizon under skew/kurtosis.
func CFCI(conf, µ, σ, γ1, γ2 float64) float64 {
	var z = Zone(conf)                          // get one-sided quantile
	var c1, c2 = CornishFisherCoeffs(z, γ1, γ2) // c1 & c2 for high bound
	// Solve cubic for CI_CF: (1.0 - µ)*u^3 - (zOne*σ)*u^2 - (c1*σ)*u - (c2*σ) = 0
	var u = SolveCubicMaxRealRoot(1.0-µ, -z*σ, -c1*σ, -c2*σ)
	return u * u
}

// Peak casino exposure horizon (invariant to c1).
func CFBRcasinoNmax(conf, µ, σ, γ1, γ2 float64) float64 {
	var z = Zone(conf)                         // get one-sided quantile
	var _, c2 = CornishFisherCoeffs(z, γ1, γ2) // c1 & c2 for high bound
	// Solve cubic for Nmax_CF: 2*(1.0 - µ)*u^3 - (z*σ)*u^2 + (c2*σ) = 0
	var u = SolveCubicMaxRealRoot(2.0*(1.0-µ), -z*σ, 0.0, c2*σ)
	return u * u
}

// Casino peak bankroll at NmaxCF.
func CFBRcasinoMax(conf, µ, σ, γ1, γ2 float64) float64 {
	var z = Zone(conf)                          // get one-sided quantile
	var c1, c2 = CornishFisherCoeffs(z, γ1, γ2) // c1 & c2 for high bound
	var u = SolveCubicMaxRealRoot(2.0*(1.0-µ), -z*σ, 0.0, c2*σ)
	return σ * (0.5*z*u + c1 + (1.5*c2)/u)
}

// CFBRplayer computes the required player bankroll over horizon spins > 0
// using the Cornish-Fisher adjusted lower quantile (-Zone).
func CFBRplayer(conf, µ, σ, γ1, γ2, N float64) float64 {
	var z = Zone(conf)
	var wLow = CornishFisherQuantile(-z, γ1, γ2, N)
	var bankroll = N*(1.0-µ) - wLow*σ*math.Sqrt(N)
	return max(bankroll, 0)
}

// SolveCubicMaxRealRoot finds the largest real root of a*u^3 + b*u^2 + c*u + d = 0.
func SolveCubicMaxRealRoot(a, b, c, d float64) float64 {
	if math.Abs(a) < 1e-15 {
		return math.NaN() // cubic leading coefficient 'a' cannot be zero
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
		return (u1 + u2) - shift
	}

	if math.Abs(disc) <= 1e-15 {
		// Repeated real roots
		if math.Abs(halfQ) <= 1e-15 {
			return -shift
		}
		var u = math.Cbrt(-halfQ)
		var r1 = 2.0*u - shift
		var r2 = -u - shift
		return math.Max(r1, r2)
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
	return yMax - shift
}
