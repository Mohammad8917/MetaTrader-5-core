package analysis_test

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/fairvaluegaps"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func fvgCandle(open, high, low, close float64, index int) contracts.Candle {
	return contracts.Candle{
		Time:  time.Date(2026, 9, 25, 0, index*15, 0, 0, time.UTC),
		Open:  open,
		High:  high,
		Low:   low,
		Close: close,
	}
}

func fvgScenario() []contracts.Candle {
	rows := [][4]float64{
		{100, 101, 99, 100}, {100, 102, 99.5, 101.5}, {101.5, 103, 101, 102.5},
		{102.5, 104, 102, 103}, {103, 103.5, 101, 101.5}, {101.5, 102, 100, 100.5},
		{100.5, 101, 99, 99.5}, {99.5, 100, 98, 98.5}, {98.5, 99, 97, 97.5},
		{97.5, 99.5, 97.5, 99}, {99, 100, 98.5, 99.5}, {99.5, 101, 99, 100.5},
		{100.5, 102, 100, 101.5}, {101.5, 101.8, 99, 99.5}, {99.5, 100, 96.5, 96.8},
		{96.8, 97, 95, 95.5}, {95.5, 96, 94, 94.5}, {94.5, 96.5, 94.2, 96.2},
		{96.2, 97, 95.5, 96.8}, {96.8, 98, 96.5, 97.8}, {97.8, 98, 95, 95.5},
		{95.5, 96, 93.5, 95.8}, {95.8, 99, 95.5, 98.8}, {98.8, 102.8, 98.7, 102.6},
		{102.6, 103, 101.5, 102.2}, {102.2, 102.5, 100.5, 101}, {101, 101.5, 99.5, 100},
	}
	candles := make([]contracts.Candle, len(rows))
	for i, row := range rows {
		candles[i] = fvgCandle(row[0], row[1], row[2], row[3], i)
	}
	return candles
}

