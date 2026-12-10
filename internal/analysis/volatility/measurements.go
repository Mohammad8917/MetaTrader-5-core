package volatility

import (
	"fmt"
	"math"
)

// WilderMovingAverage returns Wilder's recursive moving average, seeded with
// the arithmetic mean of the first length non-missing values. Leading NaNs
// are skipped; NaNs after seeding leave the previous value unchanged.
func WilderMovingAverage(values []float64, length int) ([]float64, error) {
	if length < 1 {
		return nil, fmt.Errorf("wilder length must be positive: %d", length)
	}
	out := missingValues(len(values))
	value := math.NaN()
	var sum float64
	var count int
	for i, current := range values {
		if math.IsInf(current, 0) {
			return nil, fmt.Errorf("value %d is infinite", i)
		}
		switch {
		case math.IsNaN(current):
		case !math.IsNaN(value):
			value = current/float64(length) + (1-1/float64(length))*value
		default:
			sum += current
			if !finite(sum) {
				return nil, fmt.Errorf("seed sum overflows at value %d", i)
			}
			count++
			if count == length {
				value = sum / float64(length)
			}
		}
		out[i] = value
	}
	return out, nil
}

// TrueRange calculates ta.tr. The first bar is high-low when handleFirst is
// true and NaN otherwise. All three input series must have equal lengths.
func TrueRange(high, low, close []float64, handleFirst bool) ([]float64, error) {
	if len(high) != len(low) || len(high) != len(close) {
		return nil, fmt.Errorf("high, low and close lengths differ: %d, %d, %d",
			len(high), len(low), len(close))
	}
	out := missingValues(len(close))
	for i := range close {
		if !finite(high[i]) || !finite(low[i]) || !finite(close[i]) {
			return nil, fmt.Errorf("bar %d contains a non-finite price", i)
		}
		if low[i] > high[i] || close[i] < low[i] || close[i] > high[i] {
			return nil, fmt.Errorf("bar %d has invalid OHLC bounds", i)
		}
		switch {
		case i > 0:
			out[i] = math.Max(high[i]-low[i],
				math.Max(math.Abs(high[i]-close[i-1]), math.Abs(low[i]-close[i-1])))
		case handleFirst:
			out[i] = high[i] - low[i]
		}
		if !finiteOrNaN(out[i]) {
			return nil, fmt.Errorf("bar %d true range is not finite", i)
		}
	}
	return out, nil
}

// ATR returns Wilder's moving average of true range with the first bar handled
// as high-low. Values remain NaN until the seed window is complete.
func ATR(high, low, close []float64, length int) ([]float64, error) {
	if length < 1 {
		return nil, fmt.Errorf("ATR length must be positive: %d", length)
	}
	tr, err := TrueRange(high, low, close, true)
	if err != nil {
		return nil, err
	}
	return WilderMovingAverage(tr, length)
}

func missingValues(length int) []float64 {
	out := make([]float64, length)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func finiteOrNaN(value float64) bool {
	return math.IsNaN(value) || finite(value)
}
