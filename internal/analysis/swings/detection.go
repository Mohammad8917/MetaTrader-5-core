package swings

import (
	"fmt"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// Swing identifies a confirmed local high or low. Index refers to the
// chronological input slice; Price is the candle's high or low.
type Swing struct {
	Index int
	Price float64
	High  bool
}

// Detect returns confirmed swing points in chronological order.
//
// A swing is a fractal of 2*strength+1 candles. The candidate must be strictly
// higher/lower than all candles to its left and may equal candles to its right.
// This asymmetric tie rule preserves XTrader's behavior: a flat top/bottom is
// represented by its first candle. The newest strength candles are unconfirmed.
func Detect(candles []contracts.Candle, strength int) ([]Swing, error) {
	if strength < 1 {
		return nil, fmt.Errorf("swing strength must be positive: %d", strength)
	}
	if err := ValidateCandles(candles); err != nil {
		return nil, err
	}
	if len(candles) < 2*strength+1 {
		return []Swing{}, nil
	}

	found := make([]Swing, 0)
	for i := strength; i < len(candles)-strength; i++ {
		high, low := true, true
		for j := i - strength; j <= i+strength && (high || low); j++ {
			switch {
			case j < i:
				high = high && candles[i].High > candles[j].High
				low = low && candles[i].Low < candles[j].Low
			case j > i:
				high = high && candles[i].High >= candles[j].High
				low = low && candles[i].Low <= candles[j].Low
			}
		}
		if high {
			found = append(found, Swing{Index: i, Price: candles[i].High, High: true})
		}
		if low {
			found = append(found, Swing{Index: i, Price: candles[i].Low})
		}
	}
	return found, nil
}
