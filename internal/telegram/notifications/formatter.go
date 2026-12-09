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
	var closed []Trade
	for _, trade := range snapshot.Trades {
		if trade.Status != "FILLED" || (trade.Profit == 0 && trade.ProfitValue == 0) {
			continue
		}
		if !since.IsZero() && closedAt(trade) < since.Unix() {
			continue
		}
		closed = append(closed, trade)
	}
	if len(closed) == 0 {
		return "", false
	}

	account := snapshot.AccountCurrency != "" || slices.ContainsFunc(closed, func(trade Trade) bool {
		return trade.AccountProfit != nil
	})
	currency := snapshot.AccountCurrency
	switch {
	case account:
	case snapshot.Simulated:
		currency = snapshot.Quote + " (simulated)"
	default:
		currency = snapshot.Quote
	}

	var trades, wins, losses, awaited int
	var profit, grossProfit, grossLoss float64
	for _, trade := range closed {
		value := trade.ProfitValue
		if account {
			if trade.AccountProfit == nil {
				awaited++
				continue
			}
			value = *trade.AccountProfit
			currency = cmp.Or(trade.AccountCurrency, currency)
		}
		trades++
		profit += value
		if value > 0 || (value == 0 && trade.Profit > 0) {
			wins++
			grossProfit += value
		} else {
			losses++
			grossLoss -= value
		}
	}

	factor := "∞"
	if grossLoss > 0 {
		factor = strconv.FormatFloat(grossProfit/grossLoss, 'f', 2, 64)
	} else if grossProfit == 0 {
		factor = "0.00"
	}
	rate := 0.0
	if trades > 0 {
		rate = float64(wins) / float64(trades) * 100
	}
	summary := fmt.Sprintf("PAIR: %s\nTrades: %d (%d wins, %d losses, %.1f%%)\nProfit: %s\nProfit factor: %s",
		snapshot.Pair, trades, wins, losses, rate,
		strings.TrimSpace(fmt.Sprintf("%.2f %s", profit, currency)), factor)
	if awaited > 0 {
		summary += fmt.Sprintf("\nAwaiting the broker: %d trade(s), their result not booked yet", awaited)
	}
	if !since.IsZero() {
		summary += "\nSince: " + since.UTC().Format("2006-01-02 15:04") + " UTC"
	}
	return summary, true
}

func closedAt(trade Trade) int64 {
	if trade.UpdatedAt != 0 {
		return trade.UpdatedAt
	}
	return trade.CreatedAt
}
