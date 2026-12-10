// Package metrics reconstructs backtest trades and computes equity statistics.
package metrics

import (
	"math"
	"slices"
	"time"

	"github.com/Mohammad8917/MetaTrader-5/internal/contracts"
)

const MaxEquityPoints = 2000

const (
	ReasonMarket     = "market"
	ReasonLimit      = "limit"
	ReasonStopEntry  = "stop_entry"
	ReasonStopLoss   = "stop_loss"
	ReasonTakeProfit = "take_profit"
)

// Trade is a position rebuilt from filled orders, from flat to flat.
type Trade struct {
	Symbol      string
	Side        contracts.OrderSide
	Quantity    float64
	OpenedAt    int64
	ClosedAt    int64
	Entry       float64
	Exit        float64
	Gross       float64
	Fees        float64
	Net         float64
	EntryReason string
	ExitReason  string
}

// OpenPosition is the remaining state of a position after the last fill.
type OpenPosition struct {
	Symbol      string
	Side        contracts.OrderSide
	Quantity    float64
	Peak        float64
	EntryValue  float64
	EntryUnits  float64
	ExitValue   float64
	ExitUnits   float64
	Gross       float64
	Fees        float64
	OpenedAt    int64
	EntryReason string
}

// Point is an equity observation, timestamped in Unix seconds.
type Point struct {
	Time  int64
	Value float64
}

// EntryReason maps an entry order type to the reason shown in a report.
func EntryReason(order contracts.Order) string {
	switch order.Type {
	case contracts.OrderTypeLimit, contracts.OrderTypeLimitMaker:
		return ReasonLimit
	case contracts.OrderTypeStopLoss, contracts.OrderTypeStopLossLimit:
		return ReasonStopEntry
	default:
		return ReasonMarket
	}
}

// ExitReason honors an explicit backtest-generated reason before inferring it
// from the order type.
func ExitReason(order contracts.Order, own map[int64]string) string {
	if reason, ok := own[order.ID]; ok {
		return reason
	}
	switch order.Type {
	case contracts.OrderTypeStopLoss, contracts.OrderTypeStopLossLimit:
		return ReasonStopLoss
	case contracts.OrderTypeLimitMaker, contracts.OrderTypeTakeProfit, contracts.OrderTypeTakeProfitLimit:
		return ReasonTakeProfit
	case contracts.OrderTypeLimit:
		return ReasonLimit
	default:
		return ReasonMarket
	}
}

// ReconstructTrades sorts fills by update time and ID, nets reductions against
// open positions, records completed trades at flat, and returns any remaining
// positions. A reversal closes the prior side and opens the excess on the new
// side. Trades closed before from are not included.
func ReconstructTrades(orders []contracts.Order, from time.Time, ownExitReasons map[int64]string) ([]Trade, map[string]*OpenPosition) {
	sorted := slices.Clone(orders)
	slices.SortStableFunc(sorted, func(a, b contracts.Order) int {
		if comparison := a.UpdatedAt.Compare(b.UpdatedAt); comparison != 0 {
			return comparison
		}
		switch {
		case a.ID < b.ID:
			return -1
		case a.ID > b.ID:
			return 1
		default:
			return 0
		}
	})
	positions := make(map[string]*OpenPosition)
	var closed []Trade
	for _, order := range sorted {
		if order.Status != contracts.OrderStatusFilled ||
			(order.Side != contracts.OrderSideBuy && order.Side != contracts.OrderSideSell) ||
			order.Symbol == "" ||
			!finite(order.Quantity) || !finite(order.Price) || !finite(order.Fee) ||
			order.Quantity <= 0 || order.Price <= 0 {
			continue
		}
		remaining := order.Quantity
		feePerUnit := order.Fee / order.Quantity
		position := positions[order.Symbol]
		if position != nil && position.Side != order.Side {
			units := math.Min(remaining, position.Quantity)
			average := position.EntryValue / position.EntryUnits
			sign := 1.0
			if position.Side == contracts.OrderSideSell {
				sign = -1
			}
			position.Gross += sign * (order.Price - average) * units
			position.Fees += feePerUnit * units
			position.ExitValue += order.Price * units
			position.ExitUnits += units
			position.Quantity -= units
			remaining -= units
			if position.Quantity <= position.Peak*1e-9 {
				if !order.UpdatedAt.Before(from) {
					closed = append(closed, Trade{
						Symbol: order.Symbol, Side: position.Side, Quantity: position.Peak,
						OpenedAt: position.OpenedAt, ClosedAt: order.UpdatedAt.Unix(),
						Entry: average, Exit: position.ExitValue / position.ExitUnits,
						Gross: position.Gross, Fees: position.Fees, Net: position.Gross - position.Fees,
						EntryReason: position.EntryReason, ExitReason: ExitReason(order, ownExitReasons),
					})
				}
				delete(positions, order.Symbol)
				position = nil
			}
		}
		if remaining <= order.Quantity*1e-9 {
			continue
		}
		if position == nil {
			position = &OpenPosition{
				Symbol: order.Symbol, Side: order.Side, OpenedAt: order.UpdatedAt.Unix(),
				EntryReason: EntryReason(order),
			}
			positions[order.Symbol] = position
		}
		position.Quantity += remaining
		position.Peak = math.Max(position.Peak, position.Quantity)
		position.EntryValue += order.Price * remaining
		position.EntryUnits += remaining
		position.Fees += feePerUnit * remaining
	}
	return closed, positions
}

// DownsampleEquity keeps at most MaxEquityPoints observations evenly spaced,
// always retaining the first and last point.
func DownsampleEquity(points []Point) []Point {
	if len(points) <= MaxEquityPoints {
		return points
	}
	step := float64(len(points)-1) / float64(MaxEquityPoints-1)
	kept := make([]Point, 0, MaxEquityPoints)
	for i := range MaxEquityPoints {
		kept = append(kept, points[int(math.Round(float64(i)*step))])
	}
	return kept
}

// Drawdown returns the largest absolute fall from a prior equity peak and
// that fall as a fraction of the peak.
func Drawdown(points []Point) (absolute, fraction float64) {
	peak := math.Inf(-1)
	for _, point := range points {
		peak = math.Max(peak, point.Value)
		if fall := peak - point.Value; fall > absolute {
			absolute = fall
			if peak > 0 {
				fraction = fall / peak
			}
		}
	}
	return absolute, fraction
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
