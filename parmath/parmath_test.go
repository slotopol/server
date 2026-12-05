package parmath_test

import (
	"errors"
	"fmt"
	"math"
	"testing"

	pm "github.com/slotopol/server/parmath"
)

// almostEqual checks floating-point equality within relative/absolute tolerance.
func almostEqual(a, b, tol float64) bool {
	var diff = math.Abs(a - b)
	if diff <= tol {
		return true
	}
	var scale = math.Max(math.Abs(a), math.Abs(b))
	return diff <= tol*scale
}

type zval struct {
	Pconf, z2, z1 float64
}

var zt = []zval{
	{0.90, 1.6449, 1.2816},
	{0.95, 1.9600, 1.6449},
	{0.99, 2.5758, 2.3263},
	{0.999, 3.2905, 3.0902},
}

func TestZ(t *testing.T) {
	const tol = 0.0001
	for _, zv := range zt {
		var z1 = pm.Zone(zv.Pconf)
		var z2 = pm.Ztwo(zv.Pconf)
		if !almostEqual(z1, zv.z1, tol) {
			t.Errorf("for confidence level %g expected z1 = %g, got z1 = %g", zv.Pconf, zv.z1, z1)
		}
		if !almostEqual(z2, zv.z2, tol) {
			t.Errorf("for confidence level %g expected z2 = %g, got z2 = %g", zv.Pconf, zv.z2, z2)
		}
	}
}

