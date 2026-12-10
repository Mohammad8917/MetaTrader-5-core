package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func candle(high, low float64) contracts.Candle {
	mid := (high + low) / 2
	return contracts.Candle{Open: mid, Close: mid, High: high, Low: low}
}

func TestDetectConfirmedHighAndLow(t *testing.T) {
	candles := []contracts.Candle{
		candle(10, 4), candle(11, 3), candle(15, 2), candle(12, 1),
		candle(11, 0), candle(10, 1), candle(11, 2),
	}

	got, err := swings.Detect(candles, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d swings, want 2: %#v", len(got), got)
	}
	if got[0] != (swings.Swing{Index: 2, Price: 15, High: true}) {
		t.Fatalf("first swing = %#v", got[0])
	}
	if got[1] != (swings.Swing{Index: 4, Price: 0, High: false}) {
		t.Fatalf("second swing = %#v", got[1])
	}
}

func TestDetectFlatTopKeepsFirstCandidate(t *testing.T) {
	candles := []contracts.Candle{
		candle(1, 0), candle(3, 0), candle(5, 0), candle(5, 0),
		candle(4, 0), candle(2, 0), candle(1, 0),
	}

	got, err := swings.Detect(candles, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, swing := range got {
		if swing.High && swing.Price == 5 && swing.Index != 2 {
			t.Fatalf("flat top selected index %d, want first index 2", swing.Index)
		}
	}
}

func TestDetectFlatBottomKeepsFirstCandidate(t *testing.T) {
	candles := []contracts.Candle{
		candle(6, 3), candle(5, 2), candle(4, 1), candle(3, 1),
		candle(4, 2), candle(5, 3), candle(6, 4),
	}

	got, err := swings.Detect(candles, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, swing := range got {
		if !swing.High && swing.Price == 1 && swing.Index != 2 {
			t.Fatalf("flat bottom selected index %d, want first index 2", swing.Index)
		}
	}
}

func TestDetectTooFewCandlesReturnsEmpty(t *testing.T) {
	got, err := swings.Detect([]contracts.Candle{candle(2, 1), candle(3, 1)}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %#v, want empty result", got)
	}
}

func TestDetectRejectsInvalidStrength(t *testing.T) {
	for _, strength := range []int{0, -1} {
		if _, err := swings.Detect(nil, strength); err == nil {
			t.Fatalf("strength %d: expected error", strength)
		}
	}
}

func TestDetectRejectsMalformedOHLC(t *testing.T) {
	cases := []contracts.Candle{
		{Open: 2, High: 1, Low: 0, Close: 1},
		{Open: 1, High: 0, Low: 2, Close: 1},
		{Open: 0, High: 3, Low: 1, Close: 2},
		{Open: 2, High: 3, Low: 1, Close: 4},
		{Open: 4, High: 3, Low: 1, Close: 2},
		{Open: 2, High: 3, Low: 1, Close: 0},
		{Open: math.NaN(), High: 3, Low: 1, Close: 2},
		{Open: 2, High: math.Inf(1), Low: 1, Close: 2},
		{Open: 2, High: 3, Low: math.Inf(-1), Close: 2},
	}

	for i, input := range cases {
		if _, err := swings.Detect([]contracts.Candle{input}, 1); err == nil {
			t.Errorf("case %d: expected validation error", i)
		}
	}
}
