package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/trend"
)

func TestDMIMatchesSourceSteadyUptrendFixture(t *testing.T) {
	const n = 60
	high, low, close := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range close {
		close[i] = 100 + float64(i)
		high[i], low[i] = close[i]+0.5, close[i]-0.5
	}
	plus, minus, adx, err := trend.DMI(high, low, close, 14, 14)
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(adx[26]) {
		t.Fatal("ADX must be NaN before its seed completes")
	}
	if math.IsNaN(adx[27]) {
		t.Fatal("ADX should be available on the 28th bar")
	}
	if plus[n-1] <= minus[n-1] {
		t.Fatalf("+DI %v should exceed -DI %v in a steady rise", plus[n-1], minus[n-1])
	}
	if math.Abs(adx[n-1]-100) > 1e-9 {
		t.Fatalf("ADX = %v, want 100", adx[n-1])
	}
}

func TestDMIHandlesEmptySeries(t *testing.T) {
	plus, minus, adx, err := trend.DMI(nil, nil, nil, 14, 14)
	if err != nil {
		t.Fatal(err)
	}
	if len(plus) != 0 || len(minus) != 0 || len(adx) != 0 {
		t.Fatalf("empty DMI result = %v, %v, %v", plus, minus, adx)
	}
}

func TestDMIRejectsInvalidLengthsAndInputs(t *testing.T) {
	validHigh := []float64{2, 3}
	validLow := []float64{1, 2}
	validClose := []float64{1.5, 2.5}
	if _, _, _, err := trend.DMI(validHigh, validLow, validClose, 0, 1); err == nil {
		t.Fatal("expected invalid DI length error")
	}
	if _, _, _, err := trend.DMI(validHigh, validLow, validClose, 1, 0); err == nil {
		t.Fatal("expected invalid ADX smoothing error")
	}
	if _, _, _, err := trend.DMI(validHigh, nil, validClose, 1, 1); err == nil {
		t.Fatal("expected unequal lengths error")
	}
	if _, _, _, err := trend.DMI([]float64{math.NaN()}, []float64{0}, []float64{0}, 1, 1); err == nil {
		t.Fatal("expected non-finite OHLC error")
	}
}

func TestDMIMatchesSourceSteadyDowntrend(t *testing.T) {
	const n = 40
	high, low, close := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range close {
		close[i] = 200 - float64(i)
		high[i], low[i] = close[i]+0.5, close[i]-0.5
	}
	plus, minus, adx, err := trend.DMI(high, low, close, 5, 5)
	if err != nil {
		t.Fatal(err)
	}
	if minus[n-1] <= plus[n-1] || math.Abs(adx[n-1]-100) > 1e-9 {
		t.Fatalf("downtrend DMI +DI=%v -DI=%v ADX=%v", plus[n-1], minus[n-1], adx[n-1])
	}
}

func TestDMIHandlesZeroDirectionalMovement(t *testing.T) {
	const n = 8
	high, low, close := make([]float64, n), make([]float64, n), make([]float64, n)
	for i := range close {
		high[i], low[i], close[i] = 101, 99, 100
	}
	plus, minus, adx, err := trend.DMI(high, low, close, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if plus[n-1] != 0 || minus[n-1] != 0 || adx[n-1] != 0 {
		t.Fatalf("flat DMI +DI=%v -DI=%v ADX=%v", plus[n-1], minus[n-1], adx[n-1])
	}
}

func TestDMIRejectsOverflowedTrueRangeSeed(t *testing.T) {
	high := []float64{1e308, 1e308, 1e308}
	low := []float64{0, 0, 0}
	close := []float64{5e307, 5e307, 5e307}
	if _, _, _, err := trend.DMI(high, low, close, 2, 1); err == nil {
		t.Fatal("expected overflowed average true range seed error")
	}
}

func TestDMIComputesLargeFiniteDirectionalRatiosWithoutIntermediateOverflow(t *testing.T) {
	high := []float64{1.1e307, 1.4e307}
	low := []float64{0, 0}
	close := []float64{1e307, 1.2e307}
	plus, minus, _, err := trend.DMI(high, low, close, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := (3e306 / 1.4e307) * 100
	if math.IsNaN(plus[1]) || math.IsInf(plus[1], 0) ||
		math.IsNaN(minus[1]) || math.IsInf(minus[1], 0) {
		t.Fatalf("large finite inputs produced non-finite DI: +DI=%v -DI=%v", plus[1], minus[1])
	}
	if math.Abs(plus[1]-want) > 1e-10 {
		t.Fatalf("+DI = %v, want %v", plus[1], want)
	}
}


func TestDMIPropagatesTrueRangeOverflow(t *testing.T) {
	high := []float64{math.MaxFloat64, math.MaxFloat64}
	low := []float64{-math.MaxFloat64, -math.MaxFloat64}
	close := []float64{0, 0}
	if _, _, _, err := trend.DMI(high, low, close, 1, 1); err == nil {
		t.Fatal("expected true-range overflow to be rejected")
	}
}
