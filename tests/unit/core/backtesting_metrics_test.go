package core_test

import (
	"math"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5/internal/backtesting/metrics"
	"github.com/Mohammad8917/MetaTrader-5/internal/contracts"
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
	return contracts.Deal{
		Ticket: ticket, PositionID: positionID, Symbol: "EURUSD",
		Side: side, Entry: entry, Volume: volume, Price: price, ExecutedAt: at,
	}
}

func TestReconstructDealsSupportsIndependentHedgingPositions(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	deals := []contracts.Deal{
		deal(1, 101, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		deal(2, 202, contracts.OrderSideSell, contracts.DealEntryIn, 2, 110, start.Add(time.Minute)),
		deal(3, 101, contracts.OrderSideSell, contracts.DealEntryOut, 1, 105, start.Add(2*time.Minute)),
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
	deals := []contracts.Deal{
		deal(1, 77, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		deal(2, 77, contracts.OrderSideSell, contracts.DealEntryInOut, 2, 110, start.Add(time.Minute)),
		deal(3, 77, contracts.OrderSideBuy, contracts.DealEntryOut, 1, 100, start.Add(2*time.Minute)),
	}
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailNetting, deals, time.Time{})
	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("trades=%#v open=%#v", trades, open)
	}
	if trades[0].PositionID != 77 || trades[0].Side != contracts.OrderSideBuy || trades[0].Gross != 10 {
		t.Fatalf("pre-reversal segment = %#v", trades[0])
	}
	if trades[1].PositionID != 77 || trades[1].Side != contracts.OrderSideSell || trades[1].Gross != 10 {
		t.Fatalf("post-reversal segment = %#v", trades[1])
	}
}

func TestReconstructDealsSupportsHedgingCloseBy(t *testing.T) {
	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	closeBy := deal(3, 10, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, start.Add(time.Minute))
	closeBy.PositionByID = 20
	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging, []contracts.Deal{
		deal(1, 10, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, start),
		deal(2, 20, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, start),
		closeBy,
	}, time.Time{})
	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("close-by trades=%#v open=%#v", trades, open)
	}
	for _, trade := range trades {
		if trade.ExitReason != "close_by" || trade.Gross != 5 {
			t.Errorf("close-by trade = %#v", trade)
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
