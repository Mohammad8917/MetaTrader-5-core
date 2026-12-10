package structure

import (
	"fmt"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// DetectBreaks finds the first candle close beyond each confirmed swing high
// or low. A swing becomes eligible only after strength candles have closed
// to its right. Wick-only penetrations do not count as breaks. Each swing can
// be broken once. Results are chronological (oldest first).
//
// The tie behavior and break semantics are adapted from XTrader's
// agents/llm/structure.go and agents/llm/smc.go.
func DetectBreaks(candles []contracts.Candle, strength int) ([]Break, error) {
	found, err := swings.Detect(candles, strength)
	if err != nil {
		return nil, fmt.Errorf("detect confirmed swings: %w", err)
	}
	if len(candles) == 0 || len(found) == 0 {
		return []Break{}, nil
	}

	confirmed := make(map[int][]swings.Swing)
	for _, swing := range found {
		confirmed[swing.Index+strength] = append(confirmed[swing.Index+strength], swing)
	}

	var activeHigh, activeLow *swings.Swing
	var previous Direction
	breaks := make([]Break, 0)
	last := len(candles) - 1

	for i, candle := range candles {
		for _, swing := range confirmed[i] {
			current := swing
			if current.High {
				activeHigh = &current
			} else {
				activeLow = &current
			}
		}

		// Check both sides in a stable order, matching the source algorithm.
		for _, side := range []**swings.Swing{&activeHigh, &activeLow} {
			level := *side
			if level == nil {
				continue
			}

			direction := DirectionDown
			broken := candle.Close < level.Price
			if level.High {
				direction = DirectionUp
				broken = candle.Close > level.Price
			}
			if !broken {
				continue
			}

			breaks = append(breaks, Break{
				Kind:       classifyBreak(previous, direction),
				Direction:  direction,
				Level:      level.Price,
				SwingIndex: level.Index,
				BreakIndex: i,
				CandlesAgo: last - i,
			})
			previous = direction
			*side = nil
		}
	}
	return breaks, nil
}
