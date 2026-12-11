package trend

import (
	"fmt"
	"math"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/volatility"
)

// DMI returns Wilder's positive directional indicator, negative directional
// indicator and ADX. A zero true range retains the previous DI values, matching
// the source implementation's missing-value behavior.
func DMI(high, low, close []float64, diLength, adxSmoothing int) (plusDI, minusDI, adx []float64, err error) {
	if err := validateDMIInput(high, low, close, diLength, adxSmoothing); err != nil {
		return nil, nil, nil, err
	}
	plusDM, minusDM := directionalMovement(high, low)
	tr, err := volatility.TrueRange(high, low, close, false)
	if err != nil {
		return nil, nil, nil, err
	}
	averageTR, err := volatility.WilderMovingAverage(tr, diLength)
	if err != nil {
		return nil, nil, nil, err
	}
	averagePlus, err := volatility.WilderMovingAverage(plusDM, diLength)
	if err != nil {
		return nil, nil, nil, err
	}
	averageMinus, err := volatility.WilderMovingAverage(minusDM, diLength)
	if err != nil {
		return nil, nil, nil, err
	}
	plusDI, minusDI, dx, err := directionalIndicators(averageTR, averagePlus, averageMinus)
	if err != nil {
		return nil, nil, nil, err
	}
	adx, err = volatility.WilderMovingAverage(dx, adxSmoothing)
	if err != nil {
		return nil, nil, nil, err
	}
	for i := range adx {
		adx[i] *= 100
	}
	return plusDI, minusDI, adx, nil
}

func validateDMIInput(high, low, close []float64, diLength, adxSmoothing int) error {
	if len(high) != len(low) || len(high) != len(close) {
		return fmt.Errorf("high, low and close lengths differ: %d, %d, %d",
			len(high), len(low), len(close))
	}
	if diLength < 1 || adxSmoothing < 1 {
		return fmt.Errorf("DMI lengths must be positive: DI=%d ADX=%d", diLength, adxSmoothing)
	}
	for i := range close {
		if !finite(high[i]) || !finite(low[i]) || !finite(close[i]) ||
			low[i] > high[i] || close[i] < low[i] || close[i] > high[i] {
			return fmt.Errorf("bar %d has invalid OHLC values", i)
		}
	}
	return nil
}

func directionalMovement(high, low []float64) ([]float64, []float64) {
	plusDM := make([]float64, len(high))
	minusDM := make([]float64, len(high))
	for i := range high {
		if i == 0 {
			plusDM[i], minusDM[i] = math.NaN(), math.NaN()
			continue
		}
		up, down := high[i]-high[i-1], low[i-1]-low[i]
		if up > down && up > 0 {
			plusDM[i] = up
		}
		if down > up && down > 0 {
			minusDM[i] = down
		}
	}
	return plusDM, minusDM
}

func directionalIndicators(averageTR, averagePlus, averageMinus []float64) ([]float64, []float64, []float64, error) {
	plusDI := make([]float64, len(averageTR))
	minusDI := make([]float64, len(averageTR))
	dx := make([]float64, len(averageTR))
	lastPlus, lastMinus := math.NaN(), math.NaN()
	for i := range averageTR {
		if averageTR[i] > 0 && !math.IsNaN(averagePlus[i]) && !math.IsNaN(averageMinus[i]) {
			lastPlus = (averagePlus[i] / averageTR[i]) * 100
			lastMinus = (averageMinus[i] / averageTR[i]) * 100
			if !finite(lastPlus) || !finite(lastMinus) {
				return nil, nil, nil, fmt.Errorf("DMI at bar %d produced a non-finite directional indicator", i)
			}
		}
		plusDI[i], minusDI[i] = lastPlus, lastMinus
		sum := lastPlus + lastMinus
		if sum == 0 {
			sum = 1
		}
		dx[i] = math.Abs(lastPlus-lastMinus) / sum
	}
	return plusDI, minusDI, dx, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
