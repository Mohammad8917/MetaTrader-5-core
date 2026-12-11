// Package notifications formats concise Telegram notifications.
package notifications

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Trade is the subset of a closed order needed for profit reporting.
type Trade struct {
	Status          string
	Profit          float64
	ProfitValue     float64
	AccountProfit   *float64
	AccountCurrency string
	CreatedAt       int64
	UpdatedAt       int64
}

// Snapshot is the pair-level result context used by the Telegram profit report.
type Snapshot struct {
	Pair            string
	Quote           string
	AccountCurrency string
	Simulated       bool
	Trades          []Trade
}

// ProfitSummary reports filled trades closed since the start of the requested
// period. Broker-booked account profit is kept separate from awaiting trades.
func ProfitSummary(snapshot Snapshot, since time.Time) (string, bool) {
	closed := closedTrades(snapshot.Trades, since)
	if len(closed) == 0 {
		return "", false
	}
	account := snapshot.AccountCurrency != "" || hasAccountProfit(closed)
	currency := initialProfitCurrency(snapshot, account)
	totals, currency := calculateProfitTotals(closed, account, currency)
	return formatProfitSummary(snapshot.Pair, totals, currency, since), true
}

func closedTrades(trades []Trade, since time.Time) []Trade {
	var closed []Trade
	for _, trade := range trades {
		if trade.Status != "FILLED" || (trade.Profit == 0 && trade.ProfitValue == 0) {
			continue
		}
		if !since.IsZero() && closedAt(trade) < since.Unix() {
			continue
		}
		closed = append(closed, trade)
	}
	return closed
}

func hasAccountProfit(trades []Trade) bool {
	return slices.ContainsFunc(trades, func(trade Trade) bool {
		return trade.AccountProfit != nil
	})
}

func initialProfitCurrency(snapshot Snapshot, account bool) string {
	if account {
		return snapshot.AccountCurrency
	}
	if snapshot.Simulated {
		return snapshot.Quote + " (simulated)"
	}
	return snapshot.Quote
}

type profitTotals struct {
	trades      int
	wins        int
	losses      int
	awaited     int
	profit      float64
	grossProfit float64
	grossLoss   float64
}

func calculateProfitTotals(closed []Trade, account bool, currency string) (profitTotals, string) {
	var totals profitTotals
	for _, trade := range closed {
		value := trade.ProfitValue
		if account {
			if trade.AccountProfit == nil {
				totals.awaited++
				continue
			}
			value = *trade.AccountProfit
			currency = cmp.Or(trade.AccountCurrency, currency)
		}
		totals.add(value, trade.Profit)
	}
	return totals, currency
}

func (totals *profitTotals) add(value, tradeProfit float64) {
	totals.trades++
	totals.profit += value
	if value > 0 || (value == 0 && tradeProfit > 0) {
		totals.wins++
		totals.grossProfit += value
		return
	}
	totals.losses++
	totals.grossLoss -= value
}

func formatProfitSummary(pair string, totals profitTotals, currency string, since time.Time) string {
	factor := "∞"
	if totals.grossLoss > 0 {
		factor = strconv.FormatFloat(totals.grossProfit/totals.grossLoss, 'f', 2, 64)
	} else if totals.grossProfit == 0 {
		factor = "0.00"
	}
	rate := 0.0
	if totals.trades > 0 {
		rate = float64(totals.wins) / float64(totals.trades) * 100
	}
	summary := fmt.Sprintf("PAIR: %s\nTrades: %d (%d wins, %d losses, %.1f%%)\nProfit: %s\nProfit factor: %s",
		pair, totals.trades, totals.wins, totals.losses, rate,
		strings.TrimSpace(fmt.Sprintf("%.2f %s", totals.profit, currency)), factor)
	if totals.awaited > 0 {
		summary += fmt.Sprintf("\nAwaiting the broker: %d trade(s), their result not booked yet", totals.awaited)
	}
	if !since.IsZero() {
		summary += "\nSince: " + since.UTC().Format("2006-01-02 15:04") + " UTC"
	}
	return summary
}

func closedAt(trade Trade) int64 {
	if trade.UpdatedAt != 0 {
		return trade.UpdatedAt
	}
	return trade.CreatedAt
}
