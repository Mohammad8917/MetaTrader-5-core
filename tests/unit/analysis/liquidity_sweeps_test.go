package analysis_test

import (
	"math"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/liquidity"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func liquidityCandle(open, high, low, close float64, index int) contracts.Candle {
	return contracts.Candle{
		Time:  time.Date(2026, 9, 25, 0, index*15, 0, 0, time.UTC),
		Open:  open,
		High:  high,
		Low:   low,
		Close: close,
	}
}

func liquiditySourceScenario() []contracts.Candle {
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
		candles[i] = liquidityCandle(row[0], row[1], row[2], row[3], i)
	}
	return candles
}

func TestDetectMatchesSourceLiquiditySweepFixture(t *testing.T) {
	candles := liquiditySourceScenario()
	got, err := liquidity.Detect(candles, 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []liquidity.Sweep{{
		Side: liquidity.SideSell, Level: 94, SwingTime: candles[16].Time,
		Extreme: 93.5, Time: candles[21].Time, CandlesAgo: 5,
	}}
	if len(got) != len(want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if got[0] != want[0] {
		t.Fatalf("got %#v, want %#v", got[0], want[0])
	}
}

func TestDetectFindsBuySideSweep(t *testing.T) {
	candles := []contracts.Candle{
		liquidityCandle(8.8, 9, 8.5, 8.9, 0),
		liquidityCandle(9, 10, 8.7, 9.5, 1),
		liquidityCandle(9, 9.5, 8.6, 9.2, 2),
		liquidityCandle(9.2, 10.5, 8.8, 9.4, 3),
	}
	got, err := liquidity.Detect(candles, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := liquidity.Sweep{
		Side: liquidity.SideBuy, Level: 10, SwingTime: candles[1].Time,
		Extreme: 10.5, Time: candles[3].Time, CandlesAgo: 0,
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestDetectFindsSellSideSweep(t *testing.T) {
	candles := []contracts.Candle{
		liquidityCandle(9, 10, 9, 9.5, 0),
		liquidityCandle(9, 10, 8, 9, 1),
		liquidityCandle(9, 9.5, 8.5, 9, 2),
		liquidityCandle(8.5, 9, 7.5, 8.5, 3),
	}
	got, err := liquidity.Detect(candles, 1)
	if err != nil {
		t.Fatal(err)
	}
	want := liquidity.Sweep{
		Side: liquidity.SideSell, Level: 8, SwingTime: candles[1].Time,
		Extreme: 7.5, Time: candles[3].Time, CandlesAgo: 0,
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func TestDetectBreakBeforeWickDoesNotCountAsSweep(t *testing.T) {
	candles := []contracts.Candle{
		liquidityCandle(8.8, 9, 8.5, 8.9, 0),
		liquidityCandle(9, 10, 8.7, 9.5, 1),
		liquidityCandle(9, 9.5, 8.6, 9.2, 2),
		liquidityCandle(9.8, 10.5, 9.5, 10.2, 3),
		liquidityCandle(10, 11, 9.8, 10.5, 4),
	}
	got, err := liquidity.Detect(candles, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("a close beyond the swing must break it, not sweep it: %#v", got)
	}
}

func TestDetectUsesFirstSweepForEachSwing(t *testing.T) {
	candles := []contracts.Candle{
		liquidityCandle(8.8, 9, 8.5, 8.9, 0),
		liquidityCandle(9, 10, 8.7, 9.5, 1),
		liquidityCandle(9, 9.5, 8.6, 9.2, 2),
		liquidityCandle(9.2, 10.5, 8.8, 9.4, 3),
		liquidityCandle(9.2, 10.8, 8.8, 9.5, 4),
	}
	got, err := liquidity.Detect(candles, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Time != candles[3].Time || got[0].Extreme != 10.5 {
		t.Fatalf("expected first sweep only, got %#v", got)
	}
}

func TestDetectReturnsNewestThreeSweepsFirst(t *testing.T) {
	highs := []float64{9.5, 10, 9.5, 10.5, 11, 9.5, 11.5, 12, 9.5, 12.5, 13, 9.5, 13.5, 14, 9.5, 14.5}
	candles := make([]contracts.Candle, len(highs))
	for i, high := range highs {
		candles[i] = liquidityCandle(9, high, 8.5, 9.4, i)
	}
	got, err := liquidity.Detect(candles, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d sweeps, want source limit of three: %#v", len(got), got)
	}
	wantIndices := []int{15, 12, 9}
	wantLevels := []float64{14, 13, 12}
	for i := range wantIndices {
		if got[i].Time != candles[wantIndices[i]].Time ||
			got[i].Level != wantLevels[i] ||
			got[i].CandlesAgo != 15-wantIndices[i] {
			t.Errorf("sweep %d = %#v, want candle %d / level %v", i, got[i], wantIndices[i], wantLevels[i])
		}
	}
}

func TestDetectRejectsInvalidStrengthAndCandles(t *testing.T) {
	valid := liquiditySourceScenario()
	if _, err := liquidity.Detect(valid, 0); err == nil {
		t.Fatal("expected invalid strength error")
	}
	bad := append([]contracts.Candle(nil), valid...)
	bad[0].High = math.NaN()
	if _, err := liquidity.Detect(bad, 3); err == nil {
		t.Fatal("expected malformed OHLC error")
	}
	bad = append([]contracts.Candle(nil), valid...)
	bad[0].Time = time.Time{}
	if _, err := liquidity.Detect(bad, 3); err == nil {
		t.Fatal("expected zero timestamp error")
	}
	bad = append([]contracts.Candle(nil), valid...)
	bad[1].Time = bad[0].Time
	if _, err := liquidity.Detect(bad, 3); err == nil {
		t.Fatal("expected unordered timestamp error")
	}
}

func TestDetectReturnsEmptyWhenNoConfirmedSwings(t *testing.T) {
	got, err := liquidity.Detect([]contracts.Candle{
		liquidityCandle(1, 2, 0, 1, 0),
		liquidityCandle(1, 2, 0, 1, 1),
	}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %#v, want empty result", got)
	}
}
