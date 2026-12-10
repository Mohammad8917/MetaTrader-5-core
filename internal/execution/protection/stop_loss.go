// Package protection calculates protective stop levels without broker I/O.
package protection

import (
	"math"
	"strconv"
)

// Side identifies the direction of a protected position.
type Side string

const (
	SideBuy  Side = "BUY"
	SideSell Side = "SELL"
)

func validSide(side Side) bool {
	return side == SideBuy || side == SideSell
}

func sign(side Side) float64 {
	switch side {
	case SideBuy:
		return 1
	case SideSell:
		return -1
	default:
		return math.NaN()
	}
}

// RoundProtective rounds a stop toward greater protection: up for a buy and
// down for a sell. A non-positive tick leaves the level unchanged.
func RoundProtective(side Side, level, tick float64) float64 {
	if !validSide(side) {
		return math.NaN()
	}
	if tick <= 0 {
		return level
	}
	steps := level / tick
	if side == SideSell {
		return clean(math.Floor(steps+1e-9)*tick, tick)
	}
	return clean(math.Ceil(steps-1e-9)*tick, tick)
}

// RoundAway rounds a stop away from the market: down for a buy and up for a
// sell, preserving at least the requested distance.
func RoundAway(side Side, level, tick float64) float64 {
	if !validSide(side) {
		return math.NaN()
	}
	if tick <= 0 {
		return level
	}
	steps := level / tick
	if side == SideSell {
		return clean(math.Ceil(steps-1e-9)*tick, tick)
	}
	return clean(math.Floor(steps+1e-9)*tick, tick)
}

// Tighter reports whether level improves protection by more than step.
func Tighter(side Side, level, current, step float64) bool {
	if !validSide(side) {
		return false
	}
	if current <= 0 {
		return level > 0
	}
	return sign(side)*(level-current) > step-1e-12
}

// OnLosingSide reports whether a stop remains beyond the broker's minimum
// stop distance on the losing side of the current exit price.
func OnLosingSide(side Side, level, exit, stops float64) bool {
	if !validSide(side) {
		return false
	}
	return level > 0 && sign(side)*(exit-level) > math.Max(stops, 0)
}

func decimals(tick float64) int {
	text := strconv.FormatFloat(tick, 'f', -1, 64)
	for i, character := range text {
		if character == '.' {
			return len(text) - i - 1
		}
	}
	return 0
}

func clean(value, tick float64) float64 {
	value, _ = strconv.ParseFloat(strconv.FormatFloat(value, 'f', decimals(tick), 64), 64)
	return value
}
