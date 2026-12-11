package core_test

import (
	"math"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/backtesting/metrics"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func fill(id int64, side contracts.OrderSide, kind contracts.OrderType, quantity, price, fee float64, at time.Time) contracts.Order {
	return contracts.Order{
		ID: id, Symbol: "EURUSD", Side: side, Type: kind, Status: contracts.OrderStatusFilled,
		Quantity: quantity, Price: price, Fee: fee, CreatedAt: at, UpdatedAt: at,
	}
}

func TestReconstructTradesCalculatesLongProfitAndReasons(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	orders := []contracts.Order{
		fill(1, contracts.OrderSideBuy, contracts.OrderTypeLimit, 2, 100, 2, start),
		fill(2, contracts.OrderSideSell, contracts.OrderTypeTakeProfit, 2, 110, 2, start.Add(time.Minute)),
	}
	trades, open := metrics.ReconstructTrades(orders, time.Time{}, nil)
	if len(trades) != 1 || len(open) != 0 {
		t.Fatalf("trades=%#v open=%#v", trades, open)
	}
	got := trades[0]
	if got.Symbol != "EURUSD" || got.Side != contracts.OrderSideBuy || got.Quantity != 2 ||
		got.OpenedAt != start.Unix() || got.ClosedAt != start.Add(time.Minute).Unix() ||
		got.Entry != 100 || got.Exit != 110 || got.Gross != 20 || got.Fees != 4 || got.Net != 16 ||
		got.EntryReason != metrics.ReasonLimit || got.ExitReason != metrics.ReasonTakeProfit {
		t.Fatalf("trade = %#v", got)
	}
}

func TestReconstructTradesNetsPartialClosesAndFees(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	orders := []contracts.Order{
		fill(1, contracts.OrderSideBuy, contracts.OrderTypeMarket, 2, 100, 2, start),
		fill(2, contracts.OrderSideSell, contracts.OrderTypeMarket, 0.5, 110, 0.5, start.Add(time.Minute)),
		fill(3, contracts.OrderSideSell, contracts.OrderTypeMarket, 1.5, 120, 1.5, start.Add(2*time.Minute)),
	}
	trades, open := metrics.ReconstructTrades(orders, time.Time{}, nil)
	if len(trades) != 1 || len(open) != 0 {
		t.Fatalf("trades=%#v open=%#v", trades, open)
	}
	got := trades[0]
	if got.Quantity != 2 || got.Entry != 100 || got.Exit != 117.5 ||
		got.Gross != 35 || got.Fees != 4 || got.Net != 31 {
		t.Fatalf("partial-close trade = %#v", got)
	}
}

func TestReconstructTradesHandlesReversalAndOpenRemainder(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	orders := []contracts.Order{
		fill(1, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 100, 0, start),
		fill(2, contracts.OrderSideSell, contracts.OrderTypeMarket, 2, 110, 0, start.Add(time.Minute)),
	}
	trades, open := metrics.ReconstructTrades(orders, time.Time{}, map[int64]string{2: "daily_limit"})
	if len(trades) != 1 || len(open) != 1 {
		t.Fatalf("trades=%#v open=%#v", trades, open)
	}
	if trades[0].Gross != 10 || trades[0].ExitReason != "daily_limit" {
		t.Fatalf("closed reversal trade = %#v", trades[0])
	}
	position := open["EURUSD"]
	if position == nil || position.Side != contracts.OrderSideSell || position.Quantity != 1 ||
		position.EntryValue != 110 || position.EntryUnits != 1 || position.EntryReason != metrics.ReasonMarket {
		t.Fatalf("reversed open position = %#v", position)
	}
}

