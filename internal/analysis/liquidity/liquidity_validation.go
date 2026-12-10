package liquidity

import (
	"fmt"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func validateCandles(candles []contracts.Candle) error {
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
	return nil
}
