package core_test

import (
	"errors"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/backtesting/metrics"
	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func TestReconstructDealsValidatedRejectsZeroDealTicketAtomically(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	input := []contracts.Deal{
		deal(1, 3001, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at),
		deal(0, 3001, contracts.OrderSideSell, contracts.DealEntryOut, 1, 101, at.Add(time.Minute)),
	}

	trades, open, err := metrics.ReconstructDealsValidated(
		contracts.AccountMarginModeRetailNetting, input, time.Time{},
	)
	if !errors.Is(err, metrics.ErrZeroDealTicket) {
		t.Fatalf("error = %v, want ErrZeroDealTicket", err)
	}
	var identityErr *metrics.DealIdentityError
	if !errors.As(err, &identityErr) || identityErr.Index != 1 {
		t.Fatalf("identity error = %#v, want offending input index 1", identityErr)
	}
	if trades != nil || len(open) != 0 {
		t.Fatalf("invalid history returned partial reconstruction: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedRejectsDuplicateDealTicketAtomically(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	input := []contracts.Deal{
		deal(77, 3001, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at),
		deal(77, 3002, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, at.Add(time.Minute)),
	}

	trades, open, err := metrics.ReconstructDealsValidated(
		contracts.AccountMarginModeRetailHedging, input, time.Time{},
	)
	if !errors.Is(err, metrics.ErrDuplicateDealTicket) {
		t.Fatalf("error = %v, want ErrDuplicateDealTicket", err)
	}
	var identityErr *metrics.DealIdentityError
	if !errors.As(err, &identityErr) || identityErr.Index != 1 ||
		identityErr.FirstIndex != 0 || identityErr.Ticket != 77 {
		t.Fatalf("identity error = %#v, want duplicate ticket 77 at indexes 0 and 1", identityErr)
	}
	if trades != nil || len(open) != 0 {
		t.Fatalf("duplicate history returned partial reconstruction: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedAllowsMultipleDealsFromOneOrder(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	first := deal(101, 3003, contracts.OrderSideBuy, contracts.DealEntryIn, 0.5, 100, at)
	second := deal(102, 3003, contracts.OrderSideBuy, contracts.DealEntryIn, 0.5, 102, at.Add(time.Minute))
	first.OrderTicket = 9001
	second.OrderTicket = 9001
	exit := dealWithProfit(103, 3003, contracts.DealEntryOut, 1, 103, at.Add(2*time.Minute), 2)

	trades, open, err := metrics.ReconstructDealsValidated(
		contracts.AccountMarginModeRetailNetting, []contracts.Deal{first, second, exit}, time.Time{},
	)
	if err != nil {
		t.Fatalf("valid distinct deal tickets sharing an order ticket rejected: %v", err)
	}
	if len(trades) != 1 || len(open) != 0 || trades[0].Quantity != 1 {
		t.Fatalf("valid multi-fill order reconstruction = trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedRejectsInvalidMarginMode(t *testing.T) {
	trades, open, err := metrics.ReconstructDealsValidated(
		contracts.AccountMarginMode("UNKNOWN"), nil, time.Time{},
	)
	if !errors.Is(err, metrics.ErrInvalidAccountMarginMode) {
		t.Fatalf("error = %v, want ErrInvalidAccountMarginMode", err)
	}
	if trades != nil || len(open) != 0 {
		t.Fatalf("invalid mode returned results: trades=%#v open=%#v", trades, open)
	}
}

func TestDealIdentityErrorFormatsBothIdentityFailures(t *testing.T) {
	zero := &metrics.DealIdentityError{Index: 4, Kind: metrics.ErrZeroDealTicket}
	if got, want := zero.Error(), "deals[4]: deal ticket is zero"; got != want {
		t.Fatalf("zero-ticket error = %q, want %q", got, want)
	}

	duplicate := &metrics.DealIdentityError{
		Index: 5, FirstIndex: 2, Ticket: 88, Kind: metrics.ErrDuplicateDealTicket,
	}
	if got, want := duplicate.Error(),
		"deals[5]: duplicate deal ticket 88 (first seen at deals[2])"; got != want {
		t.Fatalf("duplicate-ticket error = %q, want %q", got, want)
	}
}

func TestReconstructDealsValidatedRejectsUnsupportedCloseByAndReversalModes(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	closeBy := deal(1001, 3901, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at)
	closeBy.PositionByID = 3902
	_, _, err := metrics.ReconstructDealsValidated(
		contracts.AccountMarginModeRetailNetting, []contracts.Deal{closeBy}, time.Time{},
	)
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("netting close-by error = %v, want ErrRejectedDeal", err)
	}

	entry := deal(1002, 3903, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	reversal := deal(1003, 3903, contracts.OrderSideSell, contracts.DealEntryInOut, 2, 110, at.Add(time.Minute))
	_, _, err = metrics.ReconstructDealsValidated(
		contracts.AccountMarginModeRetailHedging, []contracts.Deal{entry, reversal}, time.Time{},
	)
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("hedging reversal error = %v, want ErrRejectedDeal", err)
	}
}
