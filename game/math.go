package game

import "math"

// Z-Quantile for one-sided confidence interval.
func Zone(conf float64) float64 {
	return math.Sqrt2 * math.Erfinv(2*conf-1)
}

// Z-Quantile for two-sided confidence interval.
func Ztwo(conf float64) float64 {
	return math.Sqrt2 * math.Erfinv(conf)
}

// Cornish-Fisher expansion.
func Zγ(z, n, γ1, γ2 float64) float64 {
	return z +
		(z*z-1)/6/math.Sqrt(n)*γ1 +
		(z*z*z-3*z)/24/n*γ2 -
		(2*z*z*z-5*z)/36/n*γ2*γ2
}

// Cornish-Fisher expansion for the lower bound.
func Zlow(conf, n, γ1, γ2 float64) float64 {
	var z = Ztwo(conf)
	return Zγ(-z, n, γ1, γ2)
}

// Cornish-Fisher expansion for the upper bound.
func Zhigh(conf, n, γ1, γ2 float64) float64 {
	var z = Ztwo(conf)
	return Zγ(+z, n, γ1, γ2)
}

// CalcCriticalSpins returns the minimum number of spins, Ncrit,
// such that for all n > Ncrit, the Cornish–Fisher expansion
// is strictly monotonic (dw/dz > 0) for a given quantile z.
// If the expansion is monotonic for any n >= 1, it returns 1.
func CalcCriticalSpins(z, γ1, γ2 float64) float64 {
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

// Confidence probability (i.e. 1σ, 2σ, 3σ, etc.)
func CP(k float64) float64 {
	return math.Erf(k / math.Sqrt2)
}

// Volatility Index Class with 3 gradations (Bulgarian school)
func VIclass3(σ float64) int {
	switch {
	case σ < 3.5:
		return 1
	case σ < 6.5:
		return 2
	default:
		return 3
	}
}

// Volatility Index Class with 5 gradations (Swedish school)
func VIclass5(σ float64) int {
	switch {
	case σ < 2.5:
		return 1 // low
	case σ < 3.5:
		return 2 // low-mid
	case σ < 5.0:
		return 3 // medium
	case σ < 8.0:
		return 4 // mid-high
	default:
		return 5 // high
	}
}

var VIname3 = map[int]string{
	1: "Low",
	2: "Medium",
	3: "High",
}

var VIname5 = map[int]string{
	1: "Low",
	2: "Medium-Low",
	3: "Medium",
	4: "Medium-High",
	5: "High",
}

// Elbow point - point on the graph of the error versus the number of spins
// where the curve has maximum curvature.
func ElbowPoint(vi float64) (Nopt, Δopt float64) {
	const Kelbow = 1.3076604860118305912292316943402 // math.Pow(5, 1/6)
	Nopt, Δopt = math.Pow(vi*vi/5, 1.0/3.0), Kelbow*math.Pow(vi, 2.0/3.0)
	return
}

// Maximum RTP to get convergence point
const RTPconv = 0.995 // 99.5%

// Convergence Interval (One-Sided). The number of spins after which,
// with a given confidence, the player will not be in profit on
// this particular slot machine. RTP(CIone) <= 1.
func CIone(conf, µ, σ float64) float64 {
	var nh = Zone(conf) * σ / (1 - µ)
	return nh * nh
}

// Convergence Interval (Two-Sided). Used directly for a two-sided
// confidence interval RTP ∈ [µ-Δ, µ+Δ], where µ+Δ=1.
func CItwo(conf, µ, σ float64) float64 {
	var nh = Ztwo(conf) * σ / (1 - µ)
	return nh * nh
}

// Casino bankroll requirement. Negative values ​​indicate
// the absence of a necessary bankroll.
func BRcasino(z, µ, σ, N float64) float64 {
	return z*σ*math.Sqrt(N) - N*(1-µ)
}

// Point of maximum casino bankroll exposure (Nmax).
func BRcasinoNmax(conf, µ, σ float64) float64 {
	var Z = Zone(conf)
	var bm = Z * σ / 2 / (1 - µ)
	return bm * bm
}

// Maximum casino bankroll for infinite spins.
func BRcasinoMax(conf, µ, σ float64) float64 {
	var Z = Zone(conf)
	return Z * Z * σ * σ / 4 / (1 - µ)
}

// Bankroll management formula to protect player
// against ruin for N spins.
func BRplayer(z, µ, σ, N float64) float64 {
	return z*σ*math.Sqrt(N) + N*(1-µ)
}

// Bankroll for player to get point of convergence.
// BR(CI) = 4*Nmax.
func BRplayerCI(conf, µ, σ float64) float64 {
	var Z = Zone(conf)
	return 2 * Z * Z * σ * σ / (1 - µ)
}

type GameGroup struct {
	K     int     // number of players
	RTP   float64 // reels RTP
	Sigma float64 // volatility (σ)
}

// Minimum bankroll requirement to ensure long-term
// payment capabilities of the house.
func BankrollHouse(confidence float64, groups []GameGroup) float64 {
	var totalVariance float64
	var totalHouseEdge float64
	for _, g := range groups {
		totalVariance += float64(g.K) * g.Sigma * g.Sigma
		totalHouseEdge += float64(g.K) * (1 - g.RTP)
	}
	return (totalVariance / (2 * totalHouseEdge)) * math.Log(1/(1-confidence))
}
