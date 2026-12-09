package orderblocks

import (
	"fmt"
	"math"

	"github.com/Mohammad8917/MetaTrader-5/internal/analysis/structure"
	"github.com/Mohammad8917/MetaTrader-5/internal/analysis/swings"
	"github.com/Mohammad8917/MetaTrader-5/internal/contracts"
)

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
