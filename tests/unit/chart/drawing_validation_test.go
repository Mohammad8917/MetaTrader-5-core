package chart_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/chart/drawings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/chart/validation"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func drawingContext() validation.DrawingContext {
	current := contracts.Candle{Time: time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), Open: 99, High: 101, Low: 98, Close: 100}
	higher := contracts.Candle{Time: time.Date(2026, 12, 1, 11, 0, 0, 0, time.UTC), Open: 199, High: 201, Low: 198, Close: 200}
	return validation.DrawingContext{Timeframe: "M15", Latest: current.Time, Candles: []contracts.Candle{current}, HigherTimeframes: []validation.TimeframeContext{{Timeframe: "H1", Candles: []contracts.Candle{higher}}}}
}

func levelDrawing(id string) drawings.Drawing {
	return drawings.Drawing{ID: id, Kind: drawings.KindLevel, Label: "support", Bias: drawings.BiasBullish, Timeframe: "M15", From: "2026-12-01T10:00:00Z", Price: floatPointer(99)}
}

func floatPointer(value float64) *float64                       { return &value }
func stringPointer(value string) *string                        { return &value }
func statePointer(value drawings.ZoneState) *drawings.ZoneState { return &value }

func TestValidateDrawingsNormalizesLevelAndHigherTimeframe(t *testing.T) {
	input := levelDrawing(" level-1 ")
	input.Kind, input.Bias, input.Timeframe = "LEVEL", "invalid", "H1"
	input.Label = strings.Repeat("界", 30)
	input.From = "2026-12-01T10:00:00+02:00"
	kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{input}, drawingContext())
	if err != nil {
		t.Fatal(err)
	}
	if len(dropped) != 0 || len(kept) != 1 {
		t.Fatalf("kept=%#v dropped=%v", kept, dropped)
	}
	got := kept[0]
	if got.ID != "level-1" || got.Kind != drawings.KindLevel || got.Bias != drawings.BiasNeutral || got.Timeframe != "h1" || got.From != "2026-12-01T08:00:00Z" || got.Price == nil || got.Low != nil || got.High != nil || got.State != nil {
		t.Fatalf("normalized drawing = %#v", got)
	}
	if len([]rune(got.Label)) != 24 {
		t.Fatalf("label rune length = %d", len([]rune(got.Label)))
	}
}

func TestValidateDrawingsKeepsValidZonesAndSwapsBounds(t *testing.T) {
	supply := drawings.Drawing{ID: "supply", Kind: drawings.KindSupply, Label: "supply", Bias: drawings.BiasBearish, Timeframe: "M15", From: "2026-12-01T10:00:00Z", Low: floatPointer(102), High: floatPointer(105), State: statePointer(drawings.ZoneFresh)}
	demand := drawings.Drawing{ID: "demand", Kind: drawings.KindDemand, Label: "demand", Bias: drawings.BiasBullish, Timeframe: "H1", From: "2026-12-01T09:00:00Z", Low: floatPointer(190), High: floatPointer(195), State: statePointer(drawings.ZoneTested)}
	broken := drawings.Drawing{ID: "broken", Kind: drawings.KindSupply, Label: "broken", Timeframe: "M15", From: "2026-12-01T10:00:00Z", To: stringPointer("2026-12-01T11:30:00Z"), Low: floatPointer(106), High: floatPointer(102), State: statePointer(drawings.ZoneBroken)}
	kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{supply, demand, broken}, drawingContext())
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 3 || len(dropped) != 0 || *kept[2].Low != 102 || *kept[2].High != 106 {
		t.Fatalf("kept=%#v dropped=%v", kept, dropped)
	}
}

func TestValidateDrawingsDropsDuplicateIDsZonesAndOverLimit(t *testing.T) {
	first := drawings.Drawing{ID: "zone-a", Kind: drawings.KindSupply, Label: "supply", Timeframe: "M15", From: "2026-12-01T10:00:00Z", Low: floatPointer(102), High: floatPointer(105), State: statePointer(drawings.ZoneFresh)}
	duplicateID := levelDrawing("zone-a")
	duplicateZone := first
	duplicateZone.ID = "zone-b"
	kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{first, duplicateID, duplicateZone}, drawingContext())
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || len(dropped) != 2 || !strings.Contains(dropped[0], "id") || !strings.Contains(dropped[1], "same zone") {
		t.Fatalf("kept=%#v dropped=%v", kept, dropped)
	}
	input := make([]drawings.Drawing, 21)
	for i := range input {
		input[i] = levelDrawing(fmt.Sprintf("level-%d", i))
		input[i].Price = floatPointer(float64(i + 1))
	}
	kept, dropped, err = validation.ValidateDrawings(input, drawingContext())
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 20 || len(dropped) != 1 || !strings.Contains(dropped[0], "over the 20") {
		t.Fatalf("kept=%d dropped=%v", len(kept), dropped)
	}
}

