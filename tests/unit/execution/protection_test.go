package execution_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/execution/protection"
)

func TestProtectiveAndAwayRoundingMatchSourceFixtures(t *testing.T) {
	cases := []struct {
		name string
		got  float64
		want float64
	}{
		{"buy protective up", protection.RoundProtective(protection.SideBuy, 100.101, 0.01), 100.11},
		{"sell protective down", protection.RoundProtective(protection.SideSell, 100.109, 0.01), 100.1},
		{"already on grid", protection.RoundProtective(protection.SideBuy, 100.1, 0.01), 100.1},
		{"coarse tick", protection.RoundProtective(protection.SideBuy, 100.01, 0.25), 100.25},
		{"buy away down", protection.RoundAway(protection.SideBuy, 100.24, 0.25), 100},
		{"sell away up", protection.RoundAway(protection.SideSell, 100.01, 0.25), 100.25},
		{"zero tick protective", protection.RoundProtective(protection.SideBuy, 1.2345, 0), 1.2345},
		{"zero tick away", protection.RoundAway(protection.SideSell, 1.2345, 0), 1.2345},
		{"whole-price tick protective", protection.RoundProtective(protection.SideBuy, 100.1, 1), 101},
		{"whole-price tick away", protection.RoundAway(protection.SideBuy, 100.1, 1), 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.got != tc.want {
				t.Fatalf("got %v, want %v", tc.got, tc.want)
			}
		})
	}
}

func TestBreakevenAndTrailingLevelsMatchSourceFixtures(t *testing.T) {
	if got := protection.BreakevenLevel(protection.SideBuy, 100, 0.1, 1.5, 0.01, 0.01); got != 100.16 {
		t.Fatalf("buy breakeven = %v, want 100.16", got)
	}
	if got := protection.BreakevenLevel(protection.SideSell, 100, 0.1, 1.5, 0.01, 0.01); got != 99.84 {
		t.Fatalf("sell breakeven = %v, want 99.84", got)
	}
	if got := protection.TrailingLevel(protection.SideBuy, 102, 0.5, 1.5, 0.01); got != 101.25 {
		t.Fatalf("buy trailing stop = %v, want 101.25", got)
	}
	if got := protection.TrailingLevel(protection.SideSell, 98, 0.5, 1.5, 0.01); got != 98.75 {
		t.Fatalf("sell trailing stop = %v, want 98.75", got)
	}
}

func TestFavorableMovementAndStopPredicates(t *testing.T) {
	if got := protection.Favorable(protection.SideBuy, 100, 103, 1.5); got != 2 {
		t.Fatalf("buy favorable ATR = %v, want 2", got)
	}
	if got := protection.Favorable(protection.SideSell, 100, 97, 1.5); got != 2 {
		t.Fatalf("sell favorable ATR = %v, want 2", got)
	}
	if got := protection.Favorable(protection.SideSell, 100, 103, 1.5); got != 0 {
		t.Fatalf("unfavorable move = %v, want 0", got)
	}
	for _, input := range [][3]float64{
		{100, 103, 0}, {100, 0, 1}, {0, 103, 1},
		{math.NaN(), 103, 1}, {100, math.Inf(1), 1},
	} {
		if got := protection.Favorable(protection.SideBuy, input[0], input[1], input[2]); got != 0 {
			t.Errorf("invalid favorable inputs %v produced %v", input, got)
		}
	}

	if !protection.Tighter(protection.SideBuy, 99, 98, 0.01) ||
		protection.Tighter(protection.SideBuy, 98.005, 98, 0.01) ||
		!protection.Tighter(protection.SideSell, 101, 102, 0.01) ||
		protection.Tighter(protection.SideSell, 103, 102, 0.01) ||
		!protection.Tighter(protection.SideBuy, 99, 0, 0.01) {
		t.Fatal("protective tightening predicate differs from source behavior")
	}
	if !protection.OnLosingSide(protection.SideBuy, 99, 100, 0) ||
		protection.OnLosingSide(protection.SideBuy, 100, 100, 0) ||
		protection.OnLosingSide(protection.SideBuy, 99.5, 100, 1) ||
		!protection.OnLosingSide(protection.SideSell, 101, 100, 0) {
		t.Fatal("stop losing-side predicate differs from source behavior")
	}
}

func TestExecutableAndBestExitPricesMatchSourceFixtures(t *testing.T) {
	quote := protection.MarketQuote{Close: 100, Low: 99, High: 101, Ask: 100.2, Spread: 0.2}
	if got := protection.ExitPrice(protection.SideBuy, quote); got != 100 {
		t.Fatalf("buy exit = %v, want bid close 100", got)
	}
	if got := protection.ExitPrice(protection.SideSell, quote); got != 100.2 {
		t.Fatalf("sell exit = %v, want ask 100.2", got)
	}
	if got := protection.BestExit(protection.SideSell, quote); got != 99.2 {
		t.Fatalf("sell best exit = %v, want low plus spread 99.2", got)
	}
	if got := protection.BestExit(protection.SideBuy, quote); got != 101 {
		t.Fatalf("buy best exit = %v, want high 101", got)
	}
	if got := protection.ExitPrice(protection.SideSell, protection.MarketQuote{Close: 100}); got != 100 {
		t.Fatalf("sell fallback exit = %v, want close 100", got)
	}
	fallback := protection.MarketQuote{Close: 100, Low: 99, Ask: math.Inf(1), Spread: 0.2}
	if got := protection.ExitPrice(protection.SideSell, fallback); got != 100.2 {
		t.Fatalf("invalid ask fallback = %v, want 100.2", got)
	}
	if got := protection.BestExit(protection.SideSell, protection.MarketQuote{Low: 99, Spread: math.NaN()}); got != 99 {
		t.Fatalf("invalid spread fallback = %v, want 99", got)
	}
}

func TestProtectionRejectsUnknownSide(t *testing.T) {
	unknown := protection.Side("SIDEWAYS")
	if !math.IsNaN(protection.RoundProtective(unknown, 100, 0.01)) ||
		!math.IsNaN(protection.RoundAway(unknown, 100, 0.01)) ||
		protection.Tighter(unknown, 101, 100, 0.01) ||
		protection.OnLosingSide(unknown, 99, 100, 0) {
		t.Fatal("unknown side must not be interpreted as BUY or SELL")
	}
	if !math.IsNaN(protection.BreakevenLevel(unknown, 100, 0.1, 1, 0, 0.01)) ||
		!math.IsNaN(protection.TrailingLevel(unknown, 100, 0.5, 1, 0.01)) ||
		protection.Favorable(unknown, 100, 103, 1) != 0 {
		t.Fatal("protection calculations must reject an unknown side")
	}
	quote := protection.MarketQuote{Close: 100, High: 101, Low: 99, Ask: 100.2}
	if !math.IsNaN(protection.ExitPrice(unknown, quote)) ||
		!math.IsNaN(protection.BestExit(unknown, quote)) {
		t.Fatal("quote calculations must reject an unknown side")
	}
}
