// Package metrics reconstructs backtest trades and computes equity statistics.
package metrics

import (
	"math"
	"slices"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

const MaxEquityPoints = 2000

const (
	ReasonMarket     = "market"
	ReasonLimit      = "limit"
	ReasonStopEntry  = "stop_entry"
	ReasonStopLoss   = "stop_loss"
	ReasonTakeProfit = "take_profit"
	ReasonCloseBy    = "close_by"
	ReasonStopOut    = "stop_out"
)

// Trade is a position rebuilt from filled orders, from flat to flat.
type Trade struct {
	PositionID  uint64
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
	PositionID          uint64
	Symbol              string
	Side                contracts.OrderSide
	Quantity            float64
	Peak                float64
	EntryValue          float64
	EntryUnits          float64
	RemainingEntryValue float64
	RemainingEntryUnits float64
	ExitValue           float64
	ExitUnits           float64
	Gross               float64
	Fees                float64
	OpenedAt            int64
	EntryReason         string
}

// Point is an equity observation, timestamped in Unix seconds.
type Point struct {
	Time  int64
	Value float64
}

// EntryReason maps an entry order type to the reason shown in a report.
func EntryReason(order contracts.Order) string {
	switch order.Type {
	case contracts.OrderTypeLimit, contracts.OrderTypeLimitMaker,
		contracts.OrderTypeBuyLimit, contracts.OrderTypeSellLimit:
		return ReasonLimit
	case contracts.OrderTypeStopLoss, contracts.OrderTypeStopLossLimit,
		contracts.OrderTypeBuyStop, contracts.OrderTypeSellStop,
		contracts.OrderTypeBuyStopLimit, contracts.OrderTypeSellStopLimit:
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
	case contracts.OrderTypeBuyLimit, contracts.OrderTypeSellLimit, contracts.OrderTypeLimit:
		return ReasonLimit
	case contracts.OrderTypeCloseBy:
		return ReasonCloseBy
	default:
		return ReasonMarket
	}
}

// ReconstructTrades sorts fills by update time and ID, nets reductions against
// open positions, records completed trades at flat, and returns any remaining
// positions. A reversal closes the prior side and opens the excess on the new
// side. Trades closed before from are not included.
// ReconstructTrades preserves the legacy XTrader order-only, symbol-keyed
// reconstruction API. It does not model MT5 hedging or deal-level execution;
// MT5 callers must use ReconstructDealsValidated with the detected account margin mode.
// Deprecated: use ReconstructDealsValidated for MT5 order/deal/position history.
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
		if trade, ok := applyLegacyOrder(positions, order, from, ownExitReasons); ok {
			closed = append(closed, trade)
		}
	}
	return closed, positions
}

func applyLegacyOrder(
	positions map[string]*OpenPosition,
	order contracts.Order,
	from time.Time,
	ownExitReasons map[int64]string,
) (Trade, bool) {
	if !validLegacyOrder(order) {
		return Trade{}, false
	}
	remaining := order.Quantity
	position := positions[order.Symbol]
	var closed Trade
	if position != nil && position.Side != order.Side {
		var fullyClosed bool
		remaining, closed, fullyClosed = reduceLegacyPosition(
			position, order, remaining, from, ownExitReasons,
		)
		if fullyClosed {
			delete(positions, order.Symbol)
			position = nil
		}
	}
	if remaining <= order.Quantity*1e-9 {
		return closed, closed.Symbol != ""
	}
	if position == nil {
		position = &OpenPosition{
			Symbol: order.Symbol, Side: order.Side, OpenedAt: order.UpdatedAt.Unix(),
			EntryReason: EntryReason(order),
		}
		positions[order.Symbol] = position
	}
	addLegacyEntry(position, order, remaining)
	return closed, closed.Symbol != ""
}

func validLegacyOrder(order contracts.Order) bool {
	return order.Status == contracts.OrderStatusFilled &&
		(order.Side == contracts.OrderSideBuy || order.Side == contracts.OrderSideSell) &&
		order.Symbol != "" &&
		finite(order.Quantity) && finite(order.Price) && finite(order.Fee) &&
		order.Quantity > 0 && order.Price > 0
}