func TestValidateDrawingsDropsInvalidIdentityKindAndPrices(t *testing.T) {
	valid := levelDrawing("valid")
	cases := []struct {
		name    string
		drawing drawings.Drawing
	}{
		{"missing id", func() drawings.Drawing { d := valid; d.ID = ""; return d }()},
		{"long id", func() drawings.Drawing { d := valid; d.ID = strings.Repeat("x", 33); return d }()},
		{"missing label", func() drawings.Drawing { d := valid; d.Label = " "; return d }()},
		{"wrong timeframe", func() drawings.Drawing { d := valid; d.Timeframe = "D1"; return d }()},
		{"unknown kind", func() drawings.Drawing { d := valid; d.Kind = "circle"; return d }()},
		{"missing level price", func() drawings.Drawing { d := valid; d.Price = nil; return d }()},
		{"zero level price", func() drawings.Drawing { d := valid; d.Price = floatPointer(0); return d }()},
		{"NaN level price", func() drawings.Drawing { d := valid; d.Price = floatPointer(math.NaN()); return d }()},
		{"missing zone bounds", drawings.Drawing{ID: "z", Kind: drawings.KindZone, Label: "z", Timeframe: "M15", From: "2026-12-01T10:00:00Z"}},
		{"zero-height zone", drawings.Drawing{ID: "z", Kind: drawings.KindZone, Label: "z", Timeframe: "M15", From: "2026-12-01T10:00:00Z", Low: floatPointer(100), High: floatPointer(100)}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{tc.drawing}, drawingContext())
			if err != nil {
				t.Fatal(err)
			}
			if len(kept) != 0 || len(dropped) != 1 {
				t.Fatalf("kept=%#v dropped=%v", kept, dropped)
			}
		})
	}
}

func TestValidateDrawingsDropsInvalidTimes(t *testing.T) {
	base := levelDrawing("time")
	cases := []struct {
		name string
		edit func(*drawings.Drawing)
	}{
		{"invalid from", func(d *drawings.Drawing) { d.From = "not-a-time" }},
		{"from after latest", func(d *drawings.Drawing) { d.From = "2026-12-01T12:01:00Z" }},
		{"invalid to", func(d *drawings.Drawing) { d.To = stringPointer("not-a-time") }},
		{"to before from", func(d *drawings.Drawing) { d.To = stringPointer("2026-12-01T09:00:00Z") }},
		{"to after latest", func(d *drawings.Drawing) { d.To = stringPointer("2026-12-01T12:01:00Z") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := base
			tc.edit(&d)
			kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{d}, drawingContext())
			if err != nil {
				t.Fatal(err)
			}
			if len(kept) != 0 || len(dropped) != 1 {
				t.Fatalf("kept=%#v dropped=%v", kept, dropped)
			}
		})
	}
}

func TestValidateDrawingsEnforcesZoneLifecycleAndLatestClose(t *testing.T) {
	base := drawings.Drawing{ID: "zone", Kind: drawings.KindSupply, Label: "supply", Timeframe: "M15", From: "2026-12-01T10:00:00Z", Low: floatPointer(102), High: floatPointer(105)}
	cases := []struct {
		name string
		edit func(*drawings.Drawing)
	}{
		{"state required", func(d *drawings.Drawing) {}},
		{"fresh cannot have end", func(d *drawings.Drawing) {
			d.State = statePointer(drawings.ZoneFresh)
			d.To = stringPointer("2026-12-01T11:30:00Z")
		}},
		{"broken needs end", func(d *drawings.Drawing) { d.State = statePointer(drawings.ZoneBroken) }},
		{"unknown state", func(d *drawings.Drawing) { d.State = statePointer("pending") }},
		{"supply already broken", func(d *drawings.Drawing) {
			d.State = statePointer(drawings.ZoneFresh)
			d.Low = floatPointer(95)
			d.High = floatPointer(99)
		}},
		{"demand already broken", func(d *drawings.Drawing) {
			d.Kind = drawings.KindDemand
			d.State = statePointer(drawings.ZoneTested)
			d.Low = floatPointer(101)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := base
			tc.edit(&d)
			kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{d}, drawingContext())
			if err != nil {
				t.Fatal(err)
			}
			if len(kept) != 0 || len(dropped) != 1 {
				t.Fatalf("kept=%#v dropped=%v", kept, dropped)
			}
		})
	}
}

