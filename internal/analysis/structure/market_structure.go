// Package structure detects confirmed breaks of market structure.
package structure

import (
	"fmt"
	"math"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

const recentRangeCandles = 20

// Range describes the high/low box of the most recent candles. WidthATR is
// NaN when ATR is unavailable or invalid.
type Range struct {
	Candles  int
	High     float64
	Low      float64
	WidthATR float64
}

// RecentRange returns the high/low range of the latest 20 candles, or all
// available candles when fewer than 20 are supplied.
func RecentRange(candles []contracts.Candle, atr float64) (Range, error) {
	if len(candles) == 0 {
		return Range{}, fmt.Errorf("cannot calculate recent range from empty candles")
	}
	start := len(candles) - recentRangeCandles
	if start < 0 {
		start = 0
	}
	first := candles[start]
	if !finiteRangePrice(first.High) || !finiteRangePrice(first.Low) || first.High < first.Low {
		return Range{}, fmt.Errorf("candle %d has invalid high/low range", start)
	}
	high, low := first.High, first.Low
	for index := start + 1; index < len(candles); index++ {
		candle := candles[index]
		if !finiteRangePrice(candle.High) || !finiteRangePrice(candle.Low) || candle.High < candle.Low {
			return Range{}, fmt.Errorf("candle %d has invalid high/low range", index)
		}
		high = math.Max(high, candle.High)
		low = math.Min(low, candle.Low)
	}
	width := high - low
	if !finiteRangePrice(width) {
		return Range{}, fmt.Errorf("recent range width overflows")
	}
	widthATR := math.NaN()
	if atr > 0 && finiteRangePrice(atr) {
		widthATR = width / atr
		if !finiteRangePrice(widthATR) {
			return Range{}, fmt.Errorf("recent range ATR width is not finite")
		}
	}
	return Range{Candles: len(candles) - start, High: high, Low: low, WidthATR: widthATR}, nil
}

func finiteRangePrice(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// BreakKind describes the relationship of a break to the preceding break.
type BreakKind string

const (
	// BreakFirst marks the first detected break, before direction is established.
	BreakFirst BreakKind = "break"
	// BreakBOS marks a break continuing the preceding break direction.
	BreakBOS BreakKind = "bos"
	// BreakCHoCH marks the first break against the preceding break direction.
	BreakCHoCH BreakKind = "choch"
)

// Direction is the direction in which a swing level was broken.
type Direction string

const (
	DirectionUp   Direction = "up"
	DirectionDown Direction = "down"
)

// Break is a candle close beyond a confirmed swing level. Indices refer to the
// chronological input slice; CandlesAgo is measured from its final candle.
type Break struct {
	Kind       BreakKind
	Direction  Direction
	Level      float64
	SwingIndex int
	BreakIndex int
	CandlesAgo int
}
