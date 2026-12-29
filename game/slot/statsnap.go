package slot

import (
	"fmt"
	"math"
	"slices"
)

var (
	ErrTypeMatch = fmt.Errorf("operand type mismatch")
	ErrSizeMatch = fmt.Errorf("the sizes of the operand fields do not match")
)

type StatPage struct {
	N   uint64      `yaml:"N"`
	C   [][]uint64  `yaml:"C"`
	S   [][]float64 `yaml:"S"`
	Cfg uint64      `yaml:"Cfg,omitempty"` // free games hits count
	Cfs uint64      `yaml:"Cfs,omitempty"` // free spins count
	Qfs uint64      `yaml:"Qfs,omitempty"` // free spins series squares count
	Cb  []uint64    `yaml:"Cb,omitempty"`  // bonus hits count
	Sb  []float64   `yaml:"Sb,omitempty"`  // sum of bonuses pays
	Cj  []uint64    `yaml:"Cj,omitempty"`  // progressive jackpot hits count
}

func (sp *StatPage) IsZero() bool {
	return sp.N == 0 // N can not be zero for non-empty structure
}

// NewStatPage creates a new StatPage object with a specified number
// of symbols, bonuses, and jackpots. Each symbol has a specified number
// of possible occurrences in a win.
func NewStatPage(sn, rn, bn, jn int) *StatPage {
	var sp = &StatPage{
		C:  make([][]uint64, sn),
		S:  make([][]float64, sn),
		Cb: make([]uint64, bn),
		Sb: make([]float64, bn),
		Cj: make([]uint64, jn),
	}
	for i := range sn {
		sp.C[i] = make([]uint64, rn)
		sp.S[i] = make([]float64, rn)
	}
	return sp
}

// Reserves memory for counters and sums for given symbol by
// maximum number of this symbol in win. Symbol is 1-based.
func (sp *StatPage) MakeSym(sym Sym, rn int) *StatPage {
	sp.C[sym-1] = make([]uint64, rn)
	sp.S[sym-1] = make([]float64, rn)
	return sp
}

func (sp *StatPage) Clone() *StatPage {
	var clone = &StatPage{
		N:   sp.N,
		C:   make([][]uint64, len(sp.C)),
		S:   make([][]float64, len(sp.C)),
		Cfg: sp.Cfg,
		Cfs: sp.Cfs,
		Qfs: sp.Qfs,
		Cb:  slices.Clone(sp.Cb),
		Sb:  slices.Clone(sp.Sb),
		Cj:  slices.Clone(sp.Cj),
	}
	for sym, c := range sp.C {
		clone.C[sym] = slices.Clone(c)
	}
	for sym, c := range sp.S {
		clone.S[sym] = slices.Clone(c)
	}
	return clone
}

func (sp *StatPage) Clear() {
	sp.N = 0
	for _, c := range sp.C {
		clear(c)
	}
	for _, c := range sp.S {
		clear(c)
	}
	sp.Cfg = 0
	sp.Cfs = 0
	sp.Qfs = 0
	clear(sp.Cb)
	clear(sp.Sb)
	clear(sp.Cj)
}

// Add adds all counters and sums from given StatPage to this StatPage.
func (sp *StatPage) Add(ap *StatPage) {
	if len(sp.C) > len(ap.C) || len(sp.S) > len(ap.S) {
		panic(ErrSizeMatch)
	}
	sp.N += ap.N
	for sym, c := range sp.C {
		if len(c) > len(ap.C[sym]) {
			panic(ErrSizeMatch)
		}
		for x, v := range ap.C[sym] {
			c[x] += v
		}
	}
	for sym, c := range sp.S {
		if len(c) > len(ap.S[sym]) {
			panic(ErrSizeMatch)
		}
		for x, v := range ap.S[sym] {
			c[x] += v
		}
	}
	sp.Cfg += ap.Cfg
	sp.Cfs += ap.Cfs
	sp.Qfs += ap.Qfs
	if len(sp.Cb) > len(ap.Cb) || len(sp.Sb) > len(ap.Sb) || len(sp.Cj) > len(ap.Cj) {
		panic(ErrSizeMatch)
	}
	for id, v := range ap.Cb {
		sp.Cb[id] += v
	}
	for id, v := range ap.Sb {
		sp.Sb[id] += v
	}
	for id, v := range ap.Cj {
		sp.Cj[id] += v
	}
}

// SymPays returns sum of pays for given 1-based symbol.
func (sp *StatPage) SymPays(sym Sym) (sum float64) {
	var pays = sp.S[sym-1]
	for i := range pays {
		sum += pays[i]
	}
	return
}

