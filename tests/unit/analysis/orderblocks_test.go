package analysis_test

import (
	"math"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/orderblocks"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/structure"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func obCandle(open, high, low, close float64, index int) contracts.Candle {
	return contracts.Candle{
		Time:  time.Date(2026, 9, 25, 0, index*15, 0, 0, time.UTC),
		Open:  open,
		High:  high,
		Low:   low,
		Close: close,
	}
}

func obScenario() []contracts.Candle {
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
		candles[i] = obCandle(row[0], row[1], row[2], row[3], i)
	}
	return candles
}

func sourceBreaks(t *testing.T, candles []contracts.Candle) []structure.Break {
	t.Helper()
	breaks, err := structure.DetectBreaks(candles, 3)
	if err != nil {
		t.Fatal(err)
	}
	return breaks
}

func TestDetectMatchesSourceOrderBlockFixture(t *testing.T) {
	candles := obScenario()
	got, err := orderblocks.Detect(candles, sourceBreaks(t, candles), 1, 100, 2)
	if err != nil {
		t.Fatal(err)
	}
	want := []orderblocks.Block{{
		Direction: orderblocks.DirectionBullish, Low: 95, High: 98,
		Time: candles[20].Time, CandlesAgo: 6, BreakTime: candles[23].Time,
		DistanceATR: -3.5,
	}}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	for i := range want {
		actual, expected := got[i], want[i]
		if actual.Direction != expected.Direction || actual.Low != expected.Low ||
			actual.High != expected.High || !actual.Time.Equal(expected.Time) ||
			actual.CandlesAgo != expected.CandlesAgo ||
			!actual.BreakTime.Equal(expected.BreakTime) ||
			math.Abs(actual.DistanceATR-expected.DistanceATR) > 1e-9 ||
			actual.Mitigated != expected.Mitigated {
			t.Errorf("block %d = %#v, want %#v", i, actual, expected)
		}
	}
}

func TestDetectTracksMitigationButExcludesInvalidatedBlock(t *testing.T) {
	candles := obScenario()
	last := candles[len(candles)-1]
	candles = append(candles, contracts.Candle{
		Time: last.Time.Add(15 * time.Minute), Open: 100, High: 100.2, Low: 94, Close: 99,
	})
	got, err := orderblocks.Detect(candles, sourceBreaks(t, candles[:len(candles)-1]), 1, 99, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || !got[0].Mitigated {
		t.Fatalf("expected one mitigated, valid block; got %#v", got)
	}

	candles[len(candles)-1].Low = 94
	candles[len(candles)-1].Close = 94.5
	got, err = orderblocks.Detect(candles, sourceBreaks(t, candles[:len(candles)-1]), 1, 94.5, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("invalidated block must be excluded, got %#v", got)
	}
}

func TestDetectFindsBearishOrderBlockAndWickDoesNotInvalidate(t *testing.T) {
	candles := []contracts.Candle{
		obCandle(9, 10, 8, 9.5, 0),
		obCandle(10, 12, 9, 11, 1),
		obCandle(8, 9, 7, 7.5, 2),
		obCandle(7.5, 10.5, 7, 8, 3),
	}
	breaks := []structure.Break{{
		Kind: structure.BreakFirst, Direction: structure.DirectionDown,
		Level: 8, SwingIndex: 0, BreakIndex: 2, CandlesAgo: 1,
	}}
	got, err := orderblocks.Detect(candles, breaks, 2, 9, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %#v, want one bearish block", got)
	}
	want := orderblocks.Block{
		Direction: orderblocks.DirectionBearish, Low: 9, High: 12,
		Time: candles[1].Time, CandlesAgo: 2, BreakTime: candles[2].Time,
		Mitigated: true, DistanceATR: 0.75,
	}
	if got[0] != want {
		t.Fatalf("got %#v, want %#v", got[0], want)
	}
}

func TestDetectReturnsEmptyWhenNoOpposingCandleExists(t *testing.T) {
	candles := []contracts.Candle{
		obCandle(9, 10, 8, 9.5, 0),
		obCandle(10, 11, 9, 10.5, 1),
		obCandle(10.5, 12, 10, 11.5, 2),
	}
	breaks := []structure.Break{{
		Kind: structure.BreakFirst, Direction: structure.DirectionUp,
		Level: 10, SwingIndex: 0, BreakIndex: 2, CandlesAgo: 0,
	}}
	got, err := orderblocks.Detect(candles, breaks, 1, 11, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %#v, want no block", got)
	}
}

func TestDetectEmptyBreaks(t *testing.T) {
	got, err := orderblocks.Detect(obScenario(), nil, 1, 100, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %#v, want empty result", got)
	}
}

func TestDetectRejectsInvalidNumericAndLimitInputs(t *testing.T) {
	candles := obScenario()
	breaks := sourceBreaks(t, candles)
	for _, atr := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := orderblocks.Detect(candles, breaks, atr, 100, 2); err == nil {
			t.Errorf("ATR %v: expected error", atr)
		}
	}
	for _, price := range []float64{math.NaN(), math.Inf(-1)} {
		if _, err := orderblocks.Detect(candles, breaks, 1, price, 2); err == nil {
			t.Errorf("price %v: expected error", price)
		}
	}
	if _, err := orderblocks.Detect(candles, breaks, 1, 100, 0); err == nil {
		t.Fatal("expected invalid limit error")
	}
}

