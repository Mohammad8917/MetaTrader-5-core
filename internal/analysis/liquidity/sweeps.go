// Package liquidity detects liquidity sweeps around confirmed swing levels.
package liquidity

import (
	"sort"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

const maxSweeps = 3

// Side identifies the liquidity pool swept by a wick.
type Side string

const (
	SideBuy  Side = "buy_side"
	SideSell Side = "sell_side"
)

// Sweep records a wick beyond a confirmed swing that closes back without
// breaking that swing. The first qualifying sweep for each swing is retained.
type Sweep struct {
	Side       Side
	Level      float64
	SwingTime  time.Time
	Extreme    float64
	Time       time.Time
	CandlesAgo int
}

// Detect returns the newest three liquidity sweeps. A swing becomes eligible
// only after its right-side confirmation candles and one subsequent candle.
// A close beyond the swing breaks it and prevents a sweep; a wick beyond it
// that closes back is a sweep. Results are newest first.
func Detect(candles []contracts.Candle, strength int) ([]Sweep, error) {
	if err := validateCandles(candles); err != nil {
		return nil, err
	}
	pivots, err := swings.Detect(candles, strength)
	if err != nil {
		return nil, err
	}
	last := len(candles) - 1
	found := make([]Sweep, 0)
	indices := make([]int, 0)
	for _, pivot := range pivots {
		for i := pivot.Index + strength + 1; i < len(candles); i++ {
			candle := candles[i]
			if pivot.High && candle.Close > pivot.Price ||
				!pivot.High && candle.Close < pivot.Price {
				break
			}
			if pivot.High && candle.High > pivot.Price ||
				!pivot.High && candle.Low < pivot.Price {
				sweep := Sweep{
					Side:       SideBuy,
					Level:      pivot.Price,
					SwingTime:  candles[pivot.Index].Time.UTC(),
					Extreme:    candle.High,
					Time:       candle.Time.UTC(),
					CandlesAgo: last - i,
				}
				if !pivot.High {
					sweep.Side, sweep.Extreme = SideSell, candle.Low
				}
				found = append(found, sweep)
				indices = append(indices, i)
				break
			}
		}
	}

	order := make([]int, len(found))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(i, j int) bool {
		return indices[order[i]] > indices[order[j]]
	})
	result := make([]Sweep, 0, min(len(order), maxSweeps))
	for _, index := range order {
		if len(result) == maxSweeps {
			break
		}
		result = append(result, found[index])
	}
	return result, nil
}