func TestCalcCriticalSpins(t *testing.T) {
	fmt.Printf("Example 1 (A > 0, γ2=350): Ncrit = %.2f\n", pm.CornishFisherNcrit(-1.96, 15, 350))
	fmt.Printf("Example 2 (A < 0, γ2=150): Ncrit = %.2f\n", pm.CornishFisherNcrit(-1.96, 15, 150))
	// Output:
	// Example 1 (A > 0, γ2=350): Ncrit = 71.16
	// Example 2 (A < 0, γ2=150): Ncrit = 197.12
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
func CalcCFBankrollAndConvergence(conf, ev, dx, γ1, γ2 float64) (CFBankrollResult, error) {
	var houseEdge float64 = 1.0 - ev
	if houseEdge <= 0 {
		return CFBankrollResult{}, errors.New("house edge (1 - EV) must be positive")
	}
	if dx <= 0 {
		return CFBankrollResult{}, errors.New("variance DX must be positive")
	}

	var σ = math.Sqrt(dx)
	var zOne = pm.Zone(conf)
	var c1High, c2High = pm.CornishFisherCoeffs(zOne, γ1, γ2)
	var c1Low, c2Low = pm.CornishFisherCoeffs(-zOne, γ1, γ2)

	// Classical CLT baseline metrics
	var z2 = zOne * zOne
	var ciCLT = (z2 * dx) / (houseEdge * houseEdge)
	var nMaxCLT = ciCLT / 4.0
	var brMaxCLT = (z2 * dx) / (4.0 * houseEdge)
	var brPlayerNMaxCLT = (3.0 * z2 * dx) / (4.0 * houseEdge)
	var brPlayerCICLT = (2.0 * z2 * dx) / houseEdge

	// Solve cubic for CI_CF: houseEdge*u^3 - (zOne*σ)*u^2 - (c1High*σ)*u - (c2High*σ) = 0
	var uCI = pm.SolveCubicMaxRealRoot(
		houseEdge,
		-zOne*σ,
		-c1High*σ,
		-c2High*σ,
	)
	if math.IsNaN(uCI) {
		return CFBankrollResult{}, errors.New("cubic leading coefficient 'a' cannot be zero")
	}
	var ciCF = uCI * uCI

	// Solve cubic for Nmax_CF: 2*houseEdge*u^3 - (zOne*σ)*u^2 + (c2High*σ) = 0
	var uPeak = pm.SolveCubicMaxRealRoot(
		2.0*houseEdge,
		-zOne*σ,
		0.0,
		c2High*σ,
	)
	if math.IsNaN(uPeak) {
		return CFBankrollResult{}, errors.New("cubic leading coefficient 'a' cannot be zero")
	}
	var nMaxCF float64 = uPeak * uPeak

	// Casino peak bankroll at Nmax_CF
	var brMaxCF float64 = σ * (0.5*zOne*uPeak + c1High + (1.5*c2High)/uPeak)
	if brMaxCF < 0 {
		brMaxCF = 0.0
	}

	// Player bankroll at Nmax_CF and CI_CF
	var brPlayerNMaxCF = pm.CFBRplayer(conf, ev, σ, γ1, γ2, nMaxCF)
	var brPlayerCICF = pm.CFBRplayer(conf, ev, σ, γ1, γ2, ciCF)

	var ratioNMax float64
	if brMaxCF > 0 {
		ratioNMax = brPlayerNMaxCF / brMaxCF
	}

	// Monotonicity checks (dw/dz > 0) for upper and lower quantiles
	var monoPeakHigh = pm.CornishFisherDerivative(zOne, γ1, γ2, nMaxCF) > 0
	var monoCIHigh = pm.CornishFisherDerivative(zOne, γ1, γ2, ciCF) > 0
	var monoPlayerNMax = pm.CornishFisherDerivative(-zOne, γ1, γ2, nMaxCF) > 0
	var monoPlayerCI = pm.CornishFisherDerivative(-zOne, γ1, γ2, ciCF) > 0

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

// TestCalcCFBankrollAndConvergence_CLTEquivalence verifies that when γ1 = 0 and γ2 = 0,
// all Cornish-Fisher adjusted metrics collapse identically to classical CLT formulas.
func TestCalcCFBankrollAndConvergence_CLTEquivalence(t *testing.T) {
	var ev float64 = 0.96
	var dx float64 = 64.0
	var γ1 float64 = 0.0
	var γ2 float64 = 0.0
	var conf float64 = 0.95
	var tol float64 = 1e-9

	var σ = math.Sqrt(dx)

	if ev >= 1 {
		t.Fatalf("house edge (1 - EV) must be positive")
	}

	var res, err = CalcCFBankrollAndConvergence(conf, ev, dx, γ1, γ2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !almostEqual(res.C1High, 0.0, tol) || !almostEqual(res.C2High, 0.0, tol) {
		t.Errorf("expected zero CF coefficients, got C1High=%v, C2High=%v", res.C1High, res.C2High)
	}

	if !almostEqual(res.NMaxCF, res.NMaxCLT, tol) {
		t.Errorf("NMaxCF (%v) != NMaxCLT (%v)", res.NMaxCF, res.NMaxCLT)
	}
	if !almostEqual(res.BRMaxCF, res.BRMaxCLT, tol) {
		t.Errorf("BRMaxCF (%v) != BRMaxCLT (%v)", res.BRMaxCF, res.BRMaxCLT)
	}
	if !almostEqual(res.CICF, res.CICLT, tol) {
		t.Errorf("CICF (%v) != CICLT (%v)", res.CICF, res.CICLT)
	}
	if !almostEqual(res.BRPlayerAtNMaxCF, res.BRPlayerAtNMaxCLT, tol) {
		t.Errorf("BRPlayerAtNMaxCF (%v) != BRPlayerAtNMaxCLT (%v)", res.BRPlayerAtNMaxCF, res.BRPlayerAtNMaxCLT)
	}
	if !almostEqual(res.BRPlayerAtCICF, res.BRPlayerAtCICLT, tol) {
		t.Errorf("BRPlayerAtCICF (%v) != BRPlayerAtCICLT (%v)", res.BRPlayerAtCICF, res.BRPlayerAtCICLT)
	}

	// Verify exact 3:1 player-to-casino bankroll ratio at NMax under CLT
	if !almostEqual(res.RatioAtNMaxCF, 3.0, tol) {
		t.Errorf("expected RatioAtNMaxCF = 3.0 under CLT, got %v", res.RatioAtNMaxCF)
	}

	// Verify standalone CFBRplayer matches CLT formula at arbitrary horizon
	var horizon = 2500.0
	var brPlayerCF = pm.CFBRplayer(conf, ev, σ, γ1, γ2, horizon)
	var expectedCLT = pm.BRplayer(res.ZOne, ev, σ, horizon)
	if !almostEqual(brPlayerCF, expectedCLT, tol) {
		t.Errorf("CFBRplayer (%v) != CLT expectation (%v)", brPlayerCF, expectedCLT)
	}
}

// TestCalcCFBankrollAndConvergence_SkewedBehavior verifies peak derivative zeroing,
// convergence break-even condition, and bankroll ratio shift for right-skewed slots.
func TestCalcCFBankrollAndConvergence_SkewedBehavior(t *testing.T) {
	var ev float64 = 0.96
	var dx float64 = 64.0
	var γ1 float64 = 18.0
	var γ2 float64 = 450.0
	var conf float64 = 0.95
	var tol float64 = 1e-8

	var res, err = CalcCFBankrollAndConvergence(conf, ev, dx, γ1, γ2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var σ float64 = math.Sqrt(dx)
	var houseEdge float64 = 1.0 - ev

	// 1. Check break-even condition at CICF: EV + w(CICF)*sigma/sqrt(CICF) == 1.0
	var wAtCI float64 = pm.CornishFisherQuantile(res.ZOne, γ1, γ2, res.CICF)
	var upperRTPAtCI float64 = ev + (wAtCI*σ)/math.Sqrt(res.CICF)
	if !almostEqual(upperRTPAtCI, 1.0, tol) {
		t.Errorf("break-even condition violated at CICF: upper RTP = %v (expected 1.0)", upperRTPAtCI)
	}

	// 2. Check extremum condition at NMaxCF: d(BR_casino_CF)/dn == 0
	var sqrtNMax float64 = math.Sqrt(res.NMaxCF)
	var derivAtPeak float64 = (res.ZOne*σ)/(2.0*sqrtNMax) -
		(res.C2High*σ)/(2.0*res.NMaxCF*sqrtNMax) -
		houseEdge
	if !almostEqual(derivAtPeak, 0.0, tol) {
		t.Errorf("derivative of casino bankroll at NMaxCF is non-zero: %v", derivAtPeak)
	}

	// 3. Verify positive skewness increases casino peak bankroll and decreases player bankroll
	if res.BRMaxCF <= res.BRMaxCLT {
		t.Errorf("expected BRMaxCF (%v) > BRMaxCLT (%v) for positive skewness", res.BRMaxCF, res.BRMaxCLT)
	}
	if res.BRPlayerAtNMaxCF >= res.BRPlayerAtNMaxCLT {
		t.Errorf("expected BRPlayerAtNMaxCF (%v) < BRPlayerAtNMaxCLT (%v) due to zero-floor right skew",
			res.BRPlayerAtNMaxCF, res.BRPlayerAtNMaxCLT)
	}

	// 4. Consequently, player-to-casino bankroll ratio at NMaxCF drops strictly below 3.0
	if res.RatioAtNMaxCF >= 3.0 || res.RatioAtNMaxCF <= 0.0 {
		t.Errorf("expected 0 < RatioAtNMaxCF < 3.0 under positive skew, got %v", res.RatioAtNMaxCF)
	}

	// 5. Monotonicity flags should be true for this standard high-volatility configuration
	if !res.MonotonicPeakHigh || !res.MonotonicCIHigh || !res.MonotonicPlayerNMax || !res.MonotonicPlayerCI {
		t.Errorf("expected all monotonicity checks to pass at NMaxCF and CICF, got %+v", res)
	}
}

// TestPlayerBankrollCF_ShortHorizonZeroFloor verifies that extreme positive skewness
// on a very short horizon cannot produce a negative bankroll requirement.
func TestPlayerBankrollCF_ShortHorizonZeroFloor(t *testing.T) {
	var ev float64 = 0.96
	var dx float64 = 100.0
	var γ1 float64 = 40.0
	var γ2 float64 = 2000.0
	var conf float64 = 0.95
	var shortSpins float64 = 5.0

	var σ float64 = math.Sqrt(dx)

	if ev >= 1 {
		t.Fatalf("house edge (1 - EV) must be positive")
	}

	var br = pm.CFBRplayer(conf, ev, σ, γ1, γ2, shortSpins)
	if br < 0.0 {
		t.Errorf("expected non-negative player bankroll, got %v", br)
	}

	// Verify monotonicity guard detects non-monotonic folding on ultra-short horizon
	var z float64 = pm.Zone(conf)
	var deriv float64 = pm.CornishFisherDerivative(-z, γ1, γ2, shortSpins)
	if deriv > 0 {
		t.Errorf("expected non-monotonic derivative (<= 0) at ultra-short horizon n=%v, got %v", shortSpins, deriv)
	}
}

// TestCalcCFBankrollAndConvergence_InvalidInputs verifies validation of house edge and variance.
func TestCalcCFBankrollAndConvergence_InvalidInputs(t *testing.T) {
	var _, errEV = CalcCFBankrollAndConvergence(0.95, 1.02, 25.0, 5.0, 20.0)
	if errEV == nil {
		t.Errorf("expected error when EV >= 1.0")
	}

	var _, errDX = CalcCFBankrollAndConvergence(0.95, 0.96, 0.0, 5.0, 20.0)
	if errDX == nil {
		t.Errorf("expected error when DX <= 0.0")
	}
}
