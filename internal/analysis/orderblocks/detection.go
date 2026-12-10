// Package orderblocks identifies the last opposing candle in the origin leg
// of a confirmed market-structure break.
package orderblocks

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/structure"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// Direction identifies the side supported or resisted by an order block.
type Direction string

const (
	DirectionBullish Direction = "bullish"
	DirectionBearish Direction = "bearish"
)

// Block describes an opposing candle associated with a confirmed structure
// break. Mitigated means price has traded back into its range; invalidated
// blocks are excluded from Detect results.
type Block struct {
	Direction   Direction
	Low         float64
	High        float64
	Time        time.Time
	CandlesAgo  int
	BreakTime   time.Time
	Mitigated   bool
	DistanceATR float64
}

// Detect finds the last opposing candle at or before the extreme of each
// break leg. A candle can represent at most one break. Invalidated blocks are
// excluded, then each direction is limited to its nearest blocks by price.
//
// Breaks must be the chronological output of structure.DetectBreaks. ATR and
// price are supplied by the caller; this package performs no market-data I/O.
func Detect(candles []contracts.Candle, breaks []structure.Break, atr, price float64, limitPerSide int) ([]Block, error) {
	if err := validateInput(candles, breaks, atr, price, limitPerSide); err != nil {
		return nil, err
	}
	var bullish, bearish []Block
	seen := make(map[int]bool)
	last := len(candles) - 1
	for _, event := range breaks {
		origin := legOrigin(candles, event)
		index := findOpposingCandle(candles, origin, event)
		if index < 0 || seen[index] {
			continue
		}
		seen[index] = true
		candle := candles[index]
		block := Block{
			Direction:   DirectionBullish,
			Low:         candle.Low,
			High:        candle.High,
			Time:        candle.Time.UTC(),
			CandlesAgo:  last - index,
			BreakTime:   candles[event.BreakIndex].Time.UTC(),
			DistanceATR: ((candle.Low + (candle.High-candle.Low)/2) - price) / atr,
		}
		if event.Direction == structure.DirectionDown {
			block.Direction = DirectionBearish
		}
		var wasInvalidated bool
		block.Mitigated, wasInvalidated = lifecycle(candles[event.BreakIndex+1:], block)
		if wasInvalidated {
			continue
		}
		if !finite(block.DistanceATR) {
			return nil, fmt.Errorf("order block at candle %d has non-finite distance", index)
		}
		if block.Direction == DirectionBullish {
			bullish = append(bullish, block)
		} else {
			bearish = append(bearish, block)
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
	sortNearest(result)
	return result, nil
}

func findOpposingCandle(candles []contracts.Candle, origin int, event structure.Break) int {
	for i := origin; i >= event.SwingIndex; i-- {
		candle := candles[i]
		if event.Direction == structure.DirectionUp && candle.Close < candle.Open ||
			event.Direction == structure.DirectionDown && candle.Close > candle.Open {
			return i
		}
	}
	return -1
}

// legOrigin returns the last occurrence of the lowest low for an up-break or
// the highest high for a down-break between the broken swing and break candle.
func legOrigin(candles []contracts.Candle, event structure.Break) int {
	origin := event.SwingIndex
	for i := event.SwingIndex; i <= event.BreakIndex; i++ {
		if event.Direction == structure.DirectionUp && candles[i].Low <= candles[origin].Low ||
			event.Direction == structure.DirectionDown && candles[i].High >= candles[origin].High {
			origin = i
		}
	}
	return origin
}

func sortNearest(blocks []Block) {
	sort.SliceStable(blocks, func(i, j int) bool {
		return math.Abs(blocks[i].DistanceATR) < math.Abs(blocks[j].DistanceATR)
	})
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func validateInput(candles []contracts.Candle, breaks []structure.Break, atr, price float64, limitPerSide int) error {
	if err := swings.ValidateCandles(candles); err != nil {
		return fmt.Errorf("validate candles: %w", err)
	}
	for i, candle := range candles {
		if candle.Time.IsZero() {
			return fmt.Errorf("candle %d: timestamp is zero", i)
		}
		if i > 0 && !candle.Time.After(candles[i-1].Time) {
			return fmt.Errorf("candle %d: timestamp is not strictly increasing", i)
		}
	}
	if math.IsNaN(atr) || math.IsInf(atr, 0) || atr <= 0 {
		return fmt.Errorf("ATR must be finite and positive: %v", atr)
	}
	if !finite(price) {
		return fmt.Errorf("price must be finite: %v", price)
	}
	if limitPerSide < 1 {
		return fmt.Errorf("limit per side must be positive: %d", limitPerSide)
	}
	previousBreak := -1
	for i, event := range breaks {
		if event.SwingIndex < 0 || event.BreakIndex < event.SwingIndex || event.BreakIndex >= len(candles) {
			return fmt.Errorf("break %d has invalid indices: swing=%d break=%d", i, event.SwingIndex, event.BreakIndex)
		}
		if event.BreakIndex < previousBreak {
			return fmt.Errorf("break %d is not chronological", i)
		}
		previousBreak = event.BreakIndex
		if !finite(event.Level) {
			return fmt.Errorf("break %d has non-finite level", i)
		}
		switch event.Direction {
		case structure.DirectionUp:
			if candles[event.SwingIndex].High != event.Level || candles[event.BreakIndex].Close <= event.Level {
				return fmt.Errorf("break %d is inconsistent with an upward swing break", i)
			}
		case structure.DirectionDown:
			if candles[event.SwingIndex].Low != event.Level || candles[event.BreakIndex].Close >= event.Level {
				return fmt.Errorf("break %d is inconsistent with a downward swing break", i)
			}
		default:
			return fmt.Errorf("break %d has unknown direction %q", i, event.Direction)
		}
	}
	return nil
}