func TestReconstructTradesSortsFillsAndFiltersInvalidOrders(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	buy := fill(1, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 100, 0, start)
	sell := fill(2, contracts.OrderSideSell, contracts.OrderTypeMarket, 1, 105, 0, start)
	invalidStatus := fill(3, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 100, 0, start)
	invalidStatus.Status = contracts.OrderStatusCanceled
	invalidQuantity := fill(4, contracts.OrderSideBuy, contracts.OrderTypeMarket, 0, 100, 0, start)
	invalidPrice := fill(5, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 0, 0, start)
	infinitePrice := fill(6, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, math.Inf(1), 0, start)
	invalidSide := fill(8, contracts.OrderSide("SIDEWAYS"), contracts.OrderTypeMarket, 1, 100, 0, start)
	invalidQuantity.Quantity = math.NaN()
	emptySymbol := fill(7, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 100, 0, start)
	emptySymbol.Symbol = ""
	trades, open := metrics.ReconstructTrades([]contracts.Order{sell, invalidStatus, invalidQuantity, invalidPrice, infinitePrice, invalidSide, emptySymbol, buy}, time.Time{}, nil)
	if len(trades) != 1 || len(open) != 0 || trades[0].Gross != 5 {
		t.Fatalf("trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructTradesFiltersByCloseTime(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	from := start.Add(2 * time.Minute)
	oldBuy := fill(1, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 100, 0, start)
	oldSell := fill(2, contracts.OrderSideSell, contracts.OrderTypeMarket, 1, 101, 0, start.Add(time.Minute))
	newBuy := fill(3, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 100, 0, start)
	newSell := fill(4, contracts.OrderSideSell, contracts.OrderTypeMarket, 1, 102, 0, from)
	newBuy.Symbol, newSell.Symbol = "GBPUSD", "GBPUSD"
	orders := []contracts.Order{oldBuy, oldSell, newBuy, newSell}
	trades, open := metrics.ReconstructTrades(orders, from, nil)
	if len(trades) != 1 || len(open) != 0 || trades[0].Gross != 2 {
		t.Fatalf("period trades=%#v open=%#v", trades, open)
	}
}

func TestOrderReasonMappings(t *testing.T) {
	cases := []struct {
		kind  contracts.OrderType
		entry string
		exit  string
	}{
		{contracts.OrderTypeMarket, metrics.ReasonMarket, metrics.ReasonMarket},
		{contracts.OrderTypeLimit, metrics.ReasonLimit, metrics.ReasonLimit},
		{contracts.OrderTypeLimitMaker, metrics.ReasonLimit, metrics.ReasonTakeProfit},
		{contracts.OrderTypeStopLoss, metrics.ReasonStopEntry, metrics.ReasonStopLoss},
		{contracts.OrderTypeStopLossLimit, metrics.ReasonStopEntry, metrics.ReasonStopLoss},
		{contracts.OrderTypeTakeProfit, metrics.ReasonMarket, metrics.ReasonTakeProfit},
		{contracts.OrderTypeTakeProfitLimit, metrics.ReasonMarket, metrics.ReasonTakeProfit},
		{contracts.OrderTypeBuyLimit, metrics.ReasonLimit, metrics.ReasonLimit},
		{contracts.OrderTypeSellLimit, metrics.ReasonLimit, metrics.ReasonLimit},
		{contracts.OrderTypeBuyStop, metrics.ReasonStopEntry, metrics.ReasonMarket},
		{contracts.OrderTypeSellStop, metrics.ReasonStopEntry, metrics.ReasonMarket},
		{contracts.OrderTypeBuyStopLimit, metrics.ReasonStopEntry, metrics.ReasonMarket},
		{contracts.OrderTypeSellStopLimit, metrics.ReasonStopEntry, metrics.ReasonMarket},
		{contracts.OrderTypeCloseBy, metrics.ReasonMarket, metrics.ReasonCloseBy},
	}
	for i, tc := range cases {
		order := contracts.Order{ID: int64(i + 1), Type: tc.kind}
		if got := metrics.EntryReason(order); got != tc.entry {
			t.Errorf("EntryReason(%q) = %q, want %q", tc.kind, got, tc.entry)
		}
		if got := metrics.ExitReason(order, nil); got != tc.exit {
			t.Errorf("ExitReason(%q) = %q, want %q", tc.kind, got, tc.exit)
		}
	}
	if got := metrics.ExitReason(contracts.Order{ID: 9, Type: contracts.OrderTypeMarket}, map[int64]string{9: "stop_out"}); got != "stop_out" {
		t.Fatalf("explicit exit reason = %q", got)
	}
}

func TestDownsampleEquityPreservesBoundsAndMaximumLength(t *testing.T) {
	points := make([]metrics.Point, metrics.MaxEquityPoints+1)
	for i := range points {
		points[i] = metrics.Point{Time: int64(i), Value: float64(i)}
	}
	got := metrics.DownsampleEquity(points)
	if len(got) != metrics.MaxEquityPoints || got[0] != points[0] || got[len(got)-1] != points[len(points)-1] {
		t.Fatalf("downsample length=%d first=%#v last=%#v", len(got), got[0], got[len(got)-1])
	}
	small := []metrics.Point{{Time: 1, Value: 10}}
	if &metrics.DownsampleEquity(small)[0] != &small[0] {
		t.Fatal("small equity series should be returned unchanged")
	}
}

func TestDrawdownCalculatesAbsoluteAndRelativeFall(t *testing.T) {
	absolute, fraction := metrics.Drawdown([]metrics.Point{
		{Time: 1, Value: 100}, {Time: 2, Value: 120}, {Time: 3, Value: 90}, {Time: 4, Value: 110},
	})
	if absolute != 30 || math.Abs(fraction-0.25) > 1e-12 {
		t.Fatalf("drawdown = %v, %v; want 30, 0.25", absolute, fraction)
	}
	absolute, fraction = metrics.Drawdown(nil)
	if absolute != 0 || fraction != 0 {
		t.Fatalf("empty drawdown = %v, %v", absolute, fraction)
	}
}

func TestReconstructTradesClosesShortPositionAndStableEqualOrderKeys(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	shortEntry := fill(1, contracts.OrderSideSell, contracts.OrderTypeMarket, 1, 100, 0, start)
	shortExit := fill(2, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 90, 0, start.Add(time.Minute))
	trades, open := metrics.ReconstructTrades([]contracts.Order{shortEntry, shortExit}, time.Time{}, nil)
	if len(trades) != 1 || len(open) != 0 || trades[0].Gross != 10 || trades[0].Side != contracts.OrderSideSell {
		t.Fatalf("short trade=%#v open=%#v", trades, open)
	}

	first := fill(7, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 100, 0, start)
	second := fill(7, contracts.OrderSideBuy, contracts.OrderTypeMarket, 1, 102, 0, start)
	exit := fill(8, contracts.OrderSideSell, contracts.OrderTypeMarket, 2, 103, 0, start.Add(time.Minute))
	trades, open = metrics.ReconstructTrades([]contracts.Order{first, second, exit}, time.Time{}, nil)
	if len(trades) != 1 || len(open) != 0 || trades[0].Entry != 101 || trades[0].Gross != 4 {
		t.Fatalf("equal-key stable trade=%#v open=%#v", trades, open)
	}
}

func TestAccountMarginModesMapToNettingAndHedging(t *testing.T) {
	cases := []struct {
		mode    contracts.AccountMarginMode
		valid   bool
		netting bool
	}{
		{contracts.AccountMarginModeRetailNetting, true, true},
		{contracts.AccountMarginModeExchange, true, true},
		{contracts.AccountMarginModeRetailHedging, true, false},
		{contracts.AccountMarginMode("UNKNOWN"), false, false},
	}
	for _, tc := range cases {
		if got := tc.mode.IsValid(); got != tc.valid {
			t.Errorf("%q IsValid() = %v, want %v", tc.mode, got, tc.valid)
		}
		if got := tc.mode.IsNetting(); got != tc.netting {
			t.Errorf("%q IsNetting() = %v, want %v", tc.mode, got, tc.netting)
		}
	}
}

func deal(ticket, positionID uint64, side contracts.OrderSide, entry contracts.DealEntry, volume, price float64, at time.Time) contracts.Deal {
	dealType := contracts.DealTypeSell
	if side == contracts.OrderSideBuy {
		dealType = contracts.DealTypeBuy
	}
	return contracts.Deal{
		Ticket: ticket, PositionID: positionID, Type: dealType, Symbol: "EURUSD",
		Side: side, Entry: entry, Volume: volume, Price: price, ExecutedAt: at,
	}
}

func dealWithProfit(ticket, positionID uint64, entry contracts.DealEntry, volume, price float64, at time.Time, profit float64) contracts.Deal {
	result := deal(ticket, positionID, contracts.OrderSideSell, entry, volume, price, at)
	result.Profit = profit
	return result
}

func TestReconstructDealsSupportsIndependentHedgingPositions(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	deals := []contracts.Deal{
		deal(1, 101, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		deal(2, 202, contracts.OrderSideSell, contracts.DealEntryIn, 2, 110, start.Add(time.Minute)),
		dealWithProfit(3, 101, contracts.DealEntryOut, 1, 105, start.Add(2*time.Minute), 5),
	}
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, deals, time.Time{})
	if len(trades) != 1 || len(open) != 1 {
		t.Fatalf("trades=%#v open=%#v", trades, open)
	}
	if trades[0].PositionID != 101 || trades[0].Side != contracts.OrderSideBuy || trades[0].Gross != 5 {
		t.Fatalf("closed hedging position = %#v", trades[0])
	}
	short := open[202]
	if short == nil || short.Side != contracts.OrderSideSell || short.Quantity != 2 {
		t.Fatalf("independent short position = %#v", short)
	}
}

func TestReconstructDealsSplitsNettingReversalWithStablePositionID(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	reversal := deal(2, 77, contracts.OrderSideSell, contracts.DealEntryInOut, 2, 110, start.Add(time.Minute))
	reversal.Profit = 10
	reversal.Commission = 2
	reversal.Fee = 1
	reversal.Swap = 0.5
	finalExit := deal(3, 77, contracts.OrderSideBuy, contracts.DealEntryOut, 1, 100, start.Add(2*time.Minute))
	finalExit.Profit = 10
	deals := []contracts.Deal{
		deal(1, 77, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		reversal, finalExit,
	}
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, deals, time.Time{})
	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("trades=%#v open=%#v", trades, open)
	}
	if trades[0].PositionID != 77 || trades[0].Side != contracts.OrderSideBuy || trades[0].Gross != 10 || trades[0].Fees != 1 {
		t.Fatalf("pre-reversal segment = %#v", trades[0])
	}
	if trades[1].PositionID != 77 || trades[1].Side != contracts.OrderSideSell || trades[1].Gross != 10 || trades[1].Fees != 1.5 {
		t.Fatalf("post-reversal segment = %#v", trades[1])
	}
}

func TestReconstructDealsSupportsHedgingCloseBy(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	longExit := deal(3, 10, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 110, start.Add(time.Minute))
	longExit.PositionByID = 20
	longExit.Profit = 5
	longExit.Commission = 0.3
	shortExit := deal(4, 20, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 100, start.Add(time.Minute))
	shortExit.PositionByID = 10
	shortExit.Profit = 0
	shortExit.Commission = 0.7
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 10, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		deal(2, 20, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start),
		longExit, shortExit,
	}, time.Time{})
	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("close-by trades=%#v open=%#v", trades, open)
	}
	var totalProfit float64
	for _, trade := range trades {
		if trade.ExitReason != metrics.ReasonCloseBy {
			t.Errorf("close-by exit reason = %q", trade.ExitReason)
		}
		totalProfit += trade.Gross
	}
	if totalProfit != 5 {
		t.Fatalf("close-by pair profit = %v, want 5 without double-counting", totalProfit)
	}
	var totalFees float64
	for _, trade := range trades {
		totalFees += trade.Fees
	}
	if totalFees != 1 {
		t.Fatalf("close-by leg commissions = %v, want 1", totalFees)
	}
}