func TestDetectMatchesSourceFixtureAndTracksPartialFill(t *testing.T) {
	got, err := fairvaluegaps.Detect(fvgScenario(), 1, 100, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []fairvaluegaps.Gap{
		{Direction: fairvaluegaps.DirectionBullish, Low: 99, High: 99.5,
			Time: fvgCandle(0, 1, 0, 0, 23).Time, CandlesAgo: 3,
			FilledPct: 80, SizeATR: 2.5, DistanceATR: -0.75},
		{Direction: fairvaluegaps.DirectionBullish, Low: 96, High: 98.7,
			Time: fvgCandle(0, 1, 0, 0, 22).Time, CandlesAgo: 4,
			FilledPct: 0, SizeATR: 2.7, DistanceATR: -2.65},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		actual, expected := got[i], want[i]
		if actual.Direction != expected.Direction || !actual.Time.Equal(expected.Time) ||
			actual.CandlesAgo != expected.CandlesAgo ||
			math.Abs(actual.Low-expected.Low) > 1e-9 ||
			math.Abs(actual.High-expected.High) > 1e-9 ||
			math.Abs(actual.FilledPct-expected.FilledPct) > 1e-9 ||
			math.Abs(actual.SizeATR-expected.SizeATR) > 1e-9 ||
			math.Abs(actual.DistanceATR-expected.DistanceATR) > 1e-9 {
			t.Errorf("gap %d = %#v, want %#v", i, actual, expected)
		}
	}
}

func TestDetectExcludesFullyFilledBullishGap(t *testing.T) {
	candles := []contracts.Candle{
		fvgCandle(9, 10, 8, 9, 0),
		fvgCandle(11, 13, 11, 12, 1),
		fvgCandle(13, 14, 12, 13, 2),
		fvgCandle(11, 12, 9, 10, 3),
	}
	got, err := fairvaluegaps.Detect(candles, 1, 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("fully filled gap remained: %#v", got)
	}
}

func TestDetectBearishGapAndPartialMitigation(t *testing.T) {
	candles := []contracts.Candle{
		fvgCandle(11, 12, 10, 11, 0),
		fvgCandle(9, 9.5, 7, 8, 1),
		fvgCandle(7, 8, 6, 7, 2),
		fvgCandle(8, 9.5, 7.5, 9, 3),
	}
	got, err := fairvaluegaps.Detect(candles, 2, 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %#v, want one bearish gap", got)
	}
	want := fairvaluegaps.Gap{
		Direction: fairvaluegaps.DirectionBearish, Low: 9.5, High: 10,
		Time: candles[1].Time, CandlesAgo: 2, FilledPct: 75,
		SizeATR: 1, DistanceATR: -0.125,
	}
	if got[0] != want {
		t.Fatalf("got %#v, want %#v", got[0], want)
	}
}

func TestDetectLimitsEachDirectionAndSortsByDistance(t *testing.T) {
	got, err := fairvaluegaps.Detect(fvgScenario(), 1, 100, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d gaps, want one per-side limit", len(got))
	}
	if got[0].Low != 99 || got[0].High != 99.5 {
		t.Fatalf("nearest gap = %#v", got[0])
	}
}

func TestDetectEmptyAndInsufficientCandles(t *testing.T) {
	for _, candles := range [][]contracts.Candle{nil, {fvgCandle(1, 2, 0, 1, 0), fvgCandle(1, 2, 0, 1, 1)}} {
		got, err := fairvaluegaps.Detect(candles, 1, 1, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("got %#v, want empty result", got)
		}
	}
}

func TestDetectRejectsInvalidInputs(t *testing.T) {
	valid := fvgScenario()
	for _, atr := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := fairvaluegaps.Detect(valid, atr, 100, 2); err == nil {
			t.Errorf("ATR %v: expected error", atr)
		}
	}
	for _, price := range []float64{math.NaN(), math.Inf(-1)} {
		if _, err := fairvaluegaps.Detect(valid, 1, price, 2); err == nil {
			t.Errorf("price %v: expected error", price)
		}
	}
	if _, err := fairvaluegaps.Detect(valid, 1, 100, 0); err == nil {
		t.Fatal("expected invalid per-side limit error")
	}
	bad := append([]contracts.Candle(nil), valid...)
	bad[0].High = math.NaN()
	if _, err := fairvaluegaps.Detect(bad, 1, 100, 2); err == nil {
		t.Fatal("expected malformed OHLC error")
	}

	zeroTime := append([]contracts.Candle(nil), valid...)
	zeroTime[0].Time = time.Time{}
	if _, err := fairvaluegaps.Detect(zeroTime, 1, 100, 2); err == nil {
		t.Fatal("expected zero timestamp error")
	}
	outOfOrder := append([]contracts.Candle(nil), valid...)
	outOfOrder[2].Time = outOfOrder[1].Time
	if _, err := fairvaluegaps.Detect(outOfOrder, 1, 100, 2); err == nil {
		t.Fatal("expected non-increasing timestamp error")
	}
}

func TestDetectRejectsOverflowedGapMeasurements(t *testing.T) {
	candles := []contracts.Candle{
		{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Open: -9.5e307, High: -9e307, Low: -1e308, Close: -9.5e307},
		{Time: time.Date(2026, 12, 1, 0, 1, 0, 0, time.UTC), Open: 0, High: 1e307, Low: -1e307, Close: 0},
		{Time: time.Date(2026, 12, 1, 0, 2, 0, 0, time.UTC), Open: 9.5e307, High: 1e308, Low: 9e307, Close: 9.5e307},
	}
	if _, err := fairvaluegaps.Detect(candles, 1, 0, 2); err == nil {
		t.Fatal("expected overflowed gap size to be rejected")
	}
}

func TestDetectExcludesFullyFilledBearishGap(t *testing.T) {
	candles := []contracts.Candle{
		fvgCandle(11, 12, 10, 11, 0),
		fvgCandle(9, 9.5, 7, 8, 1),
		fvgCandle(7, 8, 6, 7, 2),
		fvgCandle(10, 11, 7, 10.5, 3),
	}
	got, err := fairvaluegaps.Detect(candles, 1, 9, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("fully filled bearish gap remained: %#v", got)
	}
}

