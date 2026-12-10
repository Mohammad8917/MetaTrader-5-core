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
	timeframes, closes, latest, err := prepareDrawingContext(context)
	if err != nil {
		return nil, nil, err
	}

	ids := make(map[string]bool, len(input))
	zones := make(map[string]string)
	for i, drawing := range input {
		cleaned, why := cleanDrawing(drawing, timeframes, latest)
		if why == "" && isZoneKind(cleaned.Kind) {
			why = cleanZone(&cleaned, closes)
		}
		place := drawingZoneKey(cleaned)
		if why == "" {
			why = drawingConflict(cleaned, place, ids, zones, len(kept))
		}
		if why != "" {
			dropped = append(dropped, droppedDrawingName(cleaned, i)+": "+why)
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

func prepareDrawingContext(context DrawingContext) (map[string]bool, map[string]float64, time.Time, error) {
	currentFrame := strings.ToLower(strings.TrimSpace(context.Timeframe))
	if currentFrame == "" {
		return nil, nil, time.Time{}, fmt.Errorf("current timeframe is required")
	}
	timeframes := map[string]bool{currentFrame: true}
	latest := context.Latest.UTC()
	if latest.IsZero() && len(context.Candles) > 0 {
		latest = context.Candles[len(context.Candles)-1].Time.UTC()
	}
	if context.CandleInProgress != nil && context.CandleInProgress.After(latest) {
		latest = context.CandleInProgress.UTC()
	}
	if latest.IsZero() {
		return nil, nil, time.Time{}, fmt.Errorf("latest candle time is required")
	}

	closes := make(map[string]float64)
	if n := len(context.Candles); n > 0 {
		lastClose := context.Candles[n-1].Close
		if !finite(lastClose) {
			return nil, nil, time.Time{}, fmt.Errorf("last close for timeframe %s must be finite", currentFrame)
		}
		closes[currentFrame] = lastClose
	}
	if err := addHigherTimeframes(timeframes, closes, context.HigherTimeframes); err != nil {
		return nil, nil, time.Time{}, err
	}
	return timeframes, closes, latest, nil
}

func addHigherTimeframes(timeframes map[string]bool, closes map[string]float64, higher []TimeframeContext) error {
	for _, frame := range higher {
		name := strings.ToLower(strings.TrimSpace(frame.Timeframe))
		if name == "" {
			return fmt.Errorf("higher timeframe name is empty")
		}
		timeframes[name] = true
		if n := len(frame.Candles); n > 0 {
			lastClose := frame.Candles[n-1].Close
			if !finite(lastClose) {
				return fmt.Errorf("last close for timeframe %s must be finite", name)
			}
			closes[name] = lastClose
		}
	}
	return nil
}

func drawingConflict(d drawings.Drawing, place string, ids map[string]bool, zones map[string]string, kept int) string {
	switch {
	case ids[d.ID]:
		return "its id is the one of another drawing"
	case place != "" && zones[place] != "":
		return "the same zone as " + zones[place]
	case kept == maxDrawings:
		return fmt.Sprintf("over the %d drawings drawn", maxDrawings)
	default:
		return ""
	}
}

func drawingZoneKey(d drawings.Drawing) string {
	if d.Low == nil || d.High == nil || !isZoneKind(d.Kind) {
		return ""
	}
	return fmt.Sprintf("%s|%s|%g|%g", d.Kind, d.Timeframe, *d.Low, *d.High)
}

func droppedDrawingName(d drawings.Drawing, index int) string {
	if d.ID != "" {
		return d.ID
	}
	return fmt.Sprintf("#%d", index+1)
}

func isZoneKind(kind drawings.Kind) bool {
	return kind == drawings.KindSupply || kind == drawings.KindDemand
}

func cleanDrawing(d drawings.Drawing, timeframes map[string]bool, latest time.Time) (drawings.Drawing, string) {
	d = normalizeDrawing(d)
	if why := validateDrawingIdentity(d, timeframes); why != "" {
		return d, why
	}
	from, to, why := normalizeDrawingTimes(d.From, d.To, latest)
	if why != "" {
		return d, why
	}
	d.From, d.To = from, to
	if why := validateDrawingGeometry(&d); why != "" {
		return d, why
	}
	return d, ""
}

func normalizeDrawing(d drawings.Drawing) drawings.Drawing {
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
	return d
}

func validateDrawingIdentity(d drawings.Drawing, timeframes map[string]bool) string {
	switch {
	case d.ID == "":
		return "no id"
	case utf8.RuneCountInString(d.ID) > maxDrawingID:
		return fmt.Sprintf("an id over %d characters", maxDrawingID)
	case d.Label == "":
		return "no label"
	case !timeframes[d.Timeframe]:
		return fmt.Sprintf("the timeframe %q, not one of the context", d.Timeframe)
	default:
		return ""
	}
}

func normalizeDrawingTimes(fromValue string, toValue *string, latest time.Time) (string, *string, string) {
	from, err := time.Parse(time.RFC3339, strings.TrimSpace(fromValue))
	if err != nil {
		return fromValue, toValue, fmt.Sprintf("the start %q isn't a time of RFC 3339", fromValue)
	}
	from = from.UTC()
	if from.After(latest) {
		return fromValue, toValue, fmt.Sprintf("the start %s is after the last candle, %s",
			from.Format(time.RFC3339), latest.Format(time.RFC3339))
	}
	normalizedFrom := from.Format(time.RFC3339)
	if toValue == nil {
		return normalizedFrom, nil, ""
	}
	to, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(*toValue))
	switch {
	case parseErr != nil:
		return normalizedFrom, toValue, fmt.Sprintf("the end %q isn't a time of RFC 3339", *toValue)
	case to.Before(from):
		return normalizedFrom, toValue, "the end is before the start"
	case to.After(latest):
		return normalizedFrom, toValue, "the end is after the last candle: null while the structure holds"
	}
	end := to.UTC().Format(time.RFC3339)
	return normalizedFrom, &end, ""
}

func validateDrawingGeometry(d *drawings.Drawing) string {
	price := func(value *float64) bool {
		return value != nil && finite(*value) && *value > 0
	}
	if !isZoneKind(d.Kind) {
		d.State = nil
	}
	switch d.Kind {
	case drawings.KindZone, drawings.KindSupply, drawings.KindDemand:
		if !price(d.Low) || !price(d.High) {
			return "a zone needs its low and its high, positive"
		}
		if *d.Low > *d.High {
			d.Low, d.High = d.High, d.Low
		}
		if *d.Low == *d.High {
			return "a zone of no height: its low is its high"
		}
		d.Price = nil
	case drawings.KindLevel, drawings.KindMarker:
		if !price(d.Price) {
			return fmt.Sprintf("a %s needs its price, positive", d.Kind)
		}
		d.Low, d.High = nil, nil
	default:
		return fmt.Sprintf("the kind %q: zone, supply, demand, level or marker", d.Kind)
	}
	return ""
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
