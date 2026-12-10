package core_test

import (
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/backtesting/metrics"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func TestReconstructDealsRejectsAmbiguousCloseByPair(t *testing.T) {
	at := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	long := deal(1, 101, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	short := deal(2, 202, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, at)

	longExitA := deal(3, 101, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	longExitA.PositionByID = 202
	longExitB := deal(4, 101, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	longExitB.PositionByID = 202
	shortExitA := deal(5, 202, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	shortExitA.PositionByID = 101
	shortExitB := deal(6, 202, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	shortExitB.PositionByID = 101

	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{long, short, longExitA, longExitB, shortExitA, shortExitB}, time.Time{})
	if len(trades) != 0 {
		t.Fatalf("ambiguous close-by execution must not close trades: %#v", trades)
	}
	if len(open) != 2 || open[101] == nil || open[202] == nil {
		t.Fatalf("ambiguous close-by execution mutated positions: %#v", open)
	}
}