func TestReconstructDealsCloseByLeavesLargerHedgingPositionOpen(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	longExit := deal(3, 1601, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 110, start.Add(time.Minute))
	longExit.PositionByID = 1602
	longExit.Profit = 5
	shortExit := deal(4, 1602, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 100, start.Add(time.Minute))
	shortExit.PositionByID = 1601
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 1601, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 100, start),
		deal(2, 1602, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start),
		longExit, shortExit,
	}, time.Time{})
	if len(trades) != 1 || len(open) != 1 || trades[0].PositionID != 1602 ||
		open[1601] == nil || open[1601].Quantity != 1 || trades[0].Gross != 0 {
		t.Fatalf("unequal-volume close-by result trades=%#v open=%#v", trades, open)
	}
	finalLong := deal(5, 1601, contracts.OrderSideSell, contracts.DealEntryOut, 1, 115, start.Add(2*time.Minute))
	finalLong.Profit = 4
	trades, open = metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 1601, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 100, start),
		deal(2, 1602, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start),
		longExit, shortExit, finalLong,
	}, time.Time{})
	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("larger position did not close independently: trades=%#v open=%#v", trades, open)
	}
	for _, trade := range trades {
		if trade.PositionID == 1601 && trade.Gross != 9 {
			t.Fatalf("remaining long profit = %v, want 9", trade.Gross)
		}
	}
}

