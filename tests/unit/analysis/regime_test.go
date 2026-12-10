package analysis_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/regime"
)

func TestClassifyPreservesSourceThresholdBoundaries(t *testing.T) {
	cases := []struct {
		name      string
		method    regime.Method
		value     float64
		threshold float64
		want      regime.State
	}{
		{"ER at threshold is trend", regime.MethodER, 0.3, 0.3, regime.StateTrend},
		{"ER below threshold is range", regime.MethodER, 0.299, 0.3, regime.StateRange},
		{"ADX at threshold is trend", regime.MethodADX, 25, 25, regime.StateTrend},
		{"Hurst at threshold is range", regime.MethodHurst, 0.5, 0.5, regime.StateRange},
		{"Hurst above threshold is trend", regime.MethodHurst, 0.501, 0.5, regime.StateTrend},
		{"unknown method", regime.Method("rsi"), 60, 50, regime.StateUnknown},
		{"unknown value", regime.MethodER, math.NaN(), 0.3, regime.StateUnknown},
		{"infinite threshold", regime.MethodADX, 30, math.Inf(1), regime.StateUnknown},
		{"ER threshold too high", regime.MethodER, 0.9, 1.1, regime.StateUnknown},
		{"ADX threshold too high", regime.MethodADX, 90, 101, regime.StateUnknown},
		{"Hurst threshold at one", regime.MethodHurst, 0.9, 1, regime.StateUnknown},
		{"threshold not positive", regime.MethodER, 0.9, 0, regime.StateUnknown},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := regime.Classify(tc.method, tc.value, tc.threshold); got != tc.want {
				t.Fatalf("Classify(%q, %v, %v) = %q, want %q",
					tc.method, tc.value, tc.threshold, got, tc.want)
			}
		})
	}
}

func TestEfficiencyRatioMatchesSourceFixtures(t *testing.T) {
	line := []float64{1, 2, 3, 4, 5, 6}
	got := regime.EfficiencyRatio(line, 3)
	if !math.IsNaN(got[2]) {
		t.Fatal("first length values must be NaN")
	}
	if math.Abs(got[5]-1) > 1e-12 {
		t.Fatalf("straight-line ER = %v, want 1", got[5])
	}

	zigzag := []float64{1, 2, 1, 2, 1, 2, 1}
	got = regime.EfficiencyRatio(zigzag, 4)
	if math.Abs(got[6]) > 1e-12 {
		t.Fatalf("closed-loop ER = %v, want 0", got[6])
	}
	got = regime.EfficiencyRatio(zigzag, 3)
	if math.Abs(got[3]-1.0/3) > 1e-12 {
		t.Fatalf("partial ER = %v, want 1/3", got[3])
	}
	got = regime.EfficiencyRatio([]float64{5, 5, 5, 5}, 2)
	if got[3] != 0 {
		t.Fatalf("flat ER = %v, want 0", got[3])
	}
	if !math.IsNaN(regime.EfficiencyRatio(line, 0)[5]) {
		t.Fatal("non-positive length must produce missing values")
	}
	if !math.IsNaN(regime.EfficiencyRatio([]float64{1, 2, math.NaN(), 4}, 2)[3]) {
		t.Fatal("non-finite close must produce a missing ratio")
	}
}

func TestHurstExponentSeparatesPersistentAndAntiPersistentSeries(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 5))
	walk := []float64{100}
	alternating := []float64{100}
	trend := []float64{100}
	step := 0.0
	for i := range 400 {
		walk = append(walk, walk[len(walk)-1]*math.Exp(0.01*rng.NormFloat64()))
		sign := 1.0
		if i%2 == 0 {
			sign = -1
		}
		alternating = append(alternating, alternating[len(alternating)-1]*
			math.Exp(0.01*sign+0.001*rng.NormFloat64()))
		step = 0.95*step + 0.01*rng.NormFloat64()
		trend = append(trend, trend[len(trend)-1]*math.Exp(step))
	}
	hw := regime.HurstExponent(walk)
	ha := regime.HurstExponent(alternating)
	ht := regime.HurstExponent(trend)
	if !(ha < 0.3 && ht > 0.8 && hw > ha && hw < ht) {
		t.Fatalf("Hurst anti-persistent=%v random-walk=%v persistent=%v", ha, hw, ht)
	}
	if !math.IsNaN(regime.HurstExponent(walk[:20])) {
		t.Fatal("too few returns must produce NaN")
	}
}

func TestHurstExponentRandomWalksCentreNearHalf(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7))
	for _, window := range []int{100, 200, 400} {
		var sum float64
		var above int
		const walks = 1000
		for range walks {
			closes := []float64{100}
			for range window {
				closes = append(closes, closes[len(closes)-1]*math.Exp(0.01*rng.NormFloat64()))
			}
			value := regime.HurstExponent(closes)
			sum += value
			if value > 0.5 {
				above++
			}
		}
		mean := sum / walks
		if math.Abs(mean-0.5) > 0.03 {
			t.Errorf("window %d: mean Hurst %v, want near 0.5", window, mean)
		}
		if math.Abs(float64(above)/walks-0.5) > 0.12 {
			t.Errorf("window %d: fraction above 0.5 = %v, want near 0.5", window, float64(above)/walks)
		}
	}
}

func TestHurstExponentRejectsInvalidPrices(t *testing.T) {
	for _, closes := range [][]float64{
		{1, 0, 2}, {1, -1, 2}, {1, math.NaN(), 2}, {1, math.Inf(1), 2},
	} {
		if !math.IsNaN(regime.HurstExponent(closes)) {
			t.Errorf("HurstExponent(%v) should be NaN", closes)
		}
	}
}

func TestHurstExponentSkipsFlatSubperiodsAndUsesLargeSampleCorrection(t *testing.T) {
	flat := make([]float64, 100)
	for i := range flat {
		flat[i] = 100
	}
	if !math.IsNaN(regime.HurstExponent(flat)) {
		t.Fatal("flat returns must not produce a Hurst estimate")
	}

	long := make([]float64, 1025)
	for i := range long {
		long[i] = 100 * math.Exp(0.001*float64(i)+0.01*math.Sin(float64(i)))
	}
	if value := regime.HurstExponent(long); math.IsNaN(value) || math.IsInf(value, 0) {
		t.Fatalf("large-sample Hurst estimate is not finite: %v", value)
	}
}

func TestClassifyRejectsOutOfDomainERAndADXValues(t *testing.T) {
	cases := []struct {
		method regime.Method
		value  float64
	}{
		{regime.MethodER, -0.01},
		{regime.MethodER, 1.01},
		{regime.MethodADX, -0.01},
		{regime.MethodADX, 100.01},
	}
	for _, tc := range cases {
		if got := regime.Classify(tc.method, tc.value, 0.5); got != regime.StateUnknown {
			t.Errorf("Classify(%q, %v, 0.5) = %q, want unknown", tc.method, tc.value, got)
		}
	}
	// Hurst estimates are not clamped: the estimator's finite output is
	// classified using its configured threshold.
	if got := regime.Classify(regime.MethodHurst, 1.05, 0.5); got != regime.StateTrend {
		t.Fatalf("finite Hurst estimate above one = %q, want trend", got)
	}
}
