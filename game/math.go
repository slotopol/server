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

// Confidence probability (i.e. 1 sigma, 2 sigma, 3 sigma, etc.)
func CP(k float64) float64 {
	return math.Erf(k / math.Sqrt2)
}

// Volatility Index Class with 3 gradations (Bulgarian school)
func VIclass3(sigma float64) int {
	switch {
	case sigma < 3.5:
		return 1
	case sigma < 6.5:
		return 2
	default:
		return 3
	}
}

// Volatility Index Class with 5 gradations (Swedish school)
func VIclass5(sigma float64) int {
	switch {
	case sigma < 2.5:
		return 1 // low
	case sigma < 3.5:
		return 2 // low-mid
	case sigma < 5.0:
		return 3 // medium
	case sigma < 8.0:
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
func CIone(conf, µ, sigma float64) float64 {
	var nh = Zone(conf) * sigma / (1 - µ)
	return nh * nh
}

// Convergence Interval (Two-Sided). Used directly for a two-sided
// confidence interval RTP ∈ [µ-Δ, µ+Δ], where µ+Δ=1.
func CItwo(conf, µ, sigma float64) float64 {
	var nh = Ztwo(conf) * sigma / (1 - µ)
	return nh * nh
}

// Casino bankroll requirement. Negative values ​​indicate
// the absence of a necessary bankroll.
func BRcasino(conf, µ, sigma, N float64) float64 {
	var Z = Zone(conf)
	return Z*sigma*math.Sqrt(N) - N*(1-µ)
}

// Point of maximum casino bankroll exposure (Nmax).
func BRcasinoNmax(conf, µ, sigma float64) float64 {
	var Z = Zone(conf)
	var bm = Z * sigma / 2 / (1 - µ)
	return bm * bm
}

// Maximum casino bankroll for infinite spins.
func BRcasinoMax(conf, µ, sigma float64) float64 {
	var Z = Zone(conf)
	return Z * Z * sigma * sigma / 4 / (1 - µ)
}

// Bankroll management formula to protect player
// against ruin for N spins.
func BRplayer(conf, µ, sigma, N float64) float64 {
	var Z = Zone(conf)
	return Z*sigma*math.Sqrt(N) + N*(1-µ)
}

// Bankroll for player to get point of convergence.
// BR(CI) = 4*Nmax.
func BRplayerCI(conf, µ, sigma float64) float64 {
	var Z = Zone(conf)
	return 2 * Z * Z * sigma * sigma / (1 - µ)
}

type GameGroup struct {
	K     int     // number of players
	RTP   float64 // reels RTP
	Sigma float64 // volatility (sigma)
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