func TestReconstructDealsEnforcesNettingAndAccountsForDealCosts(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	entry := deal(1, 1, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	entry.Commission = 1
	entry.Fee = 0.5
	entry.Swap = 0.25
	conflicting := deal(2, 2, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start.Add(time.Minute))
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeExchange, []contracts.Deal{
		entry, conflicting,
	}, time.Time{})
	if len(trades) != 0 || len(open) != 1 || open[1] == nil || open[2] != nil {
		t.Fatalf("netting positions=%#v trades=%#v", open, trades)
	}
	if math.Abs(open[1].Fees-1.25) > 1e-12 {
		t.Fatalf("net deal costs = %v, want 1.25", open[1].Fees)
	}
}

func TestReconstructDealsRejectsInvalidModeAndMalformedDeals(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	bad := deal(1, 0, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginMode("UNKNOWN"), []contracts.Deal{bad}, time.Time{})
	if len(trades) != 0 || len(open) != 0 {
		t.Fatalf("invalid mode result = %#v %#v", trades, open)
	}
	trades, open = metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{bad}, time.Time{})
	if len(trades) != 0 || len(open) != 0 {
		t.Fatalf("malformed deal result = %#v %#v", trades, open)
	}
}

func TestReconstructDealsHandlesPartialFillsAndPartialCloses(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	first := deal(1, 303, contracts.OrderSideBuy, contracts.DealEntryIn, 0.4, 100, start)
	first.Commission = 0.4
	second := deal(2, 303, contracts.OrderSideBuy, contracts.DealEntryIn, 0.6, 102, start.Add(time.Minute))
	second.Commission = 0.6
	partial := deal(3, 303, contracts.OrderSideSell, contracts.DealEntryOut, 0.25, 104, start.Add(2*time.Minute))
	partial.Commission = 0.25
	partial.Profit = 0.7
	final := deal(4, 303, contracts.OrderSideSell, contracts.DealEntryOut, 0.75, 105, start.Add(3*time.Minute))
	final.Commission = 0.75
	final.Profit = 2.85
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		first, second, partial, final,
	}, time.Time{})
	if len(trades) != 1 || len(open) != 0 {
		t.Fatalf("partial fill/close result trades=%#v open=%#v", trades, open)
	}
	got := trades[0]
	if got.PositionID != 303 || got.Quantity != 1 || math.Abs(got.Entry-101.2) > 1e-12 ||
		math.Abs(got.Exit-104.75) > 1e-12 || math.Abs(got.Gross-3.55) > 1e-12 ||
		math.Abs(got.Fees-2) > 1e-12 || math.Abs(got.Net-1.55) > 1e-12 {
		t.Fatalf("partial fill/close trade = %#v", got)
	}
}

