// Package fairvaluegaps detects three-candle fair value gaps and tracks the
// portion that subsequent candles have not traded into.
package fairvaluegaps

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// Direction identifies the direction of the displacement that created a gap.
type Direction string

const (
	DirectionBullish Direction = "bullish"
	DirectionBearish Direction = "bearish"
)

// Gap describes the unfilled portion of a three-candle fair value gap.
// Time is the opening time of the middle (displacement) candle.
type Gap struct {
	Direction   Direction
	Low         float64
	High        float64
	Time        time.Time
	CandlesAgo  int
	FilledPct   float64
	SizeATR     float64
	DistanceATR float64
}

// Detect returns at most limitPerSide gaps for each direction, ordered by
// absolute distance from price (nearest first). A bullish gap exists when the
// third candle's low is above the first candle's high; a bearish gap is the
// inverse. Fully filled gaps are excluded.
//
// ATR is the caller-supplied positive volatility measure in price units.
// Candles must be chronological; this function does not fetch market data.
func Detect(candles []contracts.Candle, atr, price float64, limitPerSide int) ([]Gap, error) {
	if err := validateInput(candles, atr, price, limitPerSide); err != nil {
		return nil, err
	}
	if len(candles) < 3 {
		return []Gap{}, nil
	}

	bullish, bearish, err := collectGaps(candles, atr, price)
	if err != nil {
		return nil, err
	}
	return orderAndLimit(bullish, bearish, limitPerSide), nil
}

// collectGaps evaluates each three-candle window and keeps directions separate
// until their independent limits have been applied.
func collectGaps(candles []contracts.Candle, atr, price float64) ([]Gap, []Gap, error) {
	var bullish, bearish []Gap
	last := len(candles) - 1

	for i := 2; i < len(candles); i++ {
		direction, low, high, found := initialGap(candles[i-2], candles[i])
		if !found {
			continue
		}

		gap, include, err := evaluateGap(candles, i, last, direction, low, high, atr, price)
		if err != nil {
			return nil, nil, err
		}
		if !include {
			continue
		}

		if direction == DirectionBullish {
			bullish = append(bullish, gap)
		} else {
			bearish = append(bearish, gap)
		}
	}
	return bullish, bearish, nil
}

// initialGap identifies a bullish or bearish gap from the first and third
// candles of a three-candle pattern.
func initialGap(first, third contracts.Candle) (Direction, float64, float64, bool) {
	switch {
	case third.Low > first.High:
		return DirectionBullish, first.High, third.Low, true
	case third.High < first.Low:
		return DirectionBearish, third.High, first.Low, true
	default:
		return "", 0, 0, false
	}
}

// evaluateGap validates the original size, applies later-candle mitigation,
// and calculates the measurements for one detected gap.
func evaluateGap(
	candles []contracts.Candle,
	index, last int,
	direction Direction,
	low, high, atr, price float64,
) (Gap, bool, error) {
	size := high - low
	if !finite(size) || size <= 0 {
		return Gap{}, false, fmt.Errorf("gap at candle %d has invalid size", index)
	}

	gap := Gap{Direction: direction, Low: low, High: high}
	for _, later := range candles[index+1:] {
		var stillOpen bool
		gap, stillOpen = applyMitigation(gap, later.Low, later.High)
		if !stillOpen {
			return Gap{}, false, nil
		}
	}

	remaining := gap.High - gap.Low
	middle := gap.Low + remaining/2
	sizeATR := size / atr
	distanceATR := (middle - price) / atr
	filledPct := (size - remaining) / size * 100
	if !finite(remaining) || remaining <= 0 || !finite(middle) ||
		!finite(sizeATR) || !finite(distanceATR) || !finite(filledPct) {
		return Gap{}, false, fmt.Errorf("gap at candle %d produced a non-finite measurement", index)
	}

	gap.Time = candles[index-1].Time.UTC()
	gap.CandlesAgo = last - (index - 1)
	gap.FilledPct = filledPct
	gap.SizeATR = sizeATR
	gap.DistanceATR = distanceATR
	return gap, true, nil
}

// orderAndLimit sorts each direction independently, applies its limit, then
// stably orders the combined result by absolute distance from price.
func orderAndLimit(bullish, bearish []Gap, limitPerSide int) []Gap {
	sortNearest(bullish)
	sortNearest(bearish)
	if len(bullish) > limitPerSide {
		bullish = bullish[:limitPerSide]
	}
	if len(bearish) > limitPerSide {
		bearish = bearish[:limitPerSide]
	}

	result := append(bullish, bearish...)
	sort.SliceStable(result, func(i, j int) bool {
		return math.Abs(result[i].DistanceATR) < math.Abs(result[j].DistanceATR)
	})
	return result
}

func sortNearest(gaps []Gap) {
	sort.SliceStable(gaps, func(i, j int) bool {
		return math.Abs(gaps[i].DistanceATR) < math.Abs(gaps[j].DistanceATR)
	})
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