func TestDetectRejectsMalformedCandlesAndTimestamps(t *testing.T) {
	candles := obScenario()
	breaks := sourceBreaks(t, candles)
	bad := append([]contracts.Candle(nil), candles...)
	bad[0].High = math.NaN()
	if _, err := orderblocks.Detect(bad, breaks, 1, 100, 2); err == nil {
		t.Fatal("expected malformed OHLC error")
	}
	bad = append([]contracts.Candle(nil), candles...)
	bad[0].Time = time.Time{}
	if _, err := orderblocks.Detect(bad, breaks, 1, 100, 2); err == nil {
		t.Fatal("expected zero timestamp error")
	}
	bad = append([]contracts.Candle(nil), candles...)
	bad[1].Time = bad[0].Time
	if _, err := orderblocks.Detect(bad, breaks, 1, 100, 2); err == nil {
		t.Fatal("expected unordered timestamp error")
	}
}

func TestDetectRejectsInvalidBreaks(t *testing.T) {
	candles := obScenario()
	valid := sourceBreaks(t, candles)
	cases := []structure.Break{
		{Kind: structure.BreakFirst, Direction: structure.DirectionUp, Level: 10, SwingIndex: -1, BreakIndex: 1},
		{Kind: structure.BreakFirst, Direction: structure.DirectionUp, Level: 10, SwingIndex: 1, BreakIndex: len(candles)},
		{Kind: structure.BreakFirst, Direction: structure.DirectionUp, Level: math.NaN(), SwingIndex: 0, BreakIndex: 1},
		{Kind: structure.BreakFirst, Direction: structure.Direction("sideways"), Level: 10, SwingIndex: 0, BreakIndex: 1},
		{Kind: structure.BreakFirst, Direction: structure.DirectionUp, Level: 999, SwingIndex: 3, BreakIndex: 23},
	}
	for i, event := range cases {
		if _, err := orderblocks.Detect(candles, []structure.Break{event}, 1, 100, 2); err == nil {
			t.Errorf("case %d: expected invalid break error", i)
		}
	}
	if len(valid) > 1 {
		reversed := []structure.Break{valid[1], valid[0]}
		if _, err := orderblocks.Detect(candles, reversed, 1, 100, 2); err == nil {
			t.Fatal("expected non-chronological breaks error")
		}
	}
}

