package parmath

import "math"

// Maximum RTP to get convergence point
const RTPconv = 0.995 // 99.5%

// Convergence Interval. The number of spins after which,
// with a given confidence, the player will not be in profit
// on this particular slot machine. RTP(CI) <= 1.
func CI(z, µ, σ float64) float64 {
	var nh = z * σ / (1.0 - µ)
	return nh * nh
}

// Point of maximum casino bankroll exposure (Nmax). Used 1-sided quantile.
func BRcasinoNmax(z, µ, σ float64) float64 {
	var bm = z * σ / 2.0 / (1.0 - µ)
	return bm * bm
}

// Casino bankroll requirement. Negative values ​​indicate
// the absence of a necessary bankroll. Used 1-sided quantile.
func BRcasino(z, µ, σ, N float64) float64 {
	return z*σ*math.Sqrt(N) - N*(1.0-µ)
}

// Maximum casino bankroll for infinite spins. Used 1-sided quantile.
func BRcasinoMax(z, µ, σ float64) float64 {
	return z * z * σ * σ / 4.0 / (1.0 - µ)
}

// Bankroll management formula to protect player
// against ruin for N spins. Used 1-sided quantile.
func BRplayer(z, µ, σ, N float64) float64 {
	return z*σ*math.Sqrt(N) + N*(1.0-µ)
}

// Bankroll for player to get point of convergence.
// BR(CI) = 4*Nmax. Used 1-sided quantile.
func BRplayerCI(z, µ, σ float64) float64 {
	return 2.0 * z * z * σ * σ / (1.0 - µ)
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