func reduceLegacyPosition(
	position *OpenPosition,
	order contracts.Order,
	remaining float64,
	from time.Time,
	ownExitReasons map[int64]string,
) (float64, Trade, bool) {
	units := math.Min(remaining, position.Quantity)
	average := position.EntryValue / position.EntryUnits
	sign := 1.0
	if position.Side == contracts.OrderSideSell {
		sign = -1
	}
	position.Gross += sign * (order.Price - average) * units
	position.Fees += (order.Fee / order.Quantity) * units
	position.ExitValue += order.Price * units
	position.ExitUnits += units
	position.Quantity -= units
	remaining -= units
	if !(position.Quantity <= position.Peak*1e-9) {
		return remaining, Trade{}, false
	}
	if order.UpdatedAt.Before(from) {
		return remaining, Trade{}, true
	}
	return remaining, Trade{
		Symbol: order.Symbol, Side: position.Side, Quantity: position.Peak,
		OpenedAt: position.OpenedAt, ClosedAt: order.UpdatedAt.Unix(),
		Entry: average, Exit: position.ExitValue / position.ExitUnits,
		Gross: position.Gross, Fees: position.Fees, Net: position.Gross - position.Fees,
		EntryReason: position.EntryReason, ExitReason: ExitReason(order, ownExitReasons),
	}, true
}