func TestDetectSortsMultipleBlocksByDistance(t *testing.T) {
	candles := []contracts.Candle{
		obCandle(9, 10, 8, 9.5, 0),
		obCandle(9.5, 9.8, 7.5, 9, 1),
		obCandle(10, 11, 9, 10.5, 2),
		obCandle(11, 11.5, 10, 11.2, 3),
		obCandle(11.5, 12, 10, 11.8, 4),
		obCandle(11.5, 11.8, 9.5, 10, 5),
		obCandle(12.5, 13, 11, 12.8, 6),
	}
	breaks := []structure.Break{
		{Kind: structure.BreakFirst, Direction: structure.DirectionUp, Level: 10, SwingIndex: 0, BreakIndex: 2},
		{Kind: structure.BreakBOS, Direction: structure.DirectionUp, Level: 12, SwingIndex: 4, BreakIndex: 6},
	}
	got, err := orderblocks.Detect(candles, breaks, 1, 9.8, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %#v, want two blocks", got)
	}
	if got[0].Time != candles[5].Time || got[1].Time != candles[1].Time {
		t.Fatalf("blocks are not nearest-first: %#v", got)
	}
}

func TestDetectRejectsNonFiniteBlockDistance(t *testing.T) {
	candles := []contracts.Candle{
		obCandle(5, 10, 0, 8, 0),
		{Time: time.Date(2026, 9, 25, 0, 15, 0, 0, time.UTC),
			Open: 0, High: 1e308, Low: -1e308, Close: -1e308},
		obCandle(10, 11, 1, 10.5, 2),
	}
	breaks := []structure.Break{{
		Kind: structure.BreakFirst, Direction: structure.DirectionUp,
		Level: 10, SwingIndex: 0, BreakIndex: 2,
	}}
	if _, err := orderblocks.Detect(candles, breaks, 1, 0, 1); err == nil {
		t.Fatal("expected non-finite block distance to be rejected")
	}
}

func TestDetectRejectsInconsistentDownBreak(t *testing.T) {
	candles := obScenario()
	event := structure.Break{
		Kind: structure.BreakFirst, Direction: structure.DirectionDown,
		Level: 1, SwingIndex: 8, BreakIndex: 14,
	}
	if _, err := orderblocks.Detect(candles, []structure.Break{event}, 1, 100, 1); err == nil {
		t.Fatal("expected inconsistent down-break level to be rejected")
	}
}

func TestDetectAppliesBullishPerSideLimit(t *testing.T) {
	candles := []contracts.Candle{
		obCandle(9, 10, 8, 9.5, 0),
		obCandle(9.5, 9.8, 7.5, 9, 1),
		obCandle(10, 11, 9, 10.5, 2),
		obCandle(11, 11.5, 10, 11.2, 3),
		obCandle(11.5, 12, 10, 11.8, 4),
		obCandle(11.5, 11.8, 9.5, 10, 5),
		obCandle(12.5, 13, 11, 12.8, 6),
	}
	breaks := []structure.Break{
		{Kind: structure.BreakFirst, Direction: structure.DirectionUp, Level: 10, SwingIndex: 0, BreakIndex: 2},
		{Kind: structure.BreakBOS, Direction: structure.DirectionUp, Level: 12, SwingIndex: 4, BreakIndex: 6},
	}
	got, err := orderblocks.Detect(candles, breaks, 1, 9.8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Time != candles[5].Time {
		t.Fatalf("per-side bullish limit result = %#v", got)
	}
}

func TestDetectAppliesBearishPerSideLimit(t *testing.T) {
	candles := []contracts.Candle{
		obCandle(9, 10, 8, 9.5, 0),
		obCandle(10, 12, 9, 11, 1),
		obCandle(8, 9, 7, 7.5, 2),
		obCandle(7.5, 9, 7.5, 8, 3),
		obCandle(8, 9, 7, 8.5, 4),
		obCandle(9, 11, 7.5, 10, 5),
		obCandle(6.8, 8, 6, 6.5, 6),
	}
	breaks := []structure.Break{
		{Kind: structure.BreakFirst, Direction: structure.DirectionDown, Level: 8, SwingIndex: 0, BreakIndex: 2},
		{Kind: structure.BreakBOS, Direction: structure.DirectionDown, Level: 7, SwingIndex: 4, BreakIndex: 6},
	}
	got, err := orderblocks.Detect(candles, breaks, 1, 8, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Direction != orderblocks.DirectionBearish ||
		got[0].Time != candles[5].Time {
		t.Fatalf("per-side bearish limit result = %#v", got)
	}
}
