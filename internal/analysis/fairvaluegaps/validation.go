package fairvaluegaps

import (
	"fmt"
	"math"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func validateInput(candles []contracts.Candle, atr, price float64, limitPerSide int) error {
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
	if math.IsNaN(price) || math.IsInf(price, 0) {
		return fmt.Errorf("price must be finite: %v", price)
	}
	if limitPerSide < 1 {
		return fmt.Errorf("limit per side must be positive: %d", limitPerSide)
	}
	return nil
}