func TestReconstructDealsFiltersCompletedTradesByCloseTime(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	from := start.Add(2 * time.Minute)
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{
		deal(1, 404, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		dealWithProfit(2, 404, contracts.DealEntryOut, 1, 101, start.Add(time.Minute), 1),
	}, from)
	if len(trades) != 0 || len(open) != 0 {
		t.Fatalf("pre-period closed trade leaked: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsIgnoresMalformedTransitionsAndKeepsPosition(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	wrongSideEntry := deal(2, 505, contracts.OrderSideSell, contracts.DealEntryIn, 1, 101, start.Add(time.Minute))
	wrongSideEntry.Symbol = "EURUSD"
	wrongSymbolExit := deal(3, 505, contracts.OrderSideSell, contracts.DealEntryOut, 1, 101, start.Add(2*time.Minute))
	wrongSymbolExit.Symbol = "GBPUSD"
	overClose := deal(4, 505, contracts.OrderSideSell, contracts.DealEntryOut, 2, 101, start.Add(3*time.Minute))
	undersizedReversal := deal(5, 505, contracts.OrderSideSell, contracts.DealEntryInOut, 0.5, 101, start.Add(4*time.Minute))
	invalidCost := deal(6, 505, contracts.OrderSideSell, contracts.DealEntryOut, 1, 101, start.Add(5*time.Minute))
	invalidCost.Commission = math.NaN()
	invalidProfit := deal(7, 505, contracts.OrderSideSell, contracts.DealEntryOut, 1, 101, start.Add(6*time.Minute))
	invalidProfit.Profit = math.NaN()
	unknownEntry := deal(8, 505, contracts.OrderSideSell, contracts.DealEntry("UNKNOWN"), 1, 101, start.Add(7*time.Minute))
	validExit := deal(9, 505, contracts.OrderSideSell, contracts.DealEntryOut, 1, 101, start.Add(8*time.Minute))
	validExit.Profit = 1
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 505, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		wrongSideEntry, wrongSymbolExit, overClose, undersizedReversal, invalidCost, invalidProfit, unknownEntry, validExit,
	}, time.Time{})
	if len(trades) != 1 || len(open) != 0 || trades[0].Gross != 1 {
		t.Fatalf("malformed transitions damaged position: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsRejectsInvalidCloseByAndNettingConflicts(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	long := deal(1, 606, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	short := deal(2, 707, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start)
	closeBy := deal(3, 606, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	closeBy.PositionByID = 606
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{long, short, closeBy}, time.Time{})
	if len(trades) != 0 || len(open) != 1 || open[606] == nil || open[707] != nil {
		t.Fatalf("netting/invalid close-by result trades=%#v open=%#v", trades, open)
	}

	wrongPair := deal(3, 606, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	wrongPair.PositionByID = 606
	trades, open = metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{long, short, wrongPair}, time.Time{})
	if len(trades) != 0 || len(open) != 2 {
		t.Fatalf("invalid close-by changed hedging positions: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsRejectsOverflowWithoutCorruptingPosition(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	productOverflow := deal(0, 908, contracts.OrderSideBuy, contracts.DealEntryIn, 2, math.MaxFloat64, start)
	badEntry := deal(1, 909, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 100, start)
	badEntry.Commission = math.MaxFloat64
	badEntry.Fee = math.MaxFloat64
	validEntry := deal(2, 909, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 1, start.Add(time.Minute))
	badClose := deal(3, 909, contracts.OrderSideSell, contracts.DealEntryOut, 2, math.MaxFloat64, start.Add(2*time.Minute))
	badClose.Profit = math.MaxFloat64
	validClose := deal(4, 909, contracts.OrderSideSell, contracts.DealEntryOut, 2, 2, start.Add(3*time.Minute))
	validClose.Profit = 2
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{
		productOverflow, badEntry, validEntry, badClose, validClose,
	}, time.Time{})
	if len(trades) != 1 || len(open) != 0 || trades[0].Gross != 2 {
		t.Fatalf("overflow changed reconstructed state: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsOrdersEqualTimeFillsByTicketAndStableTie(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	buy := deal(1, 1001, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	sell := deal(2, 1001, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start)
	_, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{sell, buy}, time.Time{})
	if open[1001] == nil || open[1001].Side != contracts.OrderSideBuy {
		t.Fatalf("equal-time deals were not ordered by ticket: %#v", open[1001])
	}

	buy.Ticket = 5
	sell.Ticket = 5
	_, open = metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{sell, buy}, time.Time{})
	if open[1001] == nil || open[1001].Side != contracts.OrderSideSell {
		t.Fatalf("equal ticket order was not stable: %#v", open[1001])
	}
}

func TestReconstructDealsAllowsReversalOnlyForNettingAccounts(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 1101, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		deal(2, 1101, contracts.OrderSideSell, contracts.DealEntryInOut, 2, 110, start.Add(time.Minute)),
		dealWithProfit(3, 1101, contracts.DealEntryOut, 1, 105, start.Add(2*time.Minute), 5),
	}, time.Time{})
	if len(trades) != 1 || len(open) != 0 || trades[0].Side != contracts.OrderSideBuy || trades[0].Gross != 5 {
		t.Fatalf("hedging INOUT was not rejected: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsRejectsOverflowingReversalWithoutClosingOldSegment(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	partial := deal(2, 1201, contracts.OrderSideSell, contracts.DealEntryOut, 1, 101, start.Add(time.Minute))
	partial.Profit = math.MaxFloat64 * 0.75
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{
		deal(1, 1201, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 1, start),
		partial,
		dealWithProfit(3, 1201, contracts.DealEntryInOut, 2, 102, start.Add(2*time.Minute), math.MaxFloat64*0.75),
		dealWithProfit(4, 1201, contracts.DealEntryOut, 1, 2, start.Add(3*time.Minute), 1),
	}, time.Time{})
	if len(trades) != 1 || len(open) != 0 || trades[0].Side != contracts.OrderSideBuy {
		t.Fatalf("overflowing reversal corrupted old segment: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsPreservesBrokerExitReasons(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		reason contracts.DealReason
		want   string
	}{
		{"stop loss", contracts.DealReasonStopLoss, metrics.ReasonStopLoss},
		{"take profit", contracts.DealReasonTakeProfit, metrics.ReasonTakeProfit},
		{"stop out", contracts.DealReasonStopOut, metrics.ReasonStopOut},
		{"client close fallback", contracts.DealReasonClient, "deal_out"},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			entry := deal(1, uint64(1400+i), contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
			exit := deal(2, uint64(1400+i), contracts.OrderSideSell, contracts.DealEntryOut, 1, 101, start.Add(time.Minute))
			exit.Reason = tc.reason
			exit.Profit = 1
			trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry, exit}, time.Time{})
			if len(trades) != 1 || len(open) != 0 || trades[0].ExitReason != tc.want {
				t.Fatalf("exit reason = %#v, want %q", trades, tc.want)
			}
		})
	}
}