func TestDetectAppliesPerSideLimitToBearishGaps(t *testing.T) {
	candles := []contracts.Candle{
		fvgCandle(11, 12, 10, 11, 0),
		fvgCandle(9, 9.5, 8, 9, 1),
		fvgCandle(7, 8, 6, 7, 2),
		fvgCandle(5, 5.5, 4.5, 5, 3),
		fvgCandle(4, 4.5, 3, 4, 4),
	}
	got, err := fairvaluegaps.Detect(candles, 1, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %#v, want one bearish gap after per-side limit", got)
	}
	if got[0].Direction != fairvaluegaps.DirectionBearish || got[0].Low != 4.5 || got[0].High != 6 {
		t.Fatalf("nearest bearish gap = %#v", got[0])
	}
}

func TestDetectIncludesGapFormedOnLastCandle(t *testing.T) {
	candles := []contracts.Candle{
		fvgCandle(9, 10, 8, 9, 0),
		fvgCandle(11, 13, 11, 12, 1),
		fvgCandle(13, 14, 12, 13, 2),
	}
	got, err := fairvaluegaps.Detect(candles, 2, 10, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Low != 10 || got[0].High != 12 || got[0].FilledPct != 0 {
		t.Fatalf("last-candle gap = %#v", got)
	}
}

func TestDetectCalculatesMidpointWithoutOverflow(t *testing.T) {
	candles := []contracts.Candle{
		{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			Open: 1e308, High: 1e308, Low: 9e307, Close: 1e308},
		{Time: time.Date(2026, 12, 1, 0, 1, 0, 0, time.UTC),
			Open: 1.2e308, High: 1.3e308, Low: 1.1e308, Close: 1.2e308},
		{Time: time.Date(2026, 12, 1, 0, 2, 0, 0, time.UTC),
			Open: 1.65e308, High: 1.7e308, Low: 1.6e308, Close: 1.65e308},
	}
	got, err := fairvaluegaps.Detect(candles, 1e307, 1.3e308, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %#v, want one gap", got)
	}
	if math.Abs(got[0].DistanceATR) > 1e-9 {
		t.Fatalf("midpoint distance = %v ATR, want 0", got[0].DistanceATR)
	}
}

func TestDetectRejectsNonFiniteNormalizedMeasurements(t *testing.T) {
	ordinary := []contracts.Candle{
		fvgCandle(9, 10, 8, 9, 0),
		fvgCandle(11, 13, 11, 12, 1),
		fvgCandle(13, 14, 12, 13, 2),
	}
	if _, err := fairvaluegaps.Detect(ordinary, math.SmallestNonzeroFloat64, 11, 1); err == nil {
		t.Fatal("expected size/ATR overflow to be rejected")
	}

	large := []contracts.Candle{
		{Time: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
			Open: 1e308, High: 1e308, Low: 9e307, Close: 1e308},
		{Time: time.Date(2026, 12, 1, 0, 1, 0, 0, time.UTC),
			Open: 1.2e308, High: 1.3e308, Low: 1.1e308, Close: 1.2e308},
		{Time: time.Date(2026, 12, 1, 0, 2, 0, 0, time.UTC),
			Open: 1.45e308, High: 1.5e308, Low: 1.4e308, Close: 1.45e308},
	}
	if _, err := fairvaluegaps.Detect(large, 1e307, -1e308, 1); err == nil {
		t.Fatal("expected distance/ATR overflow to be rejected")
	}
}


func TestDetectDoesNotMutateInputCandles(t *testing.T) {
	candles := fvgScenario()
	before := append([]contracts.Candle(nil), candles...)

	if _, err := fairvaluegaps.Detect(candles, 1, 100, 3); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(candles, before) {
		t.Fatal("Detect mutated the input candles")
	}
}
