package slot

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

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
	Simulate(SlotGeneric, *Wins, float64)

	MathSimulator
}

type MathSimulator interface {
	// Cost of 1 spin (total bet).
	Cost() float64
	// Setup histogram scale by given cost of 1 spin (total bet).
	SetCost(cost float64)
	// N returns number of processed grid reshuffles, including with no wins.
	N() float64
	// Raw moment of 1st order µ = S/N (sum of pays by spin) normalized by spin cost.
	RM1() float64
	// Raw moment of 2nd order (sum of squares of pays by spin) normalized by spin cost.
	RM2() float64
	// Raw moment of 3rd order (sum of cubes of pays by spin) normalized by spin cost.
	RM3() float64
	// Raw moment of 4th order (sum of 4th powers of pays by spin) normalized by spin cost.
	RM4() float64
	// Normalized mean payout of trigger/stop/retrigger spins.
	MuTF() float64
	// Normalized mean payout of spins where any bonus mini-game is triggered.
	MuTB() float64
	// FGC returns counter of triggering free game series, total count of free spins,
	// and sum of squared free spin series lengths.
	FGC() (Cfg, Cfs, Qfs float64)
	// Count of bonus with given 1-based ID.
	Cb(bid int) float64
}

type ScanPar = game.ScanPar

var MakeRouter = game.MakeRouter

// Returns plain math expectation (µ = S/N) and base dispersion (D = Q/N - µ*µ).
func EvD(s MathSimulator) (µ, D float64) {
	µ = s.RM1()
	D = s.RM2() - µ*µ
	return
}

// Returns skewness & excess kurtosis.
func Skew(s MathSimulator, µ, D float64) (γ1, γ2 float64) {
	var m3, m4 = s.RM3(), s.RM4()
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

func ScanReelsCore(ctx context.Context,
	sp *ScanPar, ss Simulator, g SlotGeneric, calc CalcFunc) {
	switch sp.Method {
	case game.CMbruteforce:
		var reels = g.GetReels(sp.MRTP)
		var _, sy = g.Dim()
		sp.Total = reels.Reshuffles(sy)
		BruteForcex(ctx, sp, ss, g, calc)
	case game.CMmontecarlo:
		MonteCarlo(ctx, sp, ss, g, calc)
	}
}

func ScanReels(ctx context.Context,
	sp *ScanPar, ss Simulator, g SlotGeneric, calc CalcFunc) (float64, float64) {
	var reels = g.GetReels(sp.MRTP)
	var sx, sy = g.Dim()
	if len(reels) != int(sx) {
		panic(fmt.Errorf("%w: %d reels provided for %dx%d slot", ErrReelCount, len(reels), sx, sy))
	}
	if ss.N() == 0 { // simulator data can be already loaded
		ss.SetCost(g.Cost())
		ScanReelsCore(ctx, sp, ss, g, calc)
	}
	if sel := g.GetSel(); sel > 0 {
		fmt.Printf("selected %d lines\n", sel)
	}
	fmt.Printf("reels lengths %s, total reshuffles %d\n", reels.String(sy), reels.Reshuffles(sy))
	return calc(os.Stdout)
}

func GetSnap(id string, sp *ScanPar) Simulator {
	if sp.Cache {
		var p1 = strings.IndexByte(id, '/')
		var p2 = p1 + 1 + strings.IndexByte(id[p1+1:], '/')
		var root = id[:p2]
		var suff = id[p2:]
		var ai = game.AlgMap[root]
		for _, a := range ai.Aliases {
			var aid = a.ID()
			var rid = aid + suff
			if d, ok := game.DataLoaded[rid]; ok {
				return d.(Simulator)
			}
		}
	}
	if d, ok := game.Routed(id); ok {
		return d.(Simulator)
	}
	panic(fmt.Errorf("%w: %s", game.ErrNoObj, id))
}

func RawBonID(aid string, sp *ScanPar) string {
	return fmt.Sprintf(aid+"/raw/bon/%d", sp.Sel)
}

func RawRegID(aid string, sp *ScanPar, rm ReelsMap[Reelx]) string {
	return fmt.Sprintf(aid+"/raw/reg/%s", rm.RTPID(sp.MRTP))
}

func RawRegLID(aid string, sp *ScanPar, rm ReelsMap[Reelx]) string {
	return fmt.Sprintf(aid+"/raw/reg/%d/%s", sp.Sel, rm.RTPID(sp.MRTP))
}

func RawID(aid string, sp *ScanPar, rm ReelsMap[Reelx]) string {
	return fmt.Sprintf(aid+"/raw/%s", rm.RTPID(sp.MRTP))
}

func RawLID(aid string, sp *ScanPar, rm ReelsMap[Reelx]) string {
	return fmt.Sprintf(aid+"/raw/%d/%s", sp.Sel, rm.RTPID(sp.MRTP))
}
