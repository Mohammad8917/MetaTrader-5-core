package core_test

import (
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/telegram/notifications"
)

func TestProfitSummaryMatchesSourceProfitFixtures(t *testing.T) {
	if _, ok := notifications.ProfitSummary(notifications.Snapshot{Pair: "ETHUSDT"}, time.Time{}); ok {
		t.Fatal("empty snapshot should not produce a summary")
	}
	summary, ok := notifications.ProfitSummary(notifications.Snapshot{
		Pair: "ETHUSDT", Quote: "USDT",
		Trades: []notifications.Trade{
			{Status: "FILLED", Profit: 0.01, ProfitValue: 5},
			{Status: "CANCELED", Profit: -0.5, ProfitValue: -100},
		},
	}, time.Time{})
	if !ok || summary != "PAIR: ETHUSDT\nTrades: 1 (1 wins, 0 losses, 100.0%)\nProfit: 5.00 USDT\nProfit factor: ∞" {
		t.Fatalf("summary=%q ok=%v", summary, ok)
	}
}

func TestProfitSummaryUsesBrokerBookedAccountCurrency(t *testing.T) {
	bookedLoss, bookedWin := -75.1, 66.02
	summary, ok := notifications.ProfitSummary(notifications.Snapshot{
		Pair: "BTCUSDm", Quote: "USD", AccountCurrency: "BRL",
		Trades: []notifications.Trade{
			{Status: "FILLED", Profit: -0.002, ProfitValue: -14.49, AccountProfit: &bookedLoss, AccountCurrency: "BRL"},
			{Status: "FILLED", Profit: 0.0015, ProfitValue: 12.74, AccountProfit: &bookedWin, AccountCurrency: "BRL"},
		},
	}, time.Time{})
	if !ok || summary != "PAIR: BTCUSDm\nTrades: 2 (1 wins, 1 losses, 50.0%)\nProfit: -9.08 BRL\nProfit factor: 0.88" {
		t.Fatalf("summary=%q ok=%v", summary, ok)
	}
}

func TestProfitSummaryCountsUnbookedBrokerTradesSeparately(t *testing.T) {
	bookedLoss := -75.1
	summary, ok := notifications.ProfitSummary(notifications.Snapshot{
		Pair: "BTCUSDm", Quote: "USD", AccountCurrency: "BRL",
		Trades: []notifications.Trade{
			{Status: "FILLED", Profit: -0.002, ProfitValue: -14.49, AccountProfit: &bookedLoss, AccountCurrency: "BRL"},
			{Status: "FILLED", Profit: 0.0015, ProfitValue: 12.74},
		},
	}, time.Time{})
	want := "PAIR: BTCUSDm\nTrades: 1 (0 wins, 1 losses, 0.0%)\nProfit: -75.10 BRL\nProfit factor: 0.00\n" +
		"Awaiting the broker: 1 trade(s), their result not booked yet"
	if !ok || summary != want {
		t.Fatalf("summary=%q ok=%v, want %q", summary, ok, want)
	}
}

func TestProfitSummaryFormatsSimulationAndSincePeriod(t *testing.T) {
	start := time.Date(2026, 10, 2, 12, 0, 0, 0, time.UTC)
	snapshot := notifications.Snapshot{
		Pair: "XAUUSDm", Quote: "USD", Simulated: true,
		Trades: []notifications.Trade{
			{Status: "FILLED", Profit: -0.01, ProfitValue: -50, CreatedAt: start.Add(-2 * time.Hour).Unix(), UpdatedAt: start.Add(-time.Second).Unix()},
			{Status: "FILLED", Profit: 0.02, ProfitValue: 30, CreatedAt: start.Add(-time.Hour).Unix(), UpdatedAt: start.Unix()},
			{Status: "FILLED", Profit: 0.01, ProfitValue: 10, CreatedAt: start.Add(time.Hour).Unix()},
			{Status: "FILLED", CreatedAt: start.Add(-3 * time.Hour).Unix()},
		},
	}
	summary, ok := notifications.ProfitSummary(snapshot, start)
	want := "PAIR: XAUUSDm\nTrades: 2 (2 wins, 0 losses, 100.0%)\nProfit: 40.00 USD (simulated)\nProfit factor: ∞\nSince: 2026-10-02 12:00 UTC"
	if !ok || summary != want {
		t.Fatalf("summary=%q ok=%v, want %q", summary, ok, want)
	}
	snapshot.Trades = snapshot.Trades[:1]
	if _, ok := notifications.ProfitSummary(snapshot, start); ok {
		t.Fatal("trades closed before the period should be excluded")
	}
}

func TestProfitSummaryUsesZeroFactorWhenNoGrossProfitOrLoss(t *testing.T) {
	summary, ok := notifications.ProfitSummary(notifications.Snapshot{
		Pair: "EURUSD", Quote: "USD",
		Trades: []notifications.Trade{{Status: "FILLED", Profit: 0.01, ProfitValue: 0}},
	}, time.Time{})
	want := "PAIR: EURUSD\nTrades: 1 (1 wins, 0 losses, 100.0%)\nProfit: 0.00 USD\nProfit factor: 0.00"
	if !ok || summary != want {
		t.Fatalf("summary=%q ok=%v, want %q", summary, ok, want)
	}
}