func addLegacyEntry(position *OpenPosition, order contracts.Order, remaining float64) {
	position.Quantity += remaining
	position.Peak = math.Max(position.Peak, position.Quantity)
	position.EntryValue += order.Price * remaining
	position.EntryUnits += remaining
	position.Fees += (order.Fee / order.Quantity) * remaining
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

// ReconstructDeals rebuilds independent MT5 positions from execution deals.
// Netting accounts may have only one active position per symbol; hedging
// accounts may hold multiple positions, including opposite sides, per symbol.
// PositionID is the stable MT5 position identifier. An INOUT reversal closes
// the old trade segment and starts a new segment under the same identifier.
// Gross uses broker-reported DEAL_PROFIT in account currency. Entry and exit
// prices remain volume-weighted descriptive fields, not a substitute for P&L.
//
// ReconstructDeals is the permissive compatibility API: it does not validate
// DEAL_TICKET identity and silently ignores malformed trading transitions.
// MT5 history ingestion must use ReconstructDealsValidated.
func ReconstructDeals(mode contracts.AccountMarginMode, deals []contracts.Deal, from time.Time) ([]Trade, map[uint64]*OpenPosition) {
	positions := make(map[uint64]*OpenPosition)
	if !mode.IsValid() {
		return nil, positions
	}
	sorted := slices.Clone(deals)
	slices.SortStableFunc(sorted, func(a, b contracts.Deal) int {
		if comparison := a.ExecutedAt.Compare(b.ExecutedAt); comparison != 0 {
			return comparison
		}
		switch {
		case a.Ticket < b.Ticket:
			return -1
		case a.Ticket > b.Ticket:
			return 1
		default:
			return 0
		}
	})
	var closed []Trade
	handledCloseBy := make([]bool, len(sorted))
	for dealIndex, deal := range sorted {
		if handledCloseBy[dealIndex] {
			continue
		}
		if deal.Entry == contracts.DealEntryOutBy {
			handledCloseBy[dealIndex] = true
			pairIndex, pairTrades := applyDealEntryOutBy(mode, positions, sorted, dealIndex, from)
			if pairIndex >= 0 {
				handledCloseBy[pairIndex] = true
			}
			closed = append(closed, pairTrades...)
			continue
		}
		if trade, ok := applyDealTransition(mode, positions, deal, from); ok {
			closed = append(closed, trade)
		}
	}
	return closed, positions
}

func applyDealEntryOutBy(
	mode contracts.AccountMarginMode,
	positions map[uint64]*OpenPosition,
	deals []contracts.Deal,
	index int,
	from time.Time,
) (int, []Trade) {
	if mode != contracts.AccountMarginModeRetailHedging {
		return -1, nil
	}
	pairIndex := findCloseByPair(deals, index)
	if pairIndex < 0 {
		return -1, nil
	}
	trades, ok := applyCloseByPair(positions, deals[index], deals[pairIndex], from)
	if !ok {
		return pairIndex, nil
	}
	return pairIndex, trades
}

func applyDealTransition(
	mode contracts.AccountMarginMode,
	positions map[uint64]*OpenPosition,
	deal contracts.Deal,
	from time.Time,
) (Trade, bool) {
	if !validDealInput(deal) {
		return Trade{}, false
	}
	cost := deal.Commission + deal.Fee - deal.Swap
	if !finite(cost) {
		return Trade{}, false
	}
	position := positions[deal.PositionID]
	switch deal.Entry {
	case contracts.DealEntryIn:
		if !applyDealEntryIn(mode, positions, deal, cost) {
			return Trade{}, false
		}
	case contracts.DealEntryOut:
		trade, done := applyDealEntryOut(position, deal, cost, from)
		if done {
			delete(positions, deal.PositionID)
			return trade, trade.Symbol != ""
		}
	case contracts.DealEntryInOut:
		trade, accepted := applyDealEntryInOut(mode, positions, position, deal, from)
		if accepted {
			return trade, trade.Symbol != ""
		}
	}
	return Trade{}, false
}

// applyDealEntryOut applies one reduction deal without changing state when it
// is invalid. The bool reports whether the position was fully closed.
func applyDealEntryOut(
	position *OpenPosition,
	deal contracts.Deal,
	cost float64,
	from time.Time,
) (Trade, bool) {
	trade, closed, _ := applyDealEntryOutDetailed(position, deal, cost, from)
	return trade, closed
}

// applyDealEntryOutDetailed separates acceptance from full closure so strict
// reconstruction can report rejected transitions without misclassifying a
// valid partial close as rejected.
func applyDealEntryOutDetailed(
	position *OpenPosition,
	deal contracts.Deal,
	cost float64,
	from time.Time,
) (Trade, bool, bool) {
	if position == nil || position.Symbol != deal.Symbol ||
		position.Side == deal.Side || deal.Volume > position.Quantity+position.Peak*1e-9 {
		return Trade{}, false, false
	}
	if !validDealClose(position, deal.Volume, deal.Price, deal.Profit, cost) {
		return Trade{}, false, false
	}
	trade, closed := closeDealPosition(
		position, deal.Volume, deal.Price, deal.Profit, cost,
		dealExitReason(deal.Reason, "deal_out"), deal.ExecutedAt, from,
	)
	return trade, closed, true
}

// applyDealEntryInOut applies a netting reversal atomically. All calculations
// and validations complete before the old position is mutated or replaced.
func applyDealEntryInOut(
	mode contracts.AccountMarginMode,
	positions map[uint64]*OpenPosition,
	position *OpenPosition,
	deal contracts.Deal,
	from time.Time,
) (Trade, bool) {
	if !mode.IsNetting() || position == nil || position.Symbol != deal.Symbol ||
		position.Side == deal.Side || deal.Volume <= position.Quantity+position.Peak*1e-9 {
		return Trade{}, false
	}
	oldQuantity := position.Quantity
	remaining := deal.Volume - oldQuantity
	tradeCosts := deal.Commission + deal.Fee
	oldCost := tradeCosts*(oldQuantity/deal.Volume) - deal.Swap
	remainingCost := tradeCosts * (remaining / deal.Volume)
	remainingValue := deal.Price * remaining
	if !finite(oldCost) || !finite(remainingCost) || !finite(remainingValue) {
		return Trade{}, false
	}
	if remaining > deal.Volume*1e-9 && hasActiveSymbolPosition(positions, deal.Symbol, deal.PositionID) {
		return Trade{}, false
	}
	if !validDealClose(position, oldQuantity, deal.Price, deal.Profit, oldCost) {
		return Trade{}, false
	}
	trade, _ := closeDealPosition(
		position, oldQuantity, deal.Price, deal.Profit, oldCost,
		dealExitReason(deal.Reason, "deal_inout"), deal.ExecutedAt, from,
	)
	delete(positions, deal.PositionID)
	if remaining > deal.Volume*1e-9 {
		positions[deal.PositionID] = &OpenPosition{
			PositionID: deal.PositionID, Symbol: deal.Symbol, Side: deal.Side,
			Quantity: remaining, Peak: remaining, EntryValue: remainingValue,
			EntryUnits: remaining, RemainingEntryValue: remainingValue,
			RemainingEntryUnits: remaining, Fees: remainingCost,
			OpenedAt: deal.ExecutedAt.Unix(), EntryReason: "deal_inout",
		}
	}
	return trade, true
}

// applyDealEntryIn applies one entry deal to its position.
// It returns false when the deal must be ignored.
func applyDealEntryIn(
	mode contracts.AccountMarginMode,
	positions map[uint64]*OpenPosition,
	deal contracts.Deal,
	cost float64,
) bool {
	position := positions[deal.PositionID]
	isNewPosition := position == nil
	if position != nil {
		if position.Symbol != deal.Symbol || position.Side != deal.Side {
			return false
		}
	} else {
		if mode.IsNetting() && hasActiveSymbolPosition(positions, deal.Symbol, deal.PositionID) {
			return false
		}
		position = &OpenPosition{
			PositionID: deal.PositionID, Symbol: deal.Symbol, Side: deal.Side,
			OpenedAt: deal.ExecutedAt.Unix(), EntryReason: "deal_in",
		}
	}
	quantity := position.Quantity + deal.Volume
	entryValue := position.EntryValue + deal.Price*deal.Volume
	entryUnits := position.EntryUnits + deal.Volume
	remainingEntryValue := position.RemainingEntryValue + deal.Price*deal.Volume
	remainingEntryUnits := position.RemainingEntryUnits + deal.Volume
	fees := position.Fees + cost
	if !finite(quantity) || !finite(entryValue) || !finite(entryUnits) ||
		!finite(remainingEntryValue) || !finite(remainingEntryUnits) || !finite(fees) {
		return false
	}
	if isNewPosition {
		positions[deal.PositionID] = position
	}
	position.Quantity = quantity
	position.Peak = math.Max(position.Peak, quantity)
	position.EntryValue = entryValue
	position.EntryUnits = entryUnits
	position.RemainingEntryValue = remainingEntryValue
	position.RemainingEntryUnits = remainingEntryUnits
	position.Fees = fees
	return true
}

func validDealInput(deal contracts.Deal) bool {
	return deal.PositionID != 0 && deal.Symbol != "" &&
		(deal.Side == contracts.OrderSideBuy || deal.Side == contracts.OrderSideSell) &&
		(deal.Type == "" ||
			(deal.Type.IsTrading() &&
				((deal.Type == contracts.DealTypeBuy && deal.Side == contracts.OrderSideBuy) ||
					(deal.Type == contracts.DealTypeSell && deal.Side == contracts.OrderSideSell)))) &&
		finite(deal.Volume) && finite(deal.Price) && finite(deal.Profit) &&
		finite(deal.Commission) && finite(deal.Swap) && finite(deal.Fee) &&
		deal.Volume > 0 && deal.Price > 0
}

func findCloseByPair(deals []contracts.Deal, index int) int {
	deal := deals[index]
	if deal.PositionID == 0 || deal.PositionByID == 0 || deal.PositionByID == deal.PositionID {
		return -1
	}
	match := -1
	for candidateIndex, candidate := range deals {
		sameExecution := false
		switch {
		case candidate.OrderTicket != 0 && deal.OrderTicket != 0:
			sameExecution = candidate.OrderTicket == deal.OrderTicket
		case candidate.OrderTicket == 0 && deal.OrderTicket == 0:
			sameExecution = candidate.ExecutedAt.Equal(deal.ExecutedAt)
		}
		if candidateIndex == index || !sameExecution || candidate.Entry != contracts.DealEntryOutBy ||
			candidate.PositionID != deal.PositionByID || candidate.PositionByID != deal.PositionID ||
			candidate.Symbol != deal.Symbol || candidate.Side == deal.Side ||
			!finite(candidate.Volume) || math.Abs(candidate.Volume-deal.Volume) > math.Max(candidate.Volume, deal.Volume)*1e-9 {
			continue
		}
		if match >= 0 {
			return -1
		}
		match = candidateIndex
	}
	return match
}

func applyCloseByPair(positions map[uint64]*OpenPosition, first, second contracts.Deal, from time.Time) ([]Trade, bool) {
	if !validDealInput(first) || !validDealInput(second) ||
		first.Entry != contracts.DealEntryOutBy || second.Entry != contracts.DealEntryOutBy ||
		first.PositionID == second.PositionID ||
		first.PositionByID != second.PositionID || second.PositionByID != first.PositionID ||
		first.Symbol != second.Symbol || first.Side == second.Side ||
		math.Abs(first.Volume-second.Volume) > math.Max(first.Volume, second.Volume)*1e-9 {
		return nil, false
	}
	firstCost := first.Commission + first.Fee - first.Swap
	secondCost := second.Commission + second.Fee - second.Swap
	if !finite(firstCost) || !finite(secondCost) {
		return nil, false
	}
	firstPosition := positions[first.PositionID]
	secondPosition := positions[second.PositionID]
	if firstPosition == nil || secondPosition == nil ||
		firstPosition.Symbol != first.Symbol || secondPosition.Symbol != second.Symbol ||
		firstPosition.Side == secondPosition.Side ||
		firstPosition.Side == first.Side || secondPosition.Side == second.Side ||
		!validDealClose(firstPosition, first.Volume, first.Price, first.Profit, firstCost) ||
		!validDealClose(secondPosition, second.Volume, second.Price, second.Profit, secondCost) {
		return nil, false
	}
	firstCopy, secondCopy := *firstPosition, *secondPosition
	firstTrade, firstClosed := closeDealPosition(&firstCopy, first.Volume, first.Price, first.Profit, firstCost, ReasonCloseBy, first.ExecutedAt, from)
	secondTrade, secondClosed := closeDealPosition(&secondCopy, second.Volume, second.Price, second.Profit, secondCost, ReasonCloseBy, second.ExecutedAt, from)
	if firstClosed {
		delete(positions, first.PositionID)
	} else {
		positions[first.PositionID] = &firstCopy
	}
	if secondClosed {
		delete(positions, second.PositionID)
	} else {
		positions[second.PositionID] = &secondCopy
	}
	var trades []Trade
	if firstTrade.Symbol != "" {
		trades = append(trades, firstTrade)
	}
	if secondTrade.Symbol != "" {
		trades = append(trades, secondTrade)
	}
	return trades, true
}

func hasActiveSymbolPosition(positions map[uint64]*OpenPosition, symbol string, except uint64) bool {
	for id, position := range positions {
		if id != except && position != nil && position.Symbol == symbol && position.Quantity > 0 {
			return true
		}
	}
	return false
}

func validDealClose(position *OpenPosition, volume, price, profit, cost float64) bool {
	if position == nil || position.RemainingEntryUnits <= 0 || volume <= 0 || volume > position.Quantity+position.Peak*1e-9 {
		return false
	}
	average := position.RemainingEntryValue / position.RemainingEntryUnits
	gross := position.Gross + profit
	fees := position.Fees + cost
	exitValue := position.ExitValue + price*volume
	exitUnits := position.ExitUnits + volume
	quantity := position.Quantity - volume
	if !finite(average) || !finite(gross) || !finite(fees) || !finite(exitValue) ||
		!finite(exitUnits) || !finite(quantity) || exitUnits <= 0 {
		return false
	}
	if quantity <= position.Peak*1e-9 {
		return finite(exitValue/exitUnits) && finite(gross-fees)
	}
	return finite(average*quantity) && finite(quantity)
}

func closeDealPosition(position *OpenPosition, volume, price, profit, cost float64, reason string, at, from time.Time) (Trade, bool) {
	if !validDealClose(position, volume, price, profit, cost) {
		return Trade{}, false
	}
	average := position.RemainingEntryValue / position.RemainingEntryUnits
	gross := position.Gross + profit
	fees := position.Fees + cost
	exitValue := position.ExitValue + price*volume
	exitUnits := position.ExitUnits + volume
	quantity := position.Quantity - volume
	position.Gross = gross
	position.Fees = fees
	position.ExitValue = exitValue
	position.ExitUnits = exitUnits
	position.Quantity = quantity
	if position.Quantity > position.Peak*1e-9 {
		position.RemainingEntryValue = average * position.Quantity
		position.RemainingEntryUnits = position.Quantity
		return Trade{}, false
	}
	if at.Before(from) {
		return Trade{}, true
	}
	exit := position.ExitValue / position.ExitUnits
	net := position.Gross - position.Fees
	return Trade{
		PositionID: position.PositionID, Symbol: position.Symbol, Side: position.Side,
		Quantity: position.Peak, OpenedAt: position.OpenedAt, ClosedAt: at.Unix(),
		Entry: position.EntryValue / position.EntryUnits, Exit: exit,
		Gross: position.Gross, Fees: position.Fees, Net: net,
		EntryReason: position.EntryReason, ExitReason: reason,
	}, true
}

// dealExitReason maps broker-recorded exit causes without guessing from order
// type. Unknown and non-exit causes retain the caller's explicit fallback.
func dealExitReason(reason contracts.DealReason, fallback string) string {
	switch reason {
	case contracts.DealReasonStopLoss:
		return ReasonStopLoss
	case contracts.DealReasonTakeProfit:
		return ReasonTakeProfit
	case contracts.DealReasonStopOut:
		return ReasonStopOut
	default:
		return fallback
	}
}
