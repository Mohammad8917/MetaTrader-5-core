// Package levels groups confirmed swings into nearby support and resistance
// zones.
package levels

import (
	"fmt"
	"math"
	"sort"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/analysis/swings"
)

const levelToleranceATR = 0.3

// Kind describes the role of a price level relative to the current price.
type Kind string

const (
	KindSupport    Kind = "support"
	KindResistance Kind = "resistance"
)

// Zone is a cluster of swing prices, with its touch count and distance from
// the current price measured in ATR.
type Zone struct {
	Kind        Kind
	Price       float64
	Low         float64
	High        float64
	Touches     int
	LastTouch   int
	DistanceATR float64
}

type cluster struct {
	sum, low, high float64
	touches        int
	lastIndex      int
}

// Detect clusters confirmed swing points within 0.3 ATR of the current
// cluster mean. Levels below price are support; levels at or above price are
// resistance. Repeatedly touched clusters are preferred, and each side is
// limited to perSide zones nearest to price.
func Detect(points []swings.Swing, atr, price float64, lastIndex, perSide int) ([]Zone, error) {
	if err := validateDetectionInputs(points, atr, price, lastIndex, perSide); err != nil {
		return nil, err
	}
	if len(points) == 0 {
		return []Zone{}, nil
	}

	clusters, err := buildClusters(points, atr)
	if err != nil {
		return nil, err
	}
	zones, err := classifyClusters(clusters, price, atr, lastIndex)
	if err != nil {
		return nil, err
	}
	return selectZones(zones, perSide), nil
}

func validateDetectionInputs(points []swings.Swing, atr, price float64, lastIndex, perSide int) error {
	switch {
	case !finite(atr) || atr <= 0:
		return fmt.Errorf("ATR must be finite and positive: %v", atr)
	case !finite(price):
		return fmt.Errorf("price must be finite: %v", price)
	case lastIndex < 0:
		return fmt.Errorf("last candle index must be non-negative: %d", lastIndex)
	case perSide < 1:
		return fmt.Errorf("per-side level limit must be positive: %d", perSide)
	}
	for i, point := range points {
		if point.Index < 0 || point.Index > lastIndex {
			return fmt.Errorf("swing %d has invalid index %d", i, point.Index)
		}
		if !finite(point.Price) {
			return fmt.Errorf("swing %d has non-finite price", i)
		}
	}
	return nil
}

func buildClusters(points []swings.Swing, atr float64) ([]cluster, error) {
	sorted := append([]swings.Swing(nil), points...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Price < sorted[j].Price
	})
	clusters := make([]cluster, 0, len(sorted))
	for _, point := range sorted {
		if joinsLastCluster(clusters, point.Price, atr) {
			if err := addClusterPoint(&clusters[len(clusters)-1], point); err != nil {
				return nil, err
			}
			continue
		}
		clusters = append(clusters, cluster{
			sum: point.Price, low: point.Price, high: point.Price,
			touches: 1, lastIndex: point.Index,
		})
	}
	return clusters, nil
}

func joinsLastCluster(clusters []cluster, price, atr float64) bool {
	if len(clusters) == 0 {
		return false
	}
	last := clusters[len(clusters)-1]
	mean := last.sum / float64(last.touches)
	return price-mean <= levelToleranceATR*atr
}

func addClusterPoint(current *cluster, point swings.Swing) error {
	nextSum := current.sum + point.Price
	if !finite(nextSum) {
		return fmt.Errorf("level cluster ending at swing %d overflows its price sum", point.Index)
	}
	current.sum = nextSum
	current.high = point.Price
	current.touches++
	if point.Index > current.lastIndex {
		current.lastIndex = point.Index
	}
	return nil
}

func classifyClusters(clusters []cluster, price, atr float64, lastIndex int) ([]Zone, error) {
	zones := make([]Zone, 0, len(clusters))
	for _, current := range clusters {
		zone, err := classifyCluster(current, price, atr, lastIndex)
		if err != nil {
			return nil, err
		}
		zones = append(zones, zone)
	}
	return zones, nil
}

func classifyCluster(current cluster, price, atr float64, lastIndex int) (Zone, error) {
	mean := current.sum / float64(current.touches)
	distance := (mean - price) / atr
	if !finite(mean) || !finite(distance) {
		return Zone{}, fmt.Errorf("level cluster ending at swing %d has non-finite measurements", current.lastIndex)
	}
	kind := KindResistance
	if mean < price {
		kind = KindSupport
	}
	return Zone{
		Kind: kind, Price: mean, Low: current.low, High: current.high,
		Touches: current.touches, LastTouch: lastIndex - current.lastIndex,
		DistanceATR: distance,
	}, nil
}

func selectZones(zones []Zone, perSide int) []Zone {
	sortNearest(zones)
	chosen := make([]Zone, 0, perSide*2)
	for _, kind := range []Kind{KindSupport, KindResistance} {
		side := selectSide(zones, kind, perSide)
		chosen = append(chosen, side...)
	}
	sortNearest(chosen)
	return chosen
}

func selectSide(zones []Zone, kind Kind, perSide int) []Zone {
	var strong, weak []Zone
	for _, zone := range zones {
		if zone.Kind != kind {
			continue
		}
		if isStrong(zone) {
			strong = append(strong, zone)
		} else {
			weak = append(weak, zone)
		}
	}
	side := strong
	for _, zone := range weak {
		if len(side) >= 2 {
			break
		}
		side = append(side, zone)
	}
	sortNearest(side)
	if len(side) > perSide {
		side = side[:perSide]
	}
	return side
}

func sortNearest(zones []Zone) {
	sort.SliceStable(zones, func(i, j int) bool {
		return math.Abs(zones[i].DistanceATR) < math.Abs(zones[j].DistanceATR)
	})
}

// RoundLevels returns nearby psychological price levels using the next lower
// power-of-ten step and its half-step, sorted from low to high.
func RoundLevels(price float64) ([]float64, error) {
	if math.IsNaN(price) || math.IsInf(price, 0) {
		return nil, fmt.Errorf("price must be finite: %v", price)
	}
	if price <= 0 {
		return []float64{}, nil
	}
	step := math.Pow(10, math.Floor(math.Log10(price))-1)
	if !finite(step) || step <= 0 || step/2 <= 0 || price < step {
		return nil, fmt.Errorf("round-level step is not representable for price %v", price)
	}
	found := make([]float64, 0, 4)
	for _, size := range []float64{step, step / 2} {
		ratio := price / size
		below := math.Floor(ratio) * size
		for _, level := range []float64{below, below + size} {
			levelRatio := level / size
			if !finite(level) || !finite(levelRatio) {
				continue
			}
			level = math.Round(levelRatio) * size
			duplicate := false
			for _, existing := range found {
				if math.Abs(existing-level) < size/1e6 {
					duplicate = true
					break
				}
			}
			if !duplicate {
				found = append(found, level)
			}
		}
	}
	sort.Float64s(found)
	return found, nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
