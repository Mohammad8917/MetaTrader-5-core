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

	firstLongExit := deal(3, 101, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	firstLongExit.PositionByID = 202
	firstShortExit := deal(4, 202, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	firstShortExit.PositionByID = 101
	duplicateShortExit := deal(5, 202, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	duplicateShortExit.PositionByID = 101

	trades, open := metrics.ReconstructDeals(contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{long, short, firstLongExit, firstShortExit, duplicateShortExit}, time.Time{})
	if len(trades) != 0 {
		t.Fatalf("ambiguous close-by execution must not close trades: %#v", trades)
	}
	if len(open) != 2 || open[101] == nil || open[202] == nil {
		t.Fatalf("ambiguous close-by execution mutated positions: %#v", open)
	}
}
