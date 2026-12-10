// Package candles describes candle shape and common price-action patterns.
package candles

import (
	"fmt"
	"math"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// Shape contains normalized candle geometry and the first recognized
// geometric pattern. Ratios are percentages except RangeATR.
type Shape struct {
	Direction    string
	RangeATR     float64
	BodyPct      float64
	UpperWickPct float64
	LowerWickPct float64
	CloseInRange float64
	Pattern      string
}

type candleGeometry struct {
	span  float64
	body  float64
	upper float64
	lower float64
}

// Describe measures the current candle and recognizes at most one geometric
// pattern, using this precedence: doji, bullish pin bar, bearish pin bar, then
// strong candle. Patterns relative to previous are not included. A non-nil
// previous candle is still validated for input integrity. A non-positive or
// NaN ATR leaves RangeATR unknown; either infinite ATR is rejected.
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

	shape := emptyShape(candle)
	geometry, err := measureGeometry(candle)
	if err != nil {
		return Shape{}, err
	}
	if atr > 0 {
		shape.RangeATR = geometry.span / atr
		if !finite(shape.RangeATR) {
			return Shape{}, fmt.Errorf("candle range divided by ATR is not finite")
		}
	}
	if !(geometry.span > 0) {
		return shape, nil
	}

	applyNormalizedGeometry(&shape, candle, geometry)
	shape.Pattern = recognizePattern(shape.Direction, geometry, atr)
	return shape, nil
}

func emptyShape(candle contracts.Candle) Shape {
	direction := "flat"
	switch {
	case candle.Close > candle.Open:
		direction = "up"
	case candle.Close < candle.Open:
		direction = "down"
	}
	return Shape{
		Direction: direction, RangeATR: math.NaN(), BodyPct: math.NaN(),
		UpperWickPct: math.NaN(), LowerWickPct: math.NaN(), CloseInRange: math.NaN(),
	}
}

func measureGeometry(candle contracts.Candle) (candleGeometry, error) {
	geometry := candleGeometry{
		span:  candle.High - candle.Low,
		body:  math.Abs(candle.Close - candle.Open),
		upper: candle.High - math.Max(candle.Open, candle.Close),
		lower: math.Min(candle.Open, candle.Close) - candle.Low,
	}
	if !finite(geometry.span) || !finite(geometry.body) ||
		!finite(geometry.upper) || !finite(geometry.lower) {
		return candleGeometry{}, fmt.Errorf("candle geometry overflows float64")
	}
	return geometry, nil
}

func applyNormalizedGeometry(shape *Shape, candle contracts.Candle, geometry candleGeometry) {
	shape.BodyPct = geometry.body / geometry.span * 100
	shape.UpperWickPct = geometry.upper / geometry.span * 100
	shape.LowerWickPct = geometry.lower / geometry.span * 100
	shape.CloseInRange = (candle.Close - candle.Low) / geometry.span
}

func recognizePattern(direction string, geometry candleGeometry, atr float64) string {
	switch {
	case geometry.body <= 0.1*geometry.span:
		return "doji"
	case geometry.lower >= 0.6*geometry.span && geometry.body <= 0.35*geometry.span:
		return "bullish pin bar (long lower wick)"
	case geometry.upper >= 0.6*geometry.span && geometry.body <= 0.35*geometry.span:
		return "bearish pin bar (long upper wick)"
	case geometry.body >= 0.7*geometry.span && atr > 0 && geometry.span >= 1.2*atr:
		return strongCandlePattern(direction)
	default:
		return ""
	}
}

func strongCandlePattern(direction string) string {
	if direction == "up" {
		return "strong bullish candle"
	}
	return "strong bearish candle"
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