func TestReconstructDealsReweightsRemainingBasisAfterPartialCloseAndAdd(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 1501, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 100, start),
		dealWithProfit(2, 1501, contracts.DealEntryOut, 0.5, 110, start.Add(time.Minute), 5),
		deal(3, 1501, contracts.OrderSideBuy, contracts.DealEntryIn, 0.5, 120, start.Add(2*time.Minute)),
		dealWithProfit(4, 1501, contracts.DealEntryOut, 2, 130, start.Add(3*time.Minute), 50),
	}, time.Time{})
	if len(trades) != 1 || len(open) != 0 {
		t.Fatalf("partial close/add result trades=%#v open=%#v", trades, open)
	}
	got := trades[0]
	if got.Quantity != 2 || got.Entry != 104 || got.Exit != 126 || got.Gross != 55 {
		t.Fatalf("trade cost basis after add = %#v", got)
	}
}

func TestReconstructDealsRejectsUnpairedOrMalformedCloseByAtomically(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	long := deal(1, 1701, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	short := deal(2, 1702, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start)

	unpaired := deal(3, 1701, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	unpaired.PositionByID = 1702
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{long, short, unpaired}, time.Time{})
	if len(trades) != 0 || len(open) != 2 || open[1701] == nil || open[1702] == nil {
		t.Fatalf("unpaired close-by mutated positions: trades=%#v open=%#v", trades, open)
	}

	badFirst := deal(3, 1701, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	badFirst.PositionByID = 1702
	badSecond := deal(4, 1702, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	badSecond.PositionByID = 9999
	trades, open = metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{long, short, badFirst, badSecond}, time.Time{})
	if len(trades) != 0 || len(open) != 2 || open[1701] == nil || open[1702] == nil {
		t.Fatalf("non-reciprocal close-by mutated positions: trades=%#v open=%#v", trades, open)
	}

	badSecond = deal(4, 1702, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, math.NaN(), start.Add(time.Minute))
	badSecond.PositionByID = 1701
	trades, open = metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{long, short, badFirst, badSecond}, time.Time{})
	if len(trades) != 0 || len(open) != 2 || open[1701] == nil || open[1702] == nil {
		t.Fatalf("malformed close-by leg mutated paired position: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsRejectsInOutWithoutVolumeReversal(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{
		deal(1, 1801, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		deal(2, 1801, contracts.OrderSideSell, contracts.DealEntryInOut, 1, 110, start.Add(time.Minute)),
		deal(3, 1801, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 120, start.Add(2*time.Minute)),
		dealWithProfit(4, 1801, contracts.DealEntryOut, 2, 115, start.Add(3*time.Minute), 10),
	}, time.Time{})
	if len(trades) != 1 || len(open) != 0 || trades[0].Quantity != 2 || trades[0].Entry != 110 {
		t.Fatalf("non-reversing INOUT altered netting state: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsIgnoresNonTradingDealTypesAndRejectsSideMismatch(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	entry := deal(1, 1801, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	entry.Type = contracts.DealTypeBuy
	balance := deal(2, 1801, contracts.OrderSideBuy, contracts.DealEntryIn, 100, 100, start.Add(time.Minute))
	balance.Type = contracts.DealTypeBalance
	mismatch := deal(3, 1801, contracts.OrderSideSell, contracts.DealEntryOut, 1, 110, start.Add(2*time.Minute))
	mismatch.Type = contracts.DealTypeBuy
	validExit := dealWithProfit(4, 1801, contracts.DealEntryOut, 1, 105, start.Add(3*time.Minute), 5)
	validExit.Type = contracts.DealTypeSell

	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting,
		[]contracts.Deal{entry, balance, mismatch, validExit}, time.Time{})
	if len(trades) != 1 || len(open) != 0 || trades[0].Gross != 5 {
		t.Fatalf("non-trading/mismatched deal handling: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsPairsRepeatedCloseByExecutionsByOrderTicket(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	longFirst := deal(3, 1901, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 110, start.Add(time.Minute))
	longFirst.OrderTicket = 2001
	longFirst.PositionByID = 1902
	longFirst.Profit = 2
	shortFirst := deal(4, 1902, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 100, start.Add(time.Minute+time.Second))
	shortFirst.OrderTicket = 2001
	shortFirst.PositionByID = 1901
	longSecond := deal(5, 1901, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 111, start.Add(2*time.Minute))
	longSecond.OrderTicket = 2002
	longSecond.PositionByID = 1902
	longSecond.Profit = 3
	shortSecond := deal(6, 1902, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 99, start.Add(2*time.Minute+time.Second))
	shortSecond.OrderTicket = 2002
	shortSecond.PositionByID = 1901

	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 1901, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 100, start),
		deal(2, 1902, contracts.OrderSideSell, contracts.DealEntryIn, 2, 110, start),
		longFirst, shortFirst, longSecond, shortSecond,
	}, time.Time{})
	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("repeated close-by pairs trades=%#v open=%#v", trades, open)
	}
	var totalProfit float64
	for _, trade := range trades {
		totalProfit += trade.Gross
	}
	if totalProfit != 5 {
		t.Fatalf("repeated close-by total profit = %v, want 5", totalProfit)
	}
}

func TestReconstructDealsValidatesSideIndependentlyOfType(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

	invalidEntry := deal(1, 2801, contracts.OrderSide("INVALID"), contracts.DealEntryIn, 1, 100, start)
	invalidEntry.Type = ""
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{invalidEntry}, time.Time{})
	if len(trades) != 0 || len(open) != 0 {
		t.Fatalf("invalid side with empty type opened a position: trades=%#v open=%#v", trades, open)
	}

	validEntry := deal(2, 2802, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	validEntry.Type = ""
	invalidExit := deal(3, 2802, contracts.OrderSide("INVALID"), contracts.DealEntryOut, 1, 101, start.Add(time.Minute))
	invalidExit.Type = ""
	trades, open = metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{validEntry, invalidExit}, time.Time{})
	if len(trades) != 0 || len(open) != 1 || open[2802] == nil ||
		open[2802].Side != contracts.OrderSideBuy || open[2802].Quantity != 1 {
		t.Fatalf("invalid side with empty type altered a valid position: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsAllowsEmptyTypeWithValidSide(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	entry := deal(1, 2803, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	entry.Type = ""
	exit := dealWithProfit(2, 2803, contracts.DealEntryOut, 1, 101, start.Add(time.Minute), 1)
	exit.Type = ""
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry, exit}, time.Time{})
	if len(trades) != 1 || len(open) != 0 || trades[0].Gross != 1 {
		t.Fatalf("valid sides with empty deal types were rejected: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsDoesNotPairCloseByWithPartiallyMissingOrderTicket(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	long := deal(1, 2804, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	short := deal(2, 2805, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start)
	first := deal(3, 2804, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	first.PositionByID = 2805
	first.OrderTicket = 0
	second := deal(4, 2805, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	second.PositionByID = 2804
	second.OrderTicket = 2900

	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{long, short, first, second}, time.Time{})
	if len(trades) != 0 || len(open) != 2 || open[2804] == nil || open[2805] == nil ||
		open[2804].Quantity != 1 || open[2805].Quantity != 1 {
		t.Fatalf("close-by legs with incomplete order identity were paired: trades=%#v open=%#v", trades, open)
	}
}

func TestDealTypeIsTradingOnlyForBuyAndSell(t *testing.T) {
	cases := []struct {
		dealType contracts.DealType
		want     bool
	}{
		{contracts.DealTypeBuy, true},
		{contracts.DealTypeSell, true},
		{contracts.DealTypeBalance, false},
		{contracts.DealTypeCommission, false},
		{contracts.DealType("UNKNOWN"), false},
	}
	for _, tc := range cases {
		if got := tc.dealType.IsTrading(); got != tc.want {
			t.Errorf("DealType(%q).IsTrading() = %v, want %v", tc.dealType, got, tc.want)
		}
	}
}

func TestReconstructDealsRejectsOverflowedInOutRemainderValue(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	entry := deal(1, 2101, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	reversal := deal(2, 2101, contracts.OrderSideSell, contracts.DealEntryInOut, 3, math.MaxFloat64, start.Add(time.Minute))
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry, reversal}, time.Time{})
	if len(trades) != 0 || len(open) != 1 || open[2101] == nil || open[2101].Quantity != 1 {
		t.Fatalf("overflowed reversal must be ignored without mutating position: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsRejectsCloseByWithoutBothOpenPositions(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	entry := deal(1, 2301, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	first := deal(2, 2301, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	first.PositionByID, first.OrderTicket = 2302, 2400
	second := deal(3, 2302, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	second.PositionByID, second.OrderTicket = 2301, 2400
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{entry, first, second}, time.Time{})
	if len(trades) != 0 || len(open) != 1 || open[2301] == nil {
		t.Fatalf("close-by without second position should be rejected: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsRejectsCloseByCostOverflow(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	firstEntry := deal(1, 2401, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start)
	secondEntry := deal(2, 2402, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start)
	first := deal(3, 2401, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	first.PositionByID, first.OrderTicket = 2402, 2500
	first.Commission, first.Fee = math.MaxFloat64, math.MaxFloat64
	second := deal(4, 2402, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	second.PositionByID, second.OrderTicket = 2401, 2500
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{firstEntry, secondEntry, first, second}, time.Time{})
	if len(trades) != 0 || len(open) != 2 {
		t.Fatalf("overflowed close-by costs should be rejected: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsRejectsCloseByExceedingOpenPositionVolume(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	firstEntry := deal(1, 2501, contracts.OrderSideBuy, contracts.DealEntryIn, 0.5, 100, start)
	secondEntry := deal(2, 2502, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start)
	first := deal(3, 2501, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	first.PositionByID, first.OrderTicket = 2502, 2600
	second := deal(4, 2502, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	second.PositionByID, second.OrderTicket = 2501, 2600
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{firstEntry, secondEntry, first, second}, time.Time{})
	if len(trades) != 0 || len(open) != 2 {
		t.Fatalf("oversized close-by volume should be rejected: trades=%#v open=%#v", trades, open)
	}
}

// TestReconstructDealsRejectsOverflowingEntryWithoutMutatingPositionState
// verifies that rejected entry additions and rejected new positions are atomic.
func TestReconstructDealsRejectsOverflowingEntryWithoutMutatingPositionState(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	invalidExistingAdd := deal(2, 2601, contracts.OrderSideBuy, contracts.DealEntryIn, 2, math.MaxFloat64, start.Add(time.Minute))
	firstClose := dealWithProfit(3, 2601, contracts.DealEntryOut, 1, 101, start.Add(2*time.Minute), 1)

	invalidNewEntry := deal(4, 2602, contracts.OrderSideBuy, contracts.DealEntryIn, 2, math.MaxFloat64, start.Add(3*time.Minute))
	validNewEntry := deal(5, 2602, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 200, start.Add(4*time.Minute))
	secondClose := dealWithProfit(6, 2602, contracts.DealEntryOut, 1, 201, start.Add(5*time.Minute), 1)

	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, []contracts.Deal{
		deal(1, 2601, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		invalidExistingAdd, firstClose,
		invalidNewEntry, validNewEntry, secondClose,
	}, time.Time{})

	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("overflowing entries changed reconstructed state: trades=%#v open=%#v", trades, open)
	}
	first, second := trades[0], trades[1]
	if first.PositionID != 2601 || first.Quantity != 1 || first.Entry != 100 ||
		first.OpenedAt != start.Unix() || first.Gross != 1 {
		t.Fatalf("existing position changed after rejected add: %#v", first)
	}
	if second.PositionID != 2602 || second.Quantity != 1 || second.Entry != 200 ||
		second.OpenedAt != start.Add(4*time.Minute).Unix() || second.Gross != 1 {
		t.Fatalf("rejected new position was retained: %#v", second)
	}
}

func TestReconstructDealsFiltersPrePeriodInOutSegmentButKeepsReversedPosition(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	from := start.Add(2 * time.Minute)
	entry := deal(1, 2701, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 100, start)
	entry.Commission = 0.4
	reversal := deal(2, 2701, contracts.OrderSideSell, contracts.DealEntryInOut, 3, 110, start.Add(time.Minute))
	reversal.Commission = 3
	reversal.Fee = 1
	reversal.Swap = 0.6
	exit := deal(3, 2701, contracts.OrderSideBuy, contracts.DealEntryOut, 1, 105, start.Add(3*time.Minute))
	exit.Profit = 5
	exit.Commission = 0.5
	exit.Fee = 0.25
	exit.Swap = 0.1

	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting,
		[]contracts.Deal{entry, reversal, exit}, from)
	if len(trades) != 1 || len(open) != 0 {
		t.Fatalf("pre-period reversal result trades=%#v open=%#v", trades, open)
	}
	got := trades[0]
	wantFees := 4.0/3.0 + 0.5 + 0.25 - 0.1
	if got.PositionID != 2701 || got.Side != contracts.OrderSideSell ||
		got.Quantity != 1 || got.Entry != 110 || got.Gross != 5 ||
		math.Abs(got.Fees-wantFees) > 1e-12 || got.OpenedAt != start.Add(time.Minute).Unix() ||
		got.ClosedAt != start.Add(3*time.Minute).Unix() {
		t.Fatalf("post-reversal segment/filter accounting = %#v, want fees %v", got, wantFees)
	}
}

func TestReconstructTradesAllocatesReversalFeesBetweenClosedAndOpenSegments(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	orders := []contracts.Order{
		fill(1, contracts.OrderSideBuy, contracts.OrderTypeMarket, 2, 100, 2, start),
		fill(2, contracts.OrderSideSell, contracts.OrderTypeMarket, 3, 110, 6, start.Add(time.Minute)),
	}

	trades, open := metrics.ReconstructTrades(orders, time.Time{}, nil)
	if len(trades) != 1 || len(open) != 1 {
		t.Fatalf("reversal result trades=%#v open=%#v", trades, open)
	}
	closed := trades[0]
	if closed.Side != contracts.OrderSideBuy || closed.Quantity != 2 ||
		closed.Gross != 20 || closed.Fees != 6 || closed.Net != 14 {
		t.Fatalf("closed reversal segment = %#v", closed)
	}
	reversed := open["EURUSD"]
	if reversed == nil || reversed.Side != contracts.OrderSideSell ||
		reversed.Quantity != 1 || reversed.Peak != 1 ||
		reversed.EntryValue != 110 || reversed.EntryUnits != 1 ||
		reversed.Fees != 2 || reversed.EntryReason != metrics.ReasonMarket {
		t.Fatalf("remaining reversal segment = %#v", reversed)
	}
}
