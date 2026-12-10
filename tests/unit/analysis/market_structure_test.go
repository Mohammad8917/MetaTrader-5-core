package analysis_test

import (
	"math"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/structure"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func structureCandle(open, high, low, close float64, index int) contracts.Candle {
	return contracts.Candle{
		Time:  time.Date(2026, 12, 1, 0, index, 0, 0, time.UTC),
		Open:  open,
		High:  high,
		Low:   low,
		Close: close,
	}
}

func structureScenario() []contracts.Candle {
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
		candles[i] = structureCandle(row[0], row[1], row[2], row[3], i)
	}
	return candles
}

func TestDetectBreaksClassifiesFirstBreakAndCHoCH(t *testing.T) {
	got, err := structure.DetectBreaks(structureScenario(), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []structure.Break{
		{Kind: structure.BreakCHoCH, Direction: structure.DirectionUp, Level: 102,
			SwingIndex: 12, BreakIndex: 23, CandlesAgo: 3},
		{Kind: structure.BreakFirst, Direction: structure.DirectionDown, Level: 97,
			SwingIndex: 8, BreakIndex: 14, CandlesAgo: 12},
	}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	// The source returns newest first. This package deliberately returns
	// chronological order so downstream consumers can process transitions.
	for i := range want {
		if got[len(got)-1-i] != want[i] {
			t.Errorf("break %d = %#v, want %#v", i, got[len(got)-1-i], want[i])
		}
	}
}

func TestDetectBreaksUsesCloseNotWick(t *testing.T) {
	candles := []contracts.Candle{
		structureCandle(5, 6, 4, 5, 0),
		structureCandle(5, 7, 4, 6, 1),
		structureCandle(6, 8, 5, 7, 2), // pivot high
		structureCandle(7, 7, 4, 5, 3),
		structureCandle(5, 7.5, 4, 5, 4),  // confirms pivot high
		structureCandle(5, 10, 4.5, 8, 5), // wick above 8, close exactly at 8
		structureCandle(8, 9, 6, 8, 6),
	}
	got, err := structure.DetectBreaks(candles, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("wick-only penetration generated break(s): %#v", got)
	}
}

func TestDetectBreaksOnlyConsumesSwingOnceAndFindsBOS(t *testing.T) {
	candles := []contracts.Candle{
		structureCandle(5, 6, 4, 5, 0),
		structureCandle(5, 7, 4, 6, 1),
		structureCandle(6, 8, 5, 7, 2), // first pivot high
		structureCandle(7, 7.5, 4, 5, 3),
		structureCandle(5, 6, 3, 4, 4),   // confirms first pivot
		structureCandle(4, 10, 4, 9, 5),  // first break
		structureCandle(9, 11, 8, 10, 6), // second pivot high
		structureCandle(10, 10, 7, 8, 7),
		structureCandle(8, 9, 6, 7, 8),     // confirms second pivot
		structureCandle(7, 12, 7, 11.5, 9), // second break: BOS
		structureCandle(11.5, 11.8, 9, 10, 10),
	}
	got, err := structure.DetectBreaks(candles, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %#v, want exactly two breaks", got)
	}
	if got[0].Kind != structure.BreakFirst || got[1].Kind != structure.BreakBOS {
		t.Fatalf("break sequence = %#v, want first break followed by BOS", got)
	}
	if got[0].SwingIndex != 2 || got[0].BreakIndex != 5 ||
		got[1].SwingIndex != 6 || got[1].BreakIndex != 9 {
		t.Fatalf("unexpected swing/break indices: %#v", got)
	}
}

func TestDetectBreaksEmptyAndInsufficientInput(t *testing.T) {
	for _, candles := range [][]contracts.Candle{nil, {structureCandle(2, 3, 1, 2, 0)}} {
		got, err := structure.DetectBreaks(candles, 3)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("got %#v, want empty", got)
		}
	}
}

func TestDetectBreaksRejectsInvalidStrengthAndOHLC(t *testing.T) {
	if _, err := structure.DetectBreaks(nil, 0); err == nil {
		t.Fatal("expected invalid strength error")
	}
	bad := structureCandle(2, 1, 0, 1, 0)
	if _, err := structure.DetectBreaks([]contracts.Candle{bad}, 1); err == nil {
		t.Fatal("expected malformed OHLC error")
	}
}

func TestRecentRangeUsesLatestTwentyCandles(t *testing.T) {
	candles := make([]contracts.Candle, 25)
	for i := range candles {
		candles[i] = structureCandle(95+float64(i), 100+float64(i), 90+float64(i), 95+float64(i), i)
	}
	got, err := structure.RecentRange(candles, 2)
	if err != nil {
		t.Fatal(err)
	}
	if got.Candles != 20 || got.High != 124 || got.Low != 95 || got.WidthATR != 14.5 {
		t.Fatalf("recent range = %#v, want 20 candles high 124 low 95 width 14.5 ATR", got)
	}
	if candles[0].High != 100 || candles[0].Low != 90 {
		t.Fatal("RecentRange mutated its input candles")
	}
}

func TestRecentRangeHandlesShortHistoryAndUnknownATR(t *testing.T) {
	candles := []contracts.Candle{
		structureCandle(5, 8, 4, 6, 0),
		structureCandle(6, 12, 5, 10, 1),
		structureCandle(10, 11, 3, 4, 2),
	}
	got, err := structure.RecentRange(candles, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got.Candles != 3 || got.High != 12 || got.Low != 3 || !math.IsNaN(got.WidthATR) {
		t.Fatalf("short recent range = %#v", got)
	}
}

func TestRecentRangeRejectsEmptyInvalidAndOverflowingCandles(t *testing.T) {
	if _, err := structure.RecentRange(nil, 1); err == nil {
		t.Fatal("empty candle history must be rejected")
	}
	invalid := []contracts.Candle{structureCandle(5, 4, 6, 5, 0)}
	if _, err := structure.RecentRange(invalid, 1); err == nil {
		t.Fatal("high below low must be rejected")
	}
	invalidLater := []contracts.Candle{
		structureCandle(5, 6, 4, 5, 0),
		{High: math.NaN(), Low: 1},
	}
	if _, err := structure.RecentRange(invalidLater, 1); err == nil {
		t.Fatal("invalid candle inside recent window must be rejected")
	}
	overflow := []contracts.Candle{{High: math.MaxFloat64, Low: -math.MaxFloat64}}
	if _, err := structure.RecentRange(overflow, 1); err == nil {
		t.Fatal("overflowing recent range must be rejected")
	}
	widthOverflow := []contracts.Candle{{High: math.MaxFloat64 / 2, Low: -math.MaxFloat64 / 2}}
	if _, err := structure.RecentRange(widthOverflow, math.SmallestNonzeroFloat64); err == nil {
		t.Fatal("overflowing ATR width must be rejected")
	}
}
