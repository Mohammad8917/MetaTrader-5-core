package protection

import "math"

// MarketQuote carries the price fields needed to estimate an executable exit.
// MT5 candles are bid-based; Ask and Spread may be zero when unavailable.
type MarketQuote struct {
	Close  float64
	High   float64
	Low    float64
	Ask    float64
	Spread float64
}

// TrailingLevel places a stop distance ATR behind the executable exit price,
// rounded away from the market.
func TrailingLevel(side Side, exit, distance, atr, tick float64) float64 {
	if !validSide(side) {
		return math.NaN()
	}
	return RoundAway(side, exit-sign(side)*distance*atr, tick)
}

// Favorable returns the best favorable movement since entry, in ATR. Invalid
// or unavailable inputs produce zero rather than a misleading positive value.
func Favorable(side Side, entry, best, atr float64) float64 {
	if !validSide(side) || atr <= 0 || best == 0 || entry <= 0 ||
		math.IsNaN(atr) || math.IsInf(atr, 0) ||
		math.IsNaN(best) || math.IsInf(best, 0) ||
		math.IsNaN(entry) || math.IsInf(entry, 0) {
		return 0
	}
	return math.Max(0, sign(side)*(best-entry)/atr)
}

// ExitPrice estimates the executable exit: bid close for a buy, ask for a
// sell; when ask is unavailable, close plus a known positive spread.
func ExitPrice(side Side, quote MarketQuote) float64 {
	if !validSide(side) {
		return math.NaN()
	}
	if side == SideBuy {
		return quote.Close
	}
	if quote.Ask > 0 && !math.IsInf(quote.Ask, 0) && !math.IsNaN(quote.Ask) {
		return quote.Ask
	}
	return quote.Close + spreadOf(quote)
}

// BestExit returns the best price reached in favor of the position: high for
// a buy, low plus spread for a sell.
func BestExit(side Side, quote MarketQuote) float64 {
	if !validSide(side) {
		return math.NaN()
	}
	if side == SideBuy {
		return quote.High
	}
	return quote.Low + spreadOf(quote)
}

func spreadOf(quote MarketQuote) float64 {
	if quote.Spread > 0 && !math.IsInf(quote.Spread, 0) && !math.IsNaN(quote.Spread) {
		return quote.Spread
	}
	return 0
}
