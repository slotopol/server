package slot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"

	"github.com/slotopol/server/game"
)

type Simulator interface {
	// Clone returns a full deep copy of the statistics.
	Clone() Simulator
	// Clear resets the statistics to zero.
	Clear()
	// Add updates the statistics with given simulator data with same type.
	// It helps to parallelize the simulation and then merge the results.
	Add(s Simulator)
	// Returns free games hit rate, expectation of initial freespins,
	// second moment of initial freespins calculated by dedicated counters.
	Simulate(SlotGame, *Wins, float64)

	MathSimulator
}

type MathSimulator interface {
	// Cost of 1 spin (total bet).
	Cost() float64
	// N returns number of processed grid reshuffles, including with no wins.
	N() float64
	// NSQ returns number of spins, sum of pays, sum of squares of pays by spin,
	// normalized by spin cost.
	NSQ() (N, S, Q float64)
	// Tail returns raw moments of the 3rd and 4th orders
	// normalized by spin cost.
	Tail() (m3, m4 float64)
	// FGC returns counter of triggering free game series, total count of free spins,
	// and sum of squared free spin series lengths.
	FGC() (Cfg, Cfs, Qfs float64)
	// Stx returns Stf - sum of products of base reel payout and awarded
	// free spin length across all combinations and Stb - Sum of base reel
	// payouts on spins where any bonus mini-game is triggered.
	Stx() (Stf, Stb float64)
}

type ScanPar = game.ScanPar

// Returns plain math expectation (µ = S/N) and plain dispersion (D = Q/N - µ*µ).
func EvD(s MathSimulator) (µ, D float64) {
	var N, S, Q = s.NSQ()
	µ = S / N
	D = Q/N - µ*µ
	return
}

// Returns skewness & excess kurtosis.
func Skew(s MathSimulator, µ, D float64) (γ1, γ2 float64) {
	var m3, m4 = s.Tail()
	var µ3 = m3 - 3*µ*D - µ*µ*µ
	var µ4 = m4 - 4*µ*µ3 - 6*µ*µ*D - µ*µ*µ*µ
	var σ = math.Sqrt(D)
	γ1 = µ3 / (σ * σ * σ) // Skewness
	var β2 = µ4 / (D * D) // Kurtosis
	γ2 = β2 - 3           // Excess Kurtosis
	return
}

// Returns free games hit rate, expectation of initial freespins,
// second moment of initial freespins calculated by dedicated counters.
func Efs(s MathSimulator) (HRfg, EK, EK2 float64) {
	var N = s.N()
	var Cfg, Cfs, Qfs = s.FGC()
	HRfg = Cfg / N
	EK = Cfs / N
	EK2 = Qfs / N
	return
}

// Returns expectation of Stf, Stb values.
func Etx(s MathSimulator) (Etf, Etb float64) {
	var N = s.N()
	var Stf, Stb = s.Stx()
	Etf = Stf / N
	Etb = Stb / N
	return
}

type (
	CalcFunc = func(io.Writer) (float64, float64)
	CalcAlg  = func(ctx context.Context, sp *ScanPar, s Simulator, g SlotGeneric, calc CalcFunc)
)

const (
	FallLimit = 20 // maximum 20 cascades for reels ~100 symbols length
)

var (
	ErrAvalanche = errors.New("too many cascading falls")
	ErrReelCount = errors.New("unexpected number of reels")
)

func ScanReels(ctx context.Context,
	sp *ScanPar, ss Simulator, g SlotGeneric, calc CalcFunc) (float64, float64) {
	var reels = g.GetReels(sp.MRTP)
	var sx, sy = g.Dim()
	if len(reels) != int(sx) {
		panic(fmt.Errorf("%w: %d reels provided for %dx%d slot", ErrReelCount, len(reels), sx, sy))
	}
	switch sp.Method {
	case game.CMbruteforce:
		sp.Total = reels.Reshuffles(sy)
		BruteForcex(ctx, sp, ss, g, calc)
	case game.CMmontecarlo:
		MonteCarlo(ctx, sp, ss, g, calc)
	}
	return calc(io.Discard)
}
