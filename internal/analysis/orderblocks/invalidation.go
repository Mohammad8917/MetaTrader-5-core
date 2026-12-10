package orderblocks

import "github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"

// invalidatedOne reports a close beyond the far edge of the block. A wick
// through the boundary alone does not invalidate it.
func invalidatedOne(candle contracts.Candle, block Block) bool {
	return block.Direction == DirectionBullish && candle.Close < block.Low ||
		block.Direction == DirectionBearish && candle.Close > block.High
}
