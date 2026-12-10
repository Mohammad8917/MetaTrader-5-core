package orderblocks

import "github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"

// lifecycle reports whether any candle trades back into the block and whether
// a later candle closes through its invalidation boundary.
func lifecycle(candles []contracts.Candle, block Block) (mitigated, invalid bool) {
	for _, candle := range candles {
		if block.Direction == DirectionBullish {
			mitigated = mitigated || candle.Low <= block.High
		} else {
			mitigated = mitigated || candle.High >= block.Low
		}
		if invalidatedOne(candle, block) {
			return mitigated, true
		}
	}
	return mitigated, false
}