// SumPays returns sum of pays by all symbols and bonuses.
func (sp *StatPage) SumPays() (sum float64) {
	for _, pays := range sp.S {
		for i := range pays {
			sum += pays[i]
		}
	}
	for i := range sp.Sb {
		sum += sp.Sb[i]
	}
	return
}

// Updates statistics for current screen.
// Returns sum of pays, trigger freespins and trigger bonus mini-game flags.
// Cases of win combinations:
//   * {pay, mp, li, sym, num} - line pay
//   * {pay, mp, sym, num} - scatters pay, li=0 or absent
//   * {...bid} - bonus, by line if `li` has, or by scatters; sym&num - optional
//   * {...jid} - progressive jackpot
func (sp *StatPage) Update(wins Wins) (pay float64, tf int, tb int) {
	for _, wi := range wins {
		if wi.Sym > 0 && wi.Num > 0 {
			sp.C[wi.Sym-1][wi.Num-1]++
		}
		if wi.Pay != 0 {
			var p = wi.Pay * wi.MP
			if wi.BID != 0 { // bonus pay, can be by symbols or without it
				sp.Sb[wi.BID-1] += p
			} else { // symbols pay, only 2 cases can be
				sp.S[wi.Sym-1][wi.Num-1] += p
			}
			pay += p
		}
		if wi.FS != 0 {
			sp.Cfg++
			sp.Cfs += uint64(wi.FS)
			sp.Qfs += uint64(wi.FS * wi.FS)
			tf++
		}
		if wi.BID != 0 {
			sp.Cb[wi.BID-1]++
			tb++
		}
		if wi.JID != 0 {
			sp.Cj[wi.JID-1]++
		}
	}
	sp.N++
	return
}

type StatSnap struct {
	EC uint64 `yaml:"EC,omitempty"` // error count, number of spins with errors
	// Distribution histogram (0, 1x, 5x, 20x, 100x, >100x of spin cost)
	Bd [6]float64 `yaml:"Bd"` // bets of distribution histogram
	Cd [6]uint64  `yaml:"Cd"` // counts of spins with distribution
	Sd [6]float64 `yaml:"Sd"` // Σ(pay) of spins with distribution
	Qd [6]float64 `yaml:"Qd"` // Σ(pay * pay) of spins with distribution
	// Raw moments of the 3rd and 4th orders
	S3 float64 `yaml:"S3"` // Σ(pay * pay * pay)
	S4 float64 `yaml:"S4"` // Σ(pay * pay * pay * pay)
	// For spins that trigger events with own dispersion
	Stf float64 `yaml:"Stf,omitempty"` // for triggered freegames spins, ∑(pay)
	Stb float64 `yaml:"Stb,omitempty"` // for triggered bonus spins, ∑(pay)
	// Pages
	A []*StatPage `yaml:"A"`
}

// StatSnap implements Simulator interface.
var _ Simulator = (*StatSnap)(nil)

// NewStatSnap creates a new StatSnap object with a specified number
// of pages (corresponding to avalanche cascades), where each page
// contains a certain number of symbols, bonuses, and jackpots.
func NewStatSnap(cn, sn, rn, bn, jn int) *StatSnap {
	var ss = &StatSnap{
		A: make([]*StatPage, cn),
	}
	for cfn := range ss.A {
		ss.A[cfn] = NewStatPage(sn, rn, bn, jn)
	}
	return ss
}

func NewSnapFlat(sn, rn int) *StatSnap {
	return NewStatSnap(1, sn, rn, 0, 0)
}

func NewSnapCascade(sn, rn int) *StatSnap {
	return NewStatSnap(FallLimit, sn, rn, 0, 0)
}

// MakeSym reserves memory for counters and sums for given symbol by
// maximum number of this symbol in win. Symbol is 1-based.
func (ss *StatSnap) MakeSym(sym Sym, rn int) *StatSnap {
	for _, sp := range ss.A {
		sp.MakeSym(sym, rn)
	}
	return ss
}

// Setup histogram scale by given cost of 1 spin (total bet).
func (ss *StatSnap) SetCost(cost float64) {
	ss.Bd[1] = cost
	ss.Bd[2] = cost * 5
	ss.Bd[3] = cost * 20
	ss.Bd[4] = cost * 100
}

func (ss *StatSnap) Clone() Simulator {
	var clone = *ss
	clone.A = make([]*StatPage, len(ss.A))
	for cfn, sp := range ss.A {
		clone.A[cfn] = sp.Clone()
	}
	return &clone
}

