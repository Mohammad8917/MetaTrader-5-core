package orderblocks

import "github.com/Mohammad8917/MetaTrader-5/internal/contracts"

// invalidated reports whether any supplied candle closes beyond the far edge
// of the block. A wick through the boundary alone does not invalidate it.
func invalidated(candles []contracts.Candle, block Block) bool {
	for _, candle := range candles {
		if invalidatedOne(candle, block) {
			return true
		}
	}
	return false
}

func invalidatedOne(candle contracts.Candle, block Block) bool {
	switch block.Direction {
	case DirectionBullish:
		return candle.Close < block.Low
	case DirectionBearish:
		return candle.Close > block.High
	default:
		return false
	}
}
