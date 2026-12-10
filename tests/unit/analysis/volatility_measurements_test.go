package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/volatility"
)

func TestTrueRangeHandlesFirstBarAndPreviousClose(t *testing.T) {
	high := []float64{11, 13, 12}
	low := []float64{9, 10, 8}
	close := []float64{10, 12, 9}
	got, err := volatility.TrueRange(high, low, close, true)
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{2, 3, 4}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("true range[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	got, err = volatility.TrueRange(high, low, close, false)
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(got[0]) || got[1] != 3 || got[2] != 4 {
		t.Fatalf("handleFirst=false result = %v", got)
	}
}

func TestTrueRangeRejectsMismatchedAndInvalidPrices(t *testing.T) {
	if _, err := volatility.TrueRange([]float64{2}, nil, []float64{1}, true); err == nil {
		t.Fatal("expected unequal lengths error")
	}
	cases := []struct {
		high, low, close []float64
	}{
		{[]float64{math.NaN()}, []float64{0}, []float64{0}},
		{[]float64{2}, []float64{3}, []float64{2.5}},
		{[]float64{2}, []float64{1}, []float64{3}},
		{[]float64{math.Inf(1)}, []float64{0}, []float64{0}},
	}
	for i, tc := range cases {
		if _, err := volatility.TrueRange(tc.high, tc.low, tc.close, true); err == nil {
			t.Errorf("case %d: expected invalid OHLC error", i)
		}
	}
}

func TestWilderMovingAverageUsesSMASeedAndSkipsMissingValues(t *testing.T) {
	values := []float64{math.NaN(), 1, 2, 3, math.NaN(), 5}
	got, err := volatility.WilderMovingAverage(values, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{math.NaN(), math.NaN(), 1.5, 2.25, 2.25, 3.625}
	for i := range want {
		if math.IsNaN(want[i]) {
			if !math.IsNaN(got[i]) {
				t.Errorf("value[%d] = %v, want NaN", i, got[i])
			}
			continue
		}
		if math.Abs(got[i]-want[i]) > 1e-12 {
			t.Errorf("value[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestWilderMovingAverageRejectsInvalidLengthAndInfinity(t *testing.T) {
	if _, err := volatility.WilderMovingAverage([]float64{1}, 0); err == nil {
		t.Fatal("expected invalid length error")
	}
	if _, err := volatility.WilderMovingAverage([]float64{1, math.Inf(1)}, 1); err == nil {
		t.Fatal("expected infinite input error")
	}
}

func TestATRMatchesSourceSteadyRangeFixture(t *testing.T) {
	const n = 60
	high, low, close := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range close {
		close[i] = 100 + float64(i)
		high[i], low[i] = close[i]+0.5, close[i]-0.5
	}
	got, err := volatility.ATR(high, low, close, 14)
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(got[12]) {
		t.Fatal("ATR must be NaN before the seed completes")
	}
	if math.Abs(got[n-1]-1.5) > 0.01 {
		t.Fatalf("ATR = %v, want 1.5", got[n-1])
	}
}

func TestATRRejectsInvalidLengthAndInput(t *testing.T) {
	if _, err := volatility.ATR([]float64{2}, []float64{1}, []float64{1.5}, 0); err == nil {
		t.Fatal("expected invalid ATR length error")
	}
	if _, err := volatility.ATR([]float64{2}, nil, []float64{1.5}, 2); err == nil {
		t.Fatal("expected invalid ATR input error")
	}
}

func TestWilderMovingAverageRejectsOverflowedSeed(t *testing.T) {
	values := []float64{math.MaxFloat64, math.MaxFloat64}
	if _, err := volatility.WilderMovingAverage(values, 2); err == nil {
		t.Fatal("expected overflowed seed sum error")
	}
}

func TestTrueRangeRejectsOverflowedRange(t *testing.T) {
	high := []float64{math.MaxFloat64}
	low := []float64{-math.MaxFloat64}
	close := []float64{0}
	if _, err := volatility.TrueRange(high, low, close, true); err == nil {
		t.Fatal("expected overflowed true range error")
	}
}
