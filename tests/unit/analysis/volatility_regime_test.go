package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/volatility"
)

func TestATRPercentileMatchesStrictPreviousWindowRanking(t *testing.T) {
	cases := []struct {
		name   string
		values []float64
		window int
		want   float64
	}{
		{"latest above all", []float64{1, 2, 3, 4}, 3, 100},
		{"two of three below", []float64{2, 4, 1, 3}, 3, 200.0 / 3},
		{"equal values are not below", []float64{2, 3, 3, 3}, 3, 100.0 / 3},
		{"only preceding window counts", []float64{100, 1, 2, 3}, 2, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := volatility.ATRPercentile(tc.values, tc.window)
			if math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("ATRPercentile(%v, %d) = %v, want %v", tc.values, tc.window, got, tc.want)
			}
		})
	}
}

func TestATRPercentileReturnsNaNForIncompleteOrInvalidData(t *testing.T) {
	cases := []struct {
		values []float64
		window int
	}{
		{nil, 2},
		{[]float64{1, 2}, 2},
		{[]float64{1, 2, 3}, 0},
		{[]float64{1, math.NaN(), 3, 4}, 3},
		{[]float64{1, 2, math.Inf(1)}, 2},
		{[]float64{1, -1, 3}, 2},
	}
	for _, tc := range cases {
		if !math.IsNaN(volatility.ATRPercentile(tc.values, tc.window)) {
			t.Errorf("ATRPercentile(%v, %d) should be NaN", tc.values, tc.window)
		}
	}
}
