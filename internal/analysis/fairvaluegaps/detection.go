// Package fairvaluegaps detects three-candle fair value gaps and tracks the
// portion that subsequent candles have not traded into.
package fairvaluegaps

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/Mohammad8917/MetaTrader-5/internal/contracts"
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

	var bullish, bearish []Gap
	last := len(candles) - 1
	for i := 2; i < len(candles); i++ {
		first, third := candles[i-2], candles[i]
		var direction Direction
		var low, high float64
		switch {
		case third.Low > first.High:
			direction, low, high = DirectionBullish, first.High, third.Low
		case third.High < first.Low:
			direction, low, high = DirectionBearish, third.High, first.Low
		default:
			continue
		}

		size := high - low
		if !finite(size) || size <= 0 {
			return nil, fmt.Errorf("gap at candle %d has invalid size", i)
		}
		left, right := low, high
		filled := false
		for _, later := range candles[i+1:] {
			if direction == DirectionBullish {
				right = math.Min(right, later.Low)
				filled = right <= low
			} else {
				left = math.Max(left, later.High)
				filled = left >= high
			}
			if filled {
				break
			}
		}
		if filled {
			continue
		}

		remaining := right - left
		middle := (left + right) / 2
		sizeATR := size / atr
		distanceATR := (middle - price) / atr
		filledPct := (size - remaining) / size * 100
		if !finite(remaining) || remaining <= 0 || !finite(middle) ||
			!finite(sizeATR) || !finite(distanceATR) || !finite(filledPct) {
			return nil, fmt.Errorf("gap at candle %d produced a non-finite measurement", i)
		}
		gap := Gap{
			Direction:   direction,
			Low:         left,
			High:        right,
			Time:        candles[i-1].Time.UTC(),
			CandlesAgo:  last - (i - 1),
			FilledPct:   filledPct,
			SizeATR:     sizeATR,
			DistanceATR: distanceATR,
		}
		if direction == DirectionBullish {
			bullish = append(bullish, gap)
		} else {
			bearish = append(bearish, gap)
		}
	}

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
	return result, nil
}

func sortNearest(gaps []Gap) {
	sort.SliceStable(gaps, func(i, j int) bool {
		return math.Abs(gaps[i].DistanceATR) < math.Abs(gaps[j].DistanceATR)
	})
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
