package parmath

import "math"

// Confidence probability (i.e. 1σ, 2σ, 3σ, etc.)
func CP(k float64) float64 {
	return math.Erf(k / math.Sqrt2)
}

// Zone computes the one-sided normal quantile
// for a given confidence level in (0, 1).
// For example, for bankroll or CI calculation.
func Zone(conf float64) float64 {
	return math.Sqrt2 * math.Erfinv(2.0*conf-1.0)
}

// Ztwo computes the two-sided normal quantile
// for a given confidence level in (0, 1).
// For example, for 2-sided RTP spread, RTP ∈ [µ-Δ, µ+Δ].
func Ztwo(conf float64) float64 {
	return math.Sqrt2 * math.Erfinv(conf)
}

// Cornish-Fisher quantile.
func Zγ(z, γ1, γ2, n float64) float64 {
	var z2 = z * z
	var z3 = z2 * z
	return z +
		(z2-1.0)/6.0/math.Sqrt(n)*γ1 +
		(z3-3.0*z)/24.0/n*γ2 -
		(2.0*z3-5.0*z)/36.0/n*γ2*γ2
}

// Cornish-Fisher quantile for the lower bound.
func Zlow(conf, γ1, γ2, n float64) float64 {
	var z = Ztwo(conf)
	return Zγ(-z, γ1, γ2, n)
}

// Cornish-Fisher quantile for the upper bound.
func Zhigh(conf, γ1, γ2, n float64) float64 {
	var z = Ztwo(conf)
	return Zγ(+z, γ1, γ2, n)
}

// Elbow point - point on the graph of the error versus the number of spins
// where the curve has maximum curvature.
func ElbowPoint(vi float64) (Nopt, Δopt float64) {
	const Kelbow = 1.3076604860118305912292316943402 // math.Pow(5, 1/6)
	Nopt, Δopt = math.Pow(vi*vi/5.0, 1.0/3.0), Kelbow*math.Pow(vi, 2.0/3.0)
	return
}
