package analysis_test

import (
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5/internal/analysis/structure"
	"github.com/Mohammad8917/MetaTrader-5/internal/contracts"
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
		structureCandle(6, 8, 5, 7, 2),
		structureCandle(7, 9, 6, 8, 3),
		structureCandle(8, 10, 7, 9, 4),
		structureCandle(9, 10, 7.5, 8, 5), // wick touches above the candidate high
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
		structureCandle(5, 8, 4, 7, 1),
		structureCandle(7, 7.5, 3, 4, 2),
		structureCandle(4, 6, 2, 3, 3),
		structureCandle(3, 5, 1, 2, 4),
		structureCandle(2, 4, 1.5, 3, 5),
		structureCandle(3, 6, 2, 5, 6),
		structureCandle(5, 9, 4, 8.5, 7), // close breaks confirmed high at index 1
		structureCandle(8.5, 10, 7, 9.5, 8),
		structureCandle(9.5, 11, 8, 10.5, 9),
		structureCandle(10.5, 12, 9, 11.5, 10),
		structureCandle(11.5, 13, 10, 12.5, 11),
	}
	got, err := structure.DetectBreaks(candles, 2)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(got); i++ {
		if got[i].BreakIndex == got[i-1].BreakIndex && got[i].SwingIndex == got[i-1].SwingIndex {
			t.Fatalf("same swing emitted repeatedly: %#v", got)
		}
	}
	for _, item := range got {
		if item.Kind == structure.BreakBOS {
			return
		}
	}
	t.Fatalf("expected a continuation break (BOS), got %#v", got)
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
