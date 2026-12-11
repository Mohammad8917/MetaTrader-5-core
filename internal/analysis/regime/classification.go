// Package regime classifies market conditions from caller-supplied metrics.
package regime

import "math"

// Method identifies the metric used to classify a market regime.
type Method string

const (
	MethodER    Method = "er"
	MethodADX   Method = "adx"
	MethodHurst Method = "hurst"
)

// State is the result of market-regime classification.
type State string

const (
	StateUnknown State = "unknown"
	StateTrend   State = "trend"
	StateRange   State = "range"
)

// Classify applies the XTrader threshold semantics: ER and ADX are trending
// at or above the threshold; Hurst is trending strictly above it. Unknown or
// invalid inputs produce StateUnknown rather than a favorable classification.
func Classify(method Method, value, threshold float64) State {
	if !finite(value) || !finite(threshold) || threshold <= 0 {
		return StateUnknown
	}
	switch method {
	case MethodER:
		if threshold > 1 || value < 0 || value > 1 {
			return StateUnknown
		}
	case MethodADX:
		if threshold > 100 || value < 0 || value > 100 {
			return StateUnknown
		}
	case MethodHurst:
		if threshold >= 1 {
			return StateUnknown
		}
	default:
		return StateUnknown
	}
	trending := value >= threshold
	if method == MethodHurst {
		trending = value > threshold
	}
	if trending {
		return StateTrend
	}
	return StateRange
}

// EfficiencyRatio returns Kaufman's efficiency ratio for each close. The
// first length values are NaN; a flat path has ratio zero. It is the net
// absolute move divided by the sum of absolute bar-to-bar moves.
func EfficiencyRatio(closes []float64, length int) []float64 {
	out := missing(len(closes))
	if length <= 0 {
		return out
	}
	for i := length; i < len(closes); i++ {
		var path float64
		valid := true
		for j := i - length + 1; j <= i; j++ {
			if !finite(closes[j]) || !finite(closes[j-1]) {
				valid = false
				break
			}
			path += math.Abs(closes[j] - closes[j-1])
		}
		net := math.Abs(closes[i] - closes[i-length])
		switch {
		case !valid || !finite(path) || !finite(net):
		case path == 0:
			out[i] = 0
		default:
			out[i] = net / path
		}
	}
	return out
}

// HurstExponent estimates persistence by the small-sample-corrected
// rescaled-range method used by XTrader. It returns NaN for invalid prices or
// fewer than two usable sub-period sizes.
func HurstExponent(closes []float64) float64 {
	returns, valid := logReturns(closes)
	if !valid {
		return math.NaN()
	}
	xs, ys := rescaledRangeScales(returns)
	if len(xs) < 2 {
		return math.NaN()
	}
	value := regressionSlope(xs, ys)
	if !finite(value) {
		return math.NaN()
	}
	return value
}

func logReturns(closes []float64) ([]float64, bool) {
	returns := make([]float64, 0, len(closes))
	for i := 1; i < len(closes); i++ {
		if !finite(closes[i]) || !finite(closes[i-1]) || closes[i] <= 0 || closes[i-1] <= 0 {
			return nil, false
		}
		returns = append(returns, math.Log(closes[i])-math.Log(closes[i-1]))
	}
	return returns, true
}

func rescaledRangeScales(returns []float64) ([]float64, []float64) {
	var xs, ys []float64
	n := len(returns)
	for size := 8; size <= n/2; size *= 2 {
		var sum float64
		var count int
		for end := n; end-size >= 0; end -= size {
			ratio, usable := rescaledRange(returns[end-size:end], size)
			if !usable {
				continue
			}
			sum += ratio
			count++
		}
		if count > 0 && sum > 0 && finite(sum) {
			xs = append(xs, math.Log(float64(size)))
			ys = append(ys, math.Log(sum/float64(count))-math.Log(expectedRS(size)))
		}
	}
	return xs, ys
}

func rescaledRange(chunk []float64, size int) (float64, bool) {
	var mean float64
	for _, value := range chunk {
		mean += value
	}
	mean /= float64(size)
	var cumulative, high, low, variance float64
	for k, value := range chunk {
		cumulative += value - mean
		if k == 0 || cumulative > high {
			high = cumulative
		}
		if k == 0 || cumulative < low {
			low = cumulative
		}
		variance += (value - mean) * (value - mean)
	}
	deviation := math.Sqrt(variance / float64(size))
	if deviation == 0 || !finite(deviation) {
		return 0, false
	}
	return (high - low) / deviation, true
}

func regressionSlope(xs, ys []float64) float64 {
	var meanX, meanY float64
	for i := range xs {
		meanX += xs[i]
		meanY += ys[i]
	}
	meanX /= float64(len(xs))
	meanY /= float64(len(xs))
	var covariance, variance float64
	for i := range xs {
		covariance += (xs[i] - meanX) * (ys[i] - meanY)
		variance += (xs[i] - meanX) * (xs[i] - meanX)
	}
	return 0.5 + covariance/variance
}

func expectedRS(n int) float64 {
	size := float64(n)
	var sum float64
	for i := 1; i < n; i++ {
		sum += math.Sqrt((size - float64(i)) / float64(i))
	}
	var gammaRatio float64
	if n <= 340 {
		a, _ := math.Lgamma((size - 1) / 2)
		b, _ := math.Lgamma(size / 2)
		gammaRatio = math.Exp(a-b) / math.Sqrt(math.Pi)
	} else {
		gammaRatio = 1 / math.Sqrt(size*math.Pi/2)
	}
	return gammaRatio * sum
}

func missing(length int) []float64 {
	out := make([]float64, length)
	for i := range out {
		out[i] = math.NaN()
	}
	return out
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
