package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/candles"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func TestDescribeCandleATRContract(t *testing.T) {
	candle := patternCandle(2, 12, 0, 10)
	tests := []struct {
		name string
		atr  float64
		want float64
	}{
		{name: "zero ATR", atr: 0, want: math.NaN()},
		{name: "negative finite ATR", atr: -2, want: math.NaN()},
		{name: "NaN ATR", atr: math.NaN(), want: math.NaN()},
		{name: "positive ATR", atr: 2, want: 6},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := candles.Describe(candle, nil, tt.atr)
			if err != nil {
				t.Fatal(err)
			}
			if math.IsNaN(tt.want) {
				if !math.IsNaN(got.RangeATR) {
					t.Fatalf("RangeATR = %v, want NaN", got.RangeATR)
				}
				return
			}
			if got.RangeATR != tt.want {
				t.Fatalf("RangeATR = %v, want %v", got.RangeATR, tt.want)
			}
		})
	}
}

func TestDescribeCandleRejectsBothInfiniteATRSigns(t *testing.T) {
	candle := patternCandle(2, 12, 0, 10)
	for _, atr := range []float64{math.Inf(1), math.Inf(-1)} {
		if _, err := candles.Describe(candle, nil, atr); err == nil {
			t.Errorf("ATR %v: expected error", atr)
		}
	}
}

func TestDescribeZeroSpanKeepsRatiosNaNAndRangeATRZero(t *testing.T) {
	candle := patternCandle(5, 5, 5, 5)
	got, err := candles.Describe(candle, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.RangeATR != 0 {
		t.Fatalf("RangeATR = %v, want 0", got.RangeATR)
	}
	for name, value := range map[string]float64{
		"BodyPct": got.BodyPct, "UpperWickPct": got.UpperWickPct,
		"LowerWickPct": got.LowerWickPct, "CloseInRange": got.CloseInRange,
	} {
		if !math.IsNaN(value) {
			t.Errorf("%s = %v, want NaN", name, value)
		}
	}
	if got.Pattern != "" {
		t.Fatalf("zero-span candle pattern = %q, want empty", got.Pattern)
	}
}

func TestDescribeCandleUsesFirstGeometricPatternOnly(t *testing.T) {
	// This geometry satisfies both doji and bearish-pin thresholds. Doji has
	// precedence and must be the sole reported pattern.
	candle := patternCandle(1, 10, 0, 1.5)
	got, err := candles.Describe(candle, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Pattern != "doji" {
		t.Fatalf("Pattern = %q, want only doji", got.Pattern)
	}
}

func TestDescribeCandleDoesNotAppendPreviousCandlePatterns(t *testing.T) {
	tests := []struct {
		name     string
		current  contracts.Candle
		previous contracts.Candle
		atr      float64
		want     string
	}{
		{
			name:     "bullish engulfing geometry remains strong bullish only",
			current:  patternCandle(100.5, 106.5, 100, 106),
			previous: patternCandle(105, 106, 100, 101),
			atr:      2,
			want:     "strong bullish candle",
		},
		{
			name:     "bearish engulfing geometry remains strong bearish only",
			current:  patternCandle(104, 106, 94, 95),
			previous: patternCandle(100, 104, 96, 103),
			atr:      2,
			want:     "strong bearish candle",
		},
		{
			name:     "inside bar relation is not emitted",
			current:  patternCandle(103, 104, 102, 103.1),
			previous: patternCandle(105, 106, 100, 101),
			atr:      2,
			want:     "doji",
		},
		{
			name:     "outside bar relation is not emitted",
			current:  patternCandle(99, 105, 95, 102),
			previous: patternCandle(100, 102, 98, 101),
			atr:      2,
			want:     "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := candles.Describe(tt.current, &tt.previous, tt.atr)
			if err != nil {
				t.Fatal(err)
			}
			if got.Pattern != tt.want {
				t.Fatalf("Pattern = %q, want %q", got.Pattern, tt.want)
			}
		})
	}
}

func TestDescribeCandleStillValidatesPreviousWhenNotUsedForPatterns(t *testing.T) {
	current := patternCandle(1, 3, 0, 2)
	invalidPrevious := patternCandle(1, 2, 3, 1.5)
	if _, err := candles.Describe(current, &invalidPrevious, 1); err == nil {
		t.Fatal("expected invalid previous candle to be rejected")
	}
}