func (ss *StatSnap) Clear() {
	var Bd = ss.Bd
	var A = ss.A
	*ss = StatSnap{}
	ss.Bd = Bd
	ss.A = A
	for _, sp := range ss.A {
		sp.Clear()
	}
}

// Add adds all counters and sums from given StatSnap to this StatSnap.
func (ss *StatSnap) Add(as Simulator) {
	var op *StatSnap
	var ok bool
	if op, ok = as.(*StatSnap); !ok {
		panic(ErrTypeMatch)
	}
	ss.EC += op.EC
	for i := range 6 {
		ss.Cd[i] += op.Cd[i]
		ss.Sd[i] += op.Sd[i]
		ss.Qd[i] += op.Qd[i]
	}
	ss.S3 += op.S3
	ss.S4 += op.S4
	ss.Stf += op.Stf
	ss.Stb += op.Stb
	if len(ss.A) > len(op.A) {
		panic(ErrSizeMatch)
	}
	for cfn, sp := range ss.A {
		sp.Add(op.A[cfn])
	}
}

// Returns the cost of 1 spin (total bet). It stored at Bd[1] field
// that should have cost of 1 spin in any scale of histogram.
func (ss *StatSnap) Cost() float64 {
	return ss.Bd[1]
}

// N returns number of processed grid reshuffles, including with no wins.
func (ss *StatSnap) N() float64 {
	return float64(ss.A[0].N)
}

// Raw moment of 1st order µ = S/N (sum of pays by spin) normalized by spin cost.
func (ss *StatSnap) RM1() float64 {
	var cost = ss.Cost()
	return ss.S() / (ss.N() * cost)
}

// Raw moment of 2nd order (sum of squares of pays by spin) normalized by spin cost.
func (ss *StatSnap) RM2() float64 {
	var cost = ss.Cost()
	return ss.Q() / (ss.N() * cost * cost)
}

// Raw moment of 3rd order (sum of cubes of pays by spin) normalized by spin cost.
func (ss *StatSnap) RM3() float64 {
	var cost = ss.Cost()
	return ss.S3 / (ss.N() * cost * cost * cost)
}

// Raw moment of 4th order (sum of 4th powers of pays by spin) normalized by spin cost.
func (ss *StatSnap) RM4() float64 {
	var cost = ss.Cost()
	return ss.S4 / (ss.N() * cost * cost * cost * cost)
}

// Normalized mean payout of trigger/stop/retrigger spins.
func (ss *StatSnap) MuTF() (µ float64) {
	if cost, cfg := ss.Cost(), ss.Cfg(); cfg > 0 {
		µ = ss.Stf / (cfg * cost)
	}
	return
}

// Normalized mean payout of spins where any bonus mini-game is triggered.
func (ss *StatSnap) MuTB() (µ float64) {
	if cost, cb := ss.Cost(), ss.Cbsum(); cb > 0 {
		µ = ss.Stb / (cb * cost)
	}
	return
}

// FGC returns counter of triggering free game series, total count of free spins,
// and sum of squared free spin series lengths.
func (ss *StatSnap) FGC() (Cfg, Cfs, Qfs float64) {
	var cfg, cfs, qfs uint64
	for _, sp := range ss.A {
		if sp.N == 0 {
			break
		}
		cfg += sp.Cfg
		cfs += sp.Cfs
		qfs += sp.Qfs
	}
	return float64(cfg), float64(cfs), float64(qfs)
}

// Count of free games.
func (ss *StatSnap) Cfg() float64 {
	var sum uint64
	for _, sp := range ss.A {
		if sp.N == 0 {
			break
		}
		sum += sp.Cfg
	}
	return float64(sum)
}

// Count of bonus with given 1-based ID.
func (ss *StatSnap) Cb(bid int) float64 {
	var sum uint64
	for _, sp := range ss.A {
		if sp.N == 0 {
			break
		}
		if bid < 1 || bid > len(sp.Cb) {
			return float64(sum)
		}
		sum += sp.Cb[bid-1]
	}
	return float64(sum)
}

// Count of all bonuses.
func (ss *StatSnap) Cbsum() float64 {
	var sum uint64
	for _, sp := range ss.A {
		if sp.N == 0 {
			break
		}
		for _, c := range sp.Cb {
			sum += c
		}
	}
	return float64(sum)
}

// SymPays returns sum of pays for given 1-based symbol.
func (ss *StatSnap) SymPays(sym Sym) (sum float64) {
	for _, sp := range ss.A {
		if sp.N == 0 {
			break
		}
		sum += sp.SymPays(sym)
	}
	return
}

