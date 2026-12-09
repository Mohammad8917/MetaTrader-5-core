package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5/internal/analysis/trend"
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
