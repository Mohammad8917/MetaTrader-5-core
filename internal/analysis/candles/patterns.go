// Package candles describes candle shape and common price-action patterns.
package candles

import (
	"fmt"
	"math"
	"strings"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// Shape contains normalized candle geometry and recognized price-action
// patterns. Ratios are percentages except RangeATR.
type Shape struct {
	Direction    string
	RangeATR     float64
	BodyPct      float64
	UpperWickPct float64
	LowerWickPct float64
	CloseInRange float64
	Pattern      string
}

// Describe measures a candle and recognizes its primary shape plus a pattern
// relative to the preceding candle. A non-positive or NaN ATR leaves RangeATR
// unknown; an infinite ATR is rejected.
func Describe(candle contracts.Candle, previous *contracts.Candle, atr float64) (Shape, error) {
	if err := validateCandle(candle); err != nil {
		return Shape{}, fmt.Errorf("current candle: %w", err)
	}
	if previous != nil {
		if err := validateCandle(*previous); err != nil {
			return Shape{}, fmt.Errorf("previous candle: %w", err)
		}
	}
	if math.IsInf(atr, 0) {
		return Shape{}, fmt.Errorf("ATR must not be infinite")
	}

	shape := Shape{
		Direction: "flat", RangeATR: math.NaN(), BodyPct: math.NaN(),
		UpperWickPct: math.NaN(), LowerWickPct: math.NaN(), CloseInRange: math.NaN(),
	}
	switch {
	case candle.Close > candle.Open:
		shape.Direction = "up"
	case candle.Close < candle.Open:
		shape.Direction = "down"
	}
	span := candle.High - candle.Low
	body := math.Abs(candle.Close - candle.Open)
	upper := candle.High - math.Max(candle.Open, candle.Close)
	lower := math.Min(candle.Open, candle.Close) - candle.Low
	if !finite(span) || !finite(body) || !finite(upper) || !finite(lower) {
		return Shape{}, fmt.Errorf("candle geometry overflows float64")
	}
	if atr > 0 {
		shape.RangeATR = span / atr
		if !finite(shape.RangeATR) {
			return Shape{}, fmt.Errorf("candle range divided by ATR is not finite")
		}
	}
	if !(span > 0) {
		return shape, nil
	}

	shape.BodyPct = body / span * 100
	shape.UpperWickPct = upper / span * 100
	shape.LowerWickPct = lower / span * 100
	shape.CloseInRange = (candle.Close - candle.Low) / span

	var patterns []string
	switch {
	case body <= 0.1*span:
		patterns = append(patterns, "doji")
	case lower >= 0.6*span && body <= 0.35*span:
		patterns = append(patterns, "bullish pin bar (long lower wick)")
	case upper >= 0.6*span && body <= 0.35*span:
		patterns = append(patterns, "bearish pin bar (long upper wick)")
	case body >= 0.7*span && atr > 0 && span >= 1.2*atr:
		patterns = append(patterns, "strong "+map[bool]string{true: "bullish", false: "bearish"}[shape.Direction == "up"]+
			" candle")
	}
	if previous != nil {
		bullish, bearish := candle.Close > candle.Open, candle.Close < candle.Open
		previousUp, previousDown := previous.Close > previous.Open, previous.Close < previous.Open
		switch {
		case bullish && previousDown && candle.Close >= previous.Open && candle.Open <= previous.Close:
			patterns = append(patterns, "bullish engulfing")
		case bearish && previousUp && candle.Close <= previous.Open && candle.Open >= previous.Close:
			patterns = append(patterns, "bearish engulfing")
		case candle.High <= previous.High && candle.Low >= previous.Low:
			patterns = append(patterns, "inside bar")
		case candle.High > previous.High && candle.Low < previous.Low:
			patterns = append(patterns, "outside bar")
		}
	}
	shape.Pattern = strings.Join(patterns, ", ")
	return shape, nil
}

func validateCandle(candle contracts.Candle) error {
	values := [...]float64{candle.Open, candle.High, candle.Low, candle.Close}
	for i, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return fmt.Errorf("OHLC value %d is not finite", i)
		}
	}
	if candle.Low > candle.High {
		return fmt.Errorf("low exceeds high")
	}
	if candle.Open < candle.Low || candle.Open > candle.High {
		return fmt.Errorf("open is outside [low, high]")
	}
	if candle.Close < candle.Low || candle.Close > candle.High {
		return fmt.Errorf("close is outside [low, high]")
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
