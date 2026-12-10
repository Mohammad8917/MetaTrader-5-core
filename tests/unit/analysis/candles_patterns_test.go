package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/candles"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func patternCandle(open, high, low, close float64) contracts.Candle {
	return contracts.Candle{Open: open, High: high, Low: low, Close: close}
}

func TestDescribeCandleMatchesSourceHammerFixture(t *testing.T) {
	previous := patternCandle(105, 106, 100, 101)
	current := patternCandle(101, 102.5, 96, 102)
	got, err := candles.Describe(current, &previous, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Direction != "up" || got.Pattern != "bullish pin bar (long lower wick)" {
		t.Fatalf("hammer shape = %#v", got)
	}
	if math.Abs(got.RangeATR-3.25) > 1e-9 || math.Abs(got.BodyPct-100.0/6.5) > 1e-9 {
		t.Fatalf("hammer normalized metrics = %#v", got)
	}
}

func TestDescribeCandleMatchesSourceEngulfingAndStrongFixture(t *testing.T) {
	previous := patternCandle(105, 106, 100, 101)
	current := patternCandle(100.5, 106.5, 100, 106)
	got, err := candles.Describe(current, &previous, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Pattern != "strong bullish candle, bullish engulfing" {
		t.Fatalf("engulfing pattern = %q", got.Pattern)
	}
	if math.Abs(got.CloseInRange-6.0/6.5) > 1e-9 {
		t.Fatalf("close-in-range = %v", got.CloseInRange)
	}
}

func TestDescribeCandleFindsDojiAndInsideBar(t *testing.T) {
	previous := patternCandle(105, 106, 100, 101)
	current := patternCandle(103, 104, 102, 103.1)
	got, err := candles.Describe(current, &previous, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Pattern != "doji, inside bar" {
		t.Fatalf("inside candle pattern = %q", got.Pattern)
	}
}

func TestDescribeCandleFindsOutsideAndBearishPatterns(t *testing.T) {
	previous := patternCandle(100, 104, 96, 103)
	outside := patternCandle(104, 106, 94, 95)
	got, err := candles.Describe(outside, &previous, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Direction != "down" || got.Pattern != "strong bearish candle, bearish engulfing" &&
		got.Pattern != "bearish engulfing, outside bar" {
		t.Fatalf("outside bearish candle = %#v", got)
	}

	bearishPin := patternCandle(105, 110, 102, 104)
	got, err = candles.Describe(bearishPin, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Pattern != "bearish pin bar (long upper wick)" {
		t.Fatalf("bearish pin bar = %#v", got)
	}
}

func TestDescribeCandleFlatAndUnknownATR(t *testing.T) {
	flat := patternCandle(1, 1, 1, 1)
	got, err := candles.Describe(flat, nil, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Direction != "flat" || got.Pattern != "" ||
		!math.IsNaN(got.BodyPct) || got.RangeATR != 0 {
		t.Fatalf("flat candle shape = %#v", got)
	}

	normal := patternCandle(1, 2, 0, 1.5)
	got, err = candles.Describe(normal, nil, math.NaN())
	if err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(got.RangeATR) {
		t.Fatalf("unknown ATR should leave RangeATR NaN, got %v", got.RangeATR)
	}
}

func TestDescribeCandleRejectsInvalidCurrentAndPreviousOHLC(t *testing.T) {
	valid := patternCandle(1, 2, 0, 1.5)
	bad := patternCandle(1, 2, 3, 1.5)
	if _, err := candles.Describe(bad, nil, 1); err == nil {
		t.Fatal("expected invalid current candle error")
	}
	if _, err := candles.Describe(valid, &bad, 1); err == nil {
		t.Fatal("expected invalid previous candle error")
	}
	bad = patternCandle(1, 2, 0, math.NaN())
	if _, err := candles.Describe(bad, nil, 1); err == nil {
		t.Fatal("expected non-finite OHLC error")
	}
	if _, err := candles.Describe(valid, nil, math.Inf(1)); err == nil {
		t.Fatal("expected infinite ATR error")
	}
}

func TestDescribeCandleRejectsOverflowedGeometryAndATRRatio(t *testing.T) {
	wide := patternCandle(0, math.MaxFloat64, -math.MaxFloat64, 0)
	if _, err := candles.Describe(wide, nil, 1); err == nil {
		t.Fatal("expected overflowed candle span error")
	}
	normal := patternCandle(0, 2, 0, 1)
	if _, err := candles.Describe(normal, nil, math.SmallestNonzeroFloat64); err == nil {
		t.Fatal("expected overflowed range/ATR error")
	}
}

func TestDescribeCandleFindsOutsideBarWithoutEngulfing(t *testing.T) {
	previous := patternCandle(100, 102, 98, 101)
	current := patternCandle(99, 105, 95, 102)
	got, err := candles.Describe(current, &previous, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Pattern != "outside bar" {
		t.Fatalf("outside bar pattern = %q", got.Pattern)
	}
}

func TestDescribeCandleRejectsOpenAndCloseOutsideRange(t *testing.T) {
	valid := patternCandle(1, 3, 0, 2)
	cases := []contracts.Candle{
		{Open: -1, High: 3, Low: 0, Close: 2},
		{Open: 4, High: 3, Low: 0, Close: 2},
		{Open: 1, High: 3, Low: 0, Close: -1},
		{Open: 1, High: 3, Low: 0, Close: 4},
	}
	for i, bad := range cases {
		if _, err := candles.Describe(bad, nil, 1); err == nil {
			t.Errorf("case %d: expected invalid OHLC range error", i)
		}
	}
	if _, err := candles.Describe(valid, nil, 1); err != nil {
		t.Fatalf("valid candle rejected: %v", err)
	}
}