func TestValidateDrawingsUsesInProgressCandleAndRejectsInvalidContext(t *testing.T) {
	ctx := drawingContext()
	inProgress := ctx.Latest.Add(15 * time.Minute)
	ctx.CandleInProgress = &inProgress
	d := levelDrawing("current")
	d.From = "2026-12-01T12:15:00Z"
	kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{d}, ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || len(dropped) != 0 {
		t.Fatalf("kept=%#v dropped=%v", kept, dropped)
	}

	ctx = drawingContext()
	ctx.Timeframe = " "
	if _, _, err := validation.ValidateDrawings(nil, ctx); err == nil {
		t.Fatal("expected current timeframe error")
	}
	ctx = drawingContext()
	ctx.Latest, ctx.Candles = time.Time{}, nil
	if _, _, err := validation.ValidateDrawings(nil, ctx); err == nil {
		t.Fatal("expected latest candle time error")
	}
	ctx = drawingContext()
	ctx.HigherTimeframes = []validation.TimeframeContext{{}}
	if _, _, err := validation.ValidateDrawings(nil, ctx); err == nil {
		t.Fatal("expected empty higher timeframe error")
	}
}

func TestValidateDrawingsRejectsNonFiniteContextCloses(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		ctx := drawingContext()
		ctx.Candles[0].Close = value
		if _, _, err := validation.ValidateDrawings([]drawings.Drawing{levelDrawing("current-close")}, ctx); err == nil {
			t.Errorf("current timeframe close %v should be rejected", value)
		}

		ctx = drawingContext()
		ctx.HigherTimeframes[0].Candles[0].Close = value
		if _, _, err := validation.ValidateDrawings([]drawings.Drawing{levelDrawing("higher-close")}, ctx); err == nil {
			t.Errorf("higher timeframe close %v should be rejected", value)
		}
	}
}

func TestValidateDrawingsFallsBackToLastCandleAndUnknownZoneClose(t *testing.T) {
	ctx := drawingContext()
	ctx.Latest = time.Time{}
	kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{levelDrawing("last-candle-time")}, ctx)
	if err != nil || len(kept) != 1 || len(dropped) != 0 {
		t.Fatalf("last-candle fallback kept=%#v dropped=%v err=%v", kept, dropped, err)
	}

	ctx = drawingContext()
	ctx.Candles = nil
	zone := drawings.Drawing{
		ID: "unknown-close", Kind: drawings.KindSupply, Label: "supply",
		Timeframe: "M15", From: "2026-12-01T10:00:00Z",
		Low: floatPointer(102), High: floatPointer(105), State: statePointer(drawings.ZoneFresh),
	}
	kept, dropped, err = validation.ValidateDrawings([]drawings.Drawing{zone}, ctx)
	if err != nil || len(kept) != 1 || len(dropped) != 0 {
		t.Fatalf("unknown close should preserve unbroken-state uncertainty: kept=%#v dropped=%v err=%v", kept, dropped, err)
	}
}


func TestValidateDrawingsDoesNotMutateInput(t *testing.T) {
	input := drawings.Drawing{
		ID: "  zone-copy  ", Kind: "SUPPLY", Label: "  supply zone  ",
		Bias: "invalid", Timeframe: "M15", From: "2026-12-01T10:00:00+02:00",
		Low: floatPointer(105), High: floatPointer(102),
		State: statePointer(" FRESH "),
	}
	original := input
	kept, dropped, err := validation.ValidateDrawings([]drawings.Drawing{input}, drawingContext())
	if err != nil {
		t.Fatal(err)
	}
	if len(kept) != 1 || len(dropped) != 0 {
		t.Fatalf("kept=%#v dropped=%v", kept, dropped)
	}
	if input.ID != original.ID || input.Kind != original.Kind || input.Label != original.Label ||
		input.Bias != original.Bias || input.Timeframe != original.Timeframe || input.From != original.From ||
		*input.Low != *original.Low || *input.High != *original.High || *input.State != *original.State {
		t.Fatalf("input was mutated: got=%#v want=%#v", input, original)
	}
	if kept[0].ID != "zone-copy" || kept[0].Kind != drawings.KindSupply ||
		kept[0].Bias != drawings.BiasNeutral || kept[0].From != "2026-12-01T08:00:00Z" ||
		*kept[0].Low != 102 || *kept[0].High != 105 || *kept[0].State != drawings.ZoneFresh {
		t.Fatalf("normalized output = %#v", kept[0])
	}
}
