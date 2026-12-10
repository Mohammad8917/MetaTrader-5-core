package analysis_test

import (
	"math"
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/levels"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
)

func TestDetectMatchesSourceSupportResistanceFixture(t *testing.T) {
	points := []swings.Swing{
		{Index: 10, Price: 100, High: false},
		{Index: 30, Price: 100.2, High: false},
		{Index: 20, Price: 110, High: true},
		{Index: 40, Price: 109.8, High: true},
		{Index: 45, Price: 104, High: true},
		{Index: 5, Price: 90, High: false},
		{Index: 25, Price: 120, High: true},
		{Index: 35, Price: 99.9, High: false},
	}
	got, err := levels.Detect(points, 1, 105, 50, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("got %d zones, want four: %#v", len(got), got)
	}
	if got[0].Kind != levels.KindSupport || got[0].Price != 104 {
		t.Fatalf("nearest level = %#v, want support at 104", got[0])
	}

	var support, resistance *levels.Zone
	for i := range got {
		if got[i].Touches >= 2 && got[i].Kind == levels.KindSupport {
			support = &got[i]
		}
		if got[i].Touches >= 2 && got[i].Kind == levels.KindResistance {
			resistance = &got[i]
		}
	}
	if support == nil || support.Touches != 3 || math.Abs(support.Price-100.0333333333) > 1e-6 ||
		support.Low != 99.9 || support.High != 100.2 || support.LastTouch != 15 ||
		math.Abs(support.DistanceATR-(-4.9666666667)) > 1e-6 {
		t.Fatalf("support cluster = %#v", support)
	}
	if resistance == nil || resistance.Touches != 2 {
		t.Fatalf("resistance cluster = %#v", resistance)
	}
	if got[3].Kind != levels.KindResistance || got[3].Price != 120 {
		t.Fatalf("last selected level = %#v, want resistance at 120", got[3])
	}
}

func TestDetectCapsEachSideAfterStrongAndWeakSelection(t *testing.T) {
	points := []swings.Swing{
		{Index: 1, Price: 90},
		{Index: 2, Price: 90.1},
		{Index: 3, Price: 95},
		{Index: 4, Price: 105, High: true},
		{Index: 5, Price: 105.1, High: true},
		{Index: 6, Price: 110, High: true},
	}
	got, err := levels.Detect(points, 1, 100, 10, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %#v, want one support and one resistance", got)
	}
	if got[0].Kind != levels.KindSupport || got[0].Price != 95 || got[0].Touches != 1 ||
		got[1].Kind != levels.KindResistance || got[1].Price != 105.05 || got[1].Touches != 2 {
		t.Fatalf("nearest selected levels after the per-side cap = %#v", got)
	}
}

func TestDetectUsesOnlyTwoWeakLevelsWhenNoStrongClusterExists(t *testing.T) {
	points := []swings.Swing{
		{Index: 1, Price: 90},
		{Index: 2, Price: 92},
		{Index: 3, Price: 94},
		{Index: 4, Price: 106, High: true},
		{Index: 5, Price: 108, High: true},
		{Index: 6, Price: 110, High: true},
	}
	got, err := levels.Detect(points, 1, 100, 10, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 4 {
		t.Fatalf("got %#v, want two weak levels per side", got)
	}
	for _, zone := range got {
		if zone.Touches != 1 {
			t.Fatalf("expected weak single-touch levels only, got %#v", zone)
		}
	}
}

func TestDetectReturnsEmptyForNoSwingPoints(t *testing.T) {
	got, err := levels.Detect(nil, 1, 100, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %#v, want empty result", got)
	}
}

func TestLevelsRejectsInvalidInputs(t *testing.T) {
	valid := []swings.Swing{{Index: 1, Price: 100, High: true}}
	cases := []struct {
		name      string
		points    []swings.Swing
		atr       float64
		price     float64
		lastIndex int
		perSide   int
	}{
		{"zero ATR", valid, 0, 100, 2, 1},
		{"infinite ATR", valid, math.Inf(1), 100, 2, 1},
		{"NaN price", valid, 1, math.NaN(), 2, 1},
		{"negative last index", valid, 1, 100, -1, 1},
		{"zero per-side limit", valid, 1, 100, 2, 0},
		{"negative swing index", []swings.Swing{{Index: -1, Price: 100}}, 1, 100, 2, 1},
		{"swing after last candle", valid, 1, 100, 0, 1},
		{"non-finite swing price", []swings.Swing{{Index: 1, Price: math.NaN()}}, 1, 100, 2, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := levels.Detect(tc.points, tc.atr, tc.price, tc.lastIndex, tc.perSide); err == nil {
				t.Fatal("expected invalid input error")
			}
		})
	}
}

func TestDetectDoesNotMutateInputSwings(t *testing.T) {
	points := []swings.Swing{
		{Index: 3, Price: 110, High: true},
		{Index: 1, Price: 90},
	}
	original := append([]swings.Swing(nil), points...)
	if _, err := levels.Detect(points, 1, 100, 4, 2); err != nil {
		t.Fatal(err)
	}
	for i := range points {
		if points[i] != original[i] {
			t.Fatalf("input swing %d mutated: got %#v, want %#v", i, points[i], original[i])
		}
	}
}

func TestDetectRejectsOverflowedClusterPriceSum(t *testing.T) {
	points := []swings.Swing{
		{Index: 1, Price: 9e307},
		{Index: 2, Price: 9.5e307},
	}
	if _, err := levels.Detect(points, 1e308, 1e307, 3, 2); err == nil {
		t.Fatal("expected overflowed cluster sum to be rejected")
	}
}

func TestRoundLevelsMatchesSourcePsychologicalLevels(t *testing.T) {
	got, err := levels.RoundLevels(84200)
	if err != nil {
		t.Fatal(err)
	}
	want := []float64{84000, 84500, 85000}
	if len(got) != len(want) {
		t.Fatalf("round levels = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("round level %d = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestRoundLevelsHandlesNonPositiveAndRejectsNonFinitePrices(t *testing.T) {
	for _, price := range []float64{0, -1} {
		got, err := levels.RoundLevels(price)
		if err != nil || len(got) != 0 {
			t.Errorf("RoundLevels(%v) = %v, %v; want empty, nil", price, got, err)
		}
	}
	for _, price := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), math.SmallestNonzeroFloat64} {
		if got, err := levels.RoundLevels(price); err == nil || got != nil {
			t.Errorf("RoundLevels(%v) = %v, %v; want error", price, got, err)
		}
	}
}

func TestRoundLevelsRemainsFiniteAtLargePrices(t *testing.T) {
	got, err := levels.RoundLevels(math.MaxFloat64)
	if err != nil || len(got) == 0 {
		t.Fatalf("RoundLevels(MaxFloat64) = %v, %v", got, err)
	}
	for _, level := range got {
		if math.IsNaN(level) || math.IsInf(level, 0) {
			t.Fatalf("non-finite round level: %v", level)
		}
	}
}


func TestDetectRejectsOverflowedATRDistance(t *testing.T) {
	points := []swings.Swing{{Index: 1, Price: 100}}
	if _, err := levels.Detect(points, math.SmallestNonzeroFloat64, 101, 2, 1); err == nil {
		t.Fatal("expected non-finite ATR distance to be rejected")
	}
}