// S returns Σ(pay) by all symbols and bonuses.
func (ss *StatSnap) S() float64 {
	return ss.Sd[1] + ss.Sd[2] + ss.Sd[3] + ss.Sd[4] + ss.Sd[5]
}

// Q returns Σ(pay * pay) by all symbols and bonuses.
func (ss *StatSnap) Q() float64 {
	return ss.Qd[1] + ss.Qd[2] + ss.Qd[3] + ss.Qd[4] + ss.Qd[5]
}

// CascNum returns number of reshuffles with given cascade number
// with avalanche end on this number.
func (ss *StatSnap) CascNum(n int) (sum uint64) {
	sum = ss.A[n].N
	if n < len(ss.A)-1 {
		sum -= ss.A[n+1].N
	}
	return
}

// Cascade multiplier.
func (ss *StatSnap) Mcm() float64 {
	return ss.S() / ss.A[0].SumPays()
}

// Average Cascade Length.
func (ss *StatSnap) ACL() float64 {
	var sum uint64
	for i := 1; i < len(ss.A); i++ {
		sum += ss.A[i].N
	}
	return float64(sum) / float64(ss.A[1].N)
}

// SigmaCasc returns standard deviation of cascade number distribution.
func (ss *StatSnap) SigmaCasc() float64 {
	var s, q float64
	for cfn, sp := range ss.A {
		if sp.N == 0 {
			break
		}
		var n = float64(ss.CascNum(cfn))
		s += float64(cfn) * n
		q += float64(cfn) * float64(cfn) * n
	}
	var N = float64(ss.A[0].N)
	var µ = s / N
	return math.Sqrt(q/N - µ*µ)
}

// Inverse coefficient of fading (C1/Cn)^(1/(n-1)).
func (ss *StatSnap) Kfading() float64 {
	var N1 = ss.A[0].N
	var Nn uint64
	var cfn int
	var sp *StatPage
	for cfn, sp = range ss.A {
		var Ni = sp.N
		if Ni == 0 {
			break
		}
		Nn = Ni
	}
	return math.Pow(float64(N1)/float64(Nn), 1/(float64(cfn)-1))
}

// Maximum number of cascades in avalanche.
func (ss *StatSnap) Ncm() int {
	for cfn, sp := range ss.A {
		if sp.N == 0 {
			return cfn - 1
		}
	}
	return len(ss.A) - 1
}

// Simulate performs spin simulation, calculates results, update statistics.
func (ss *StatSnap) Simulate(g SlotGeneric, wins *Wins, mrtp float64) {
	var pay float64
	var tf, tb int
	if len(ss.A) == 1 {
		if g.Scanner(wins) != nil {
			ss.EC++
			return
		}
		pay, tf, tb = ss.A[0].Update(*wins)
	} else {
		var gc = g.(Cascade)
		var cfn int
		for cfn = range FallLimit {
			gc.UntoFall()
			var wp = len(*wins)
			if g.Scanner(wins) != nil {
				ss.EC++
				return
			}
			var p, f, b = ss.A[cfn].Update((*wins)[wp:])
			pay += p
			tf += f
			tb += b
			g.Strike((*wins)[wp:])
			if len(*wins) == wp {
				break
			}
			var reels = g.GetReels(mrtp)
			gc.PushFall(reels)
		}
		if cfn >= FallLimit {
			ss.EC++
			return
		}
	}
	if pay > 0 {
		var q = pay * pay
		var s3 = q * pay
		var s4 = s3 * pay
		switch {
		case pay <= ss.Bd[1]:
			ss.Cd[1]++
			ss.Sd[1] += pay
			ss.Qd[1] += q
		case pay <= ss.Bd[2]:
			ss.Cd[2]++
			ss.Sd[2] += pay
			ss.Qd[2] += q
		case pay <= ss.Bd[3]:
			ss.Cd[3]++
			ss.Sd[3] += pay
			ss.Qd[3] += q
		case pay <= ss.Bd[4]:
			ss.Cd[4]++
			ss.Sd[4] += pay
			ss.Qd[4] += q
		default:
			ss.Cd[5]++
			ss.Sd[5] += pay
			ss.Qd[5] += q
		}
		ss.S3 += s3
		ss.S4 += s4
		if tf > 0 {
			ss.Stf += pay * float64(tf)
		}
		if tb > 0 {
			ss.Stb += pay * float64(tb)
		}
	} else {
		ss.Cd[0]++
	}
}
