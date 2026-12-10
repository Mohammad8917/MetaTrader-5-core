package validation

import (
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/chart/drawings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

const (
	maxDrawings     = 20
	maxDrawingID    = 32
	maxDrawingLabel = 24
)

// TimeframeContext supplies the closed candles used to validate a drawing on
// a higher timeframe.
type TimeframeContext struct {
	Timeframe string
	Candles   []contracts.Candle
}

// DrawingContext is the chart-time context in which drawings are validated.
type DrawingContext struct {
	Timeframe        string
	Latest           time.Time
	CandleInProgress *time.Time
	Candles          []contracts.Candle
	HigherTimeframes []TimeframeContext
}

// ValidateDrawings normalizes valid drawings and reports why others were
// dropped. It enforces context timeframes, timestamps, price fields, zone
// lifecycle consistency, uniqueness and the source limit of twenty drawings.
func ValidateDrawings(input []drawings.Drawing, context DrawingContext) (kept []drawings.Drawing, dropped []string, err error) {
	currentFrame := strings.ToLower(strings.TrimSpace(context.Timeframe))
	timeframes := map[string]bool{currentFrame: true}
	if currentFrame == "" {
		return nil, nil, fmt.Errorf("current timeframe is required")
	}
	latest := context.Latest.UTC()
	if latest.IsZero() && len(context.Candles) > 0 {
		latest = context.Candles[len(context.Candles)-1].Time.UTC()
	}
	if context.CandleInProgress != nil && context.CandleInProgress.After(latest) {
		latest = context.CandleInProgress.UTC()
	}
	if latest.IsZero() {
		return nil, nil, fmt.Errorf("latest candle time is required")
	}

	closes := make(map[string]float64)
	if n := len(context.Candles); n > 0 {
		lastClose := context.Candles[n-1].Close
		if !finite(lastClose) {
			return nil, nil, fmt.Errorf("last close for timeframe %s must be finite", currentFrame)
		}
		closes[currentFrame] = lastClose
	}
	for _, frame := range context.HigherTimeframes {
		name := strings.ToLower(strings.TrimSpace(frame.Timeframe))
		if name == "" {
			return nil, nil, fmt.Errorf("higher timeframe name is empty")
		}
		timeframes[name] = true
		if n := len(frame.Candles); n > 0 {
			lastClose := frame.Candles[n-1].Close
			if !finite(lastClose) {
				return nil, nil, fmt.Errorf("last close for timeframe %s must be finite", name)
			}
			closes[name] = lastClose
		}
	}

	ids := make(map[string]bool, len(input))
	zones := make(map[string]string)
	for i, drawing := range input {
		cleaned, why := cleanDrawing(drawing, timeframes, latest)
		if why == "" && (cleaned.Kind == drawings.KindSupply || cleaned.Kind == drawings.KindDemand) {
			why = cleanZone(&cleaned, closes)
		}
		place := ""
		if cleaned.Low != nil && cleaned.High != nil &&
			(cleaned.Kind == drawings.KindSupply || cleaned.Kind == drawings.KindDemand) {
			place = fmt.Sprintf("%s|%s|%g|%g", cleaned.Kind, cleaned.Timeframe, *cleaned.Low, *cleaned.High)
		}
		switch {
		case why != "":
		case ids[cleaned.ID]:
			why = "its id is the one of another drawing"
		case place != "" && zones[place] != "":
			why = "the same zone as " + zones[place]
		case len(kept) == maxDrawings:
			why = fmt.Sprintf("over the %d drawings drawn", maxDrawings)
		}
		if why != "" {
			name := cleaned.ID
			if name == "" {
				name = fmt.Sprintf("#%d", i+1)
			}
			dropped = append(dropped, name+": "+why)
			continue
		}
		ids[cleaned.ID] = true
		if place != "" {
			zones[place] = cleaned.ID
		}
		kept = append(kept, cleaned)
	}
	return kept, dropped, nil
}

func cleanDrawing(d drawings.Drawing, timeframes map[string]bool, latest time.Time) (drawings.Drawing, string) {
	d.ID = strings.TrimSpace(d.ID)
	d.Label = strings.TrimSpace(d.Label)
	d.Kind = drawings.Kind(strings.ToLower(strings.TrimSpace(string(d.Kind))))
	d.Bias = drawings.Bias(strings.ToLower(strings.TrimSpace(string(d.Bias))))
	d.Timeframe = strings.ToLower(strings.TrimSpace(d.Timeframe))
	if runes := []rune(d.Label); len(runes) > maxDrawingLabel {
		d.Label = string(runes[:maxDrawingLabel-1]) + "…"
	}
	if d.Bias != drawings.BiasBullish && d.Bias != drawings.BiasBearish {
		d.Bias = drawings.BiasNeutral
	}
	switch {
	case d.ID == "":
		return d, "no id"
	case utf8.RuneCountInString(d.ID) > maxDrawingID:
		return d, fmt.Sprintf("an id over %d characters", maxDrawingID)
	case d.Label == "":
		return d, "no label"
	case !timeframes[d.Timeframe]:
		return d, fmt.Sprintf("the timeframe %q, not one of the context", d.Timeframe)
	}

	from, err := time.Parse(time.RFC3339, strings.TrimSpace(d.From))
	if err != nil {
		return d, fmt.Sprintf("the start %q isn't a time of RFC 3339", d.From)
	}
	if from = from.UTC(); from.After(latest) {
		return d, fmt.Sprintf("the start %s is after the last candle, %s",
			from.Format(time.RFC3339), latest.Format(time.RFC3339))
	}
	d.From = from.Format(time.RFC3339)
	if d.To != nil {
		to, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(*d.To))
		switch {
		case parseErr != nil:
			return d, fmt.Sprintf("the end %q isn't a time of RFC 3339", *d.To)
		case to.Before(from):
			return d, "the end is before the start"
		case to.After(latest):
			return d, "the end is after the last candle: null while the structure holds"
		}
		end := to.UTC().Format(time.RFC3339)
		d.To = &end
	}

	price := func(value *float64) bool {
		return value != nil && finite(*value) && *value > 0
	}
	if d.Kind != drawings.KindSupply && d.Kind != drawings.KindDemand {
		d.State = nil
	}
	switch d.Kind {
	case drawings.KindZone, drawings.KindSupply, drawings.KindDemand:
		if !price(d.Low) || !price(d.High) {
			return d, "a zone needs its low and its high, positive"
		}
		if *d.Low > *d.High {
			d.Low, d.High = d.High, d.Low
		}
		if *d.Low == *d.High {
			return d, "a zone of no height: its low is its high"
		}
		d.Price = nil
	case drawings.KindLevel, drawings.KindMarker:
		if !price(d.Price) {
			return d, fmt.Sprintf("a %s needs its price, positive", d.Kind)
		}
		d.Low, d.High = nil, nil
	default:
		return d, fmt.Sprintf("the kind %q: zone, supply, demand, level or marker", d.Kind)
	}
	return d, ""
}

func cleanZone(d *drawings.Drawing, closes map[string]float64) string {
	state := drawings.ZoneState("")
	if d.State != nil {
		state = drawings.ZoneState(strings.ToLower(strings.TrimSpace(string(*d.State))))
	}
	switch state {
	case drawings.ZoneFresh, drawings.ZoneTested:
		if d.To != nil {
			return fmt.Sprintf("a %s zone %s, with an end: an ended zone is broken", d.Kind, state)
		}
		last, known := closes[d.Timeframe]
		switch {
		case !known:
		case d.Kind == drawings.KindSupply && last > *d.High:
			return fmt.Sprintf("a supply zone %s, the last close of %s, %g, above its high %g: broken",
				state, d.Timeframe, last, *d.High)
		case d.Kind == drawings.KindDemand && last < *d.Low:
			return fmt.Sprintf("a demand zone %s, the last close of %s, %g, below its low %g: broken",
				state, d.Timeframe, last, *d.Low)
		}
	case drawings.ZoneBroken:
		if d.To == nil {
			return "a zone broken needs its end, the candle that broke it"
		}
	default:
		return fmt.Sprintf("the state %q of a %s zone: fresh, tested or broken", state, d.Kind)
	}
	d.State = &state
	return ""
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
