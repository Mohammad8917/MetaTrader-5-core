package fairvaluegaps

// applyMitigation updates the still-unfilled portion of a gap with one later
// candle. It returns false when the candle fully fills the gap.
func applyMitigation(gap Gap, candleLow, candleHigh float64) (Gap, bool) {
	switch gap.Direction {
	case DirectionBullish:
		if candleLow < gap.High {
			gap.High = candleLow
		}
		if gap.High <= gap.Low {
			return Gap{}, false
		}
	case DirectionBearish:
		if candleHigh > gap.Low {
			gap.Low = candleHigh
		}
		if gap.Low >= gap.High {
			return Gap{}, false
		}
	}
	return gap, true
}
