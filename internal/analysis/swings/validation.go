package swings

import (
	"fmt"
	"math"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// ValidateCandles rejects malformed OHLC data before it enters a price
// structure calculation. It does not impose a timeframe or volume policy.
func ValidateCandles(candles []contracts.Candle) error {
	for i, candle := range candles {
		values := [...]float64{candle.Open, candle.High, candle.Low, candle.Close}
		for j, value := range values {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return fmt.Errorf("candle %d: OHLC value %d is not finite", i, j)
			}
		}
		if candle.Low > candle.High {
			return fmt.Errorf("candle %d: low exceeds high", i)
		}
		if candle.Open < candle.Low || candle.Open > candle.High {
			return fmt.Errorf("candle %d: open is outside [low, high]", i)
		}
		if candle.Close < candle.Low || candle.Close > candle.High {
			return fmt.Errorf("candle %d: close is outside [low, high]", i)
		}
	}
	return nil
}
