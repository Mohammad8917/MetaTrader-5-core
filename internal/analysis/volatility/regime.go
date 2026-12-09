package volatility

import "math"

// ATRPercentile returns the percentage of the preceding window ATR values
// strictly below the latest ATR. It returns NaN until a complete, finite,
// non-negative window is available.
func ATRPercentile(values []float64, window int) float64 {
	n := len(values)
	if window < 1 || n < window+1 {
		return math.NaN()
	}
	current := values[n-1]
	if !finiteNonNegative(current) {
		return math.NaN()
	}
	below := 0
	for i := n - 1 - window; i < n-1; i++ {
		if !finiteNonNegative(values[i]) {
			return math.NaN()
		}
		if values[i] < current {
			below++
		}
	}
	return float64(below) / float64(window) * 100
}

func finiteNonNegative(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0) && value >= 0
}
