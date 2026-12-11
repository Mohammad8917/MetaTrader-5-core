package core_test

import (
	"errors"
	"math"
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

func TestReconstructDealsValidatedReportsRejectedTransitionWithoutPartialState(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	entry := deal(201, 3101, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	invalidExit := deal(202, 3101, contracts.OrderSideBuy, contracts.DealEntryOut, 1, 101, at.Add(time.Minute))
	trades, open, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{invalidExit, entry}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("error = %v, want ErrRejectedDeal", err)
	}
	var rejection *metrics.DealReconstructionError
	if !errors.As(err, &rejection) || rejection.Index != 0 || rejection.Ticket != 202 || rejection.Entry != contracts.DealEntryOut || rejection.Reason == "" {
		t.Fatalf("rejection details = %#v", rejection)
	}
	if trades != nil || len(open) != 0 {
		t.Fatalf("rejected history returned partial state: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedIgnoresKnownNonTradingDealsAndAcceptsPartialClose(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	entry := deal(301, 3201, contracts.OrderSideBuy, contracts.DealEntryIn, 2, 100, at)
	balance := deal(302, 3201, contracts.OrderSideBuy, contracts.DealEntryIn, 100, 100, at.Add(time.Second))
	balance.Type = contracts.DealTypeBalance
	partial := dealWithProfit(303, 3201, contracts.DealEntryOut, 1, 101, at.Add(time.Minute), 1)
	final := dealWithProfit(304, 3201, contracts.DealEntryOut, 1, 102, at.Add(2*time.Minute), 2)
	trades, open, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry, balance, partial, final}, time.Time{})
	if err != nil {
		t.Fatalf("valid history rejected: %v", err)
	}
	if len(trades) != 1 || len(open) != 0 || trades[0].Quantity != 2 || trades[0].Gross != 3 {
		t.Fatalf("strict partial-close reconstruction = trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedAcceptsCloseByPair(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	long := deal(401, 3301, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	short := deal(402, 3302, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, at)
	first := deal(403, 3301, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	first.PositionByID, first.OrderTicket = 3302, 9900
	second := deal(404, 3302, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	second.PositionByID, second.OrderTicket = 3301, 9900
	trades, open, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailHedging, []contracts.Deal{long, short, first, second}, time.Time{})
	if err != nil {
		t.Fatalf("valid close-by pair rejected: %v", err)
	}
	if len(trades) != 2 || len(open) != 0 {
		t.Fatalf("strict close-by reconstruction = trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedRejectsUnpairedCloseBy(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	entry := deal(501, 3401, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	closeBy := deal(502, 3401, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	closeBy.PositionByID = 3402
	trades, open, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailHedging, []contracts.Deal{entry, closeBy}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("error = %v, want ErrRejectedDeal for unpaired close-by", err)
	}
	if trades != nil || len(open) != 0 {
		t.Fatalf("unpaired close-by returned partial state: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedRejectsCloseByWithoutBothOpenPositions(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	entry := deal(601, 3501, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	first := deal(602, 3501, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	first.PositionByID, first.OrderTicket = 3502, 9910
	second := deal(603, 3502, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	second.PositionByID, second.OrderTicket = 3501, 9910
	trades, open, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailHedging, []contracts.Deal{entry, first, second}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("error = %v, want ErrRejectedDeal for missing paired position", err)
	}
	if trades != nil || len(open) != 0 {
		t.Fatalf("invalid close-by returned partial state: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedRejectsEmptyDealTypeWithoutChangingLegacyCompatibility(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

	t.Run("entry", func(t *testing.T) {
		entry := deal(690, 3590, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
		entry.Type = ""
		trades, open, err := metrics.ReconstructDealsValidated(
			contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry}, time.Time{},
		)
		if !errors.Is(err, metrics.ErrRejectedDeal) {
			t.Fatalf("empty entry deal type error = %v, want ErrRejectedDeal", err)
		}
		var rejection *metrics.DealReconstructionError
		if !errors.As(err, &rejection) || rejection.Index != 0 || rejection.Ticket != 690 {
			t.Fatalf("empty entry rejection = %#v, want input index 0 and ticket 690", rejection)
		}
		if trades != nil || len(open) != 0 {
			t.Fatalf("empty entry returned partial reconstruction: trades=%#v open=%#v", trades, open)
		}
	})

	t.Run("exit", func(t *testing.T) {
		entry := deal(691, 3591, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
		exit := dealWithProfit(692, 3591, contracts.DealEntryOut, 1, 101, at.Add(time.Minute), 1)
		exit.Type = ""
		trades, open, err := metrics.ReconstructDealsValidated(
			contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry, exit}, time.Time{},
		)
		if !errors.Is(err, metrics.ErrRejectedDeal) {
			t.Fatalf("empty exit deal type error = %v, want ErrRejectedDeal", err)
		}
		var rejection *metrics.DealReconstructionError
		if !errors.As(err, &rejection) || rejection.Index != 1 || rejection.Ticket != 692 {
			t.Fatalf("empty exit rejection = %#v, want input index 1 and ticket 692", rejection)
		}
		if trades != nil || len(open) != 0 {
			t.Fatalf("empty exit returned partial reconstruction: trades=%#v open=%#v", trades, open)
		}
	})

	t.Run("legacy compatibility", func(t *testing.T) {
		entry := deal(693, 3592, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
		entry.Type = ""
		trades, open := metrics.ReconstructDeals(
			contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry}, time.Time{},
		)
		if len(trades) != 0 || open[3592] == nil || open[3592].Quantity != 1 {
			t.Fatalf("legacy compatibility changed for empty deal type: trades=%#v open=%#v", trades, open)
		}
	})
}

func TestReconstructDealsValidatedRejectsUnsupportedAndMalformedDealTypes(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	unknownType := deal(701, 3601, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	unknownType.Type = contracts.DealType("UNKNOWN")
	_, _, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{unknownType}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("unknown deal type error = %v, want ErrRejectedDeal", err)
	}
	malformed := deal(702, 3602, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	malformed.Type = contracts.DealTypeSell
	_, _, err = metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{malformed}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("side/type mismatch error = %v, want ErrRejectedDeal", err)
	}
	unsupportedEntry := deal(703, 3603, contracts.OrderSideBuy, contracts.DealEntry("UNKNOWN"), 1, 100, at)
	_, _, err = metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{unsupportedEntry}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("unsupported entry error = %v, want ErrRejectedDeal", err)
	}
}

func TestReconstructDealsValidatedRejectsNonFiniteCostsAndPositionConflicts(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	overflowCost := deal(801, 3701, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	overflowCost.Commission, overflowCost.Fee = math.MaxFloat64, math.MaxFloat64
	_, _, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{overflowCost}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("non-finite cost error = %v, want ErrRejectedDeal", err)
	}
	first := deal(802, 3702, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	conflict := deal(803, 3702, contracts.OrderSideSell, contracts.DealEntryIn, 1, 101, at.Add(time.Minute))
	_, _, err = metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{first, conflict}, time.Time{})
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("position conflict error = %v, want ErrRejectedDeal", err)
	}
}

func TestReconstructDealsValidatedAcceptsNettingReversal(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	entry := deal(901, 3801, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	reversal := deal(902, 3801, contracts.OrderSideSell, contracts.DealEntryInOut, 2, 110, at.Add(time.Minute))
	reversal.Profit = 10
	trades, open, err := metrics.ReconstructDealsValidated(contracts.AccountMarginModeRetailNetting, []contracts.Deal{entry, reversal}, time.Time{})
	if err != nil {
		t.Fatalf("valid netting reversal rejected: %v", err)
	}
	if len(trades) != 1 || len(open) != 1 || open[3801] == nil || open[3801].Side != contracts.OrderSideSell || open[3801].Quantity != 1 {
		t.Fatalf("strict reversal reconstruction = trades=%#v open=%#v", trades, open)
	}
}

func TestDealReconstructionErrorSupportsErrorsIs(t *testing.T) {
	err := &metrics.DealReconstructionError{Index: 3, Ticket: 1003, Entry: contracts.DealEntryOut, Reason: "position mismatch"}
	if got, want := err.Error(), `deals[3] ticket 1003 entry "OUT" rejected: position mismatch`; got != want {
		t.Fatalf("reconstruction error = %q, want %q", got, want)
	}
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("errors.Is(%v, ErrRejectedDeal) = false", err)
	}
}

func TestReconstructDealsValidatedOrdersEqualTimeDealsByTicket(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	entry := deal(1101, 4001, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	exit := dealWithProfit(1102, 4001, contracts.DealEntryOut, 1, 101, at, 1)
	otherEntry := deal(1103, 4002, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, at)

	trades, open, err := metrics.ReconstructDealsValidated(
		contracts.AccountMarginModeRetailNetting,
		[]contracts.Deal{entry, otherEntry, exit},
		time.Time{},
	)
	if err != nil {
		t.Fatalf("equal-time history rejected: %v", err)
	}
	if len(trades) != 1 || trades[0].PositionID != 4001 ||
		len(open) != 1 || open[4002] == nil {
		t.Fatalf("equal-time ticket ordering = trades=%#v open=%#v", trades, open)
	}
}

// A strict close-by execution consumes both reciprocal deal records at once.
// The paired record must therefore satisfy the same non-empty DEAL_TYPE
// contract as the first record; legacy permissive validation is not sufficient.
func TestReconstructDealsValidatedRejectsCloseByPairWithEmptyDealTypeAtomically(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	long := deal(401, 3301, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
	short := deal(402, 3302, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, at)
	first := deal(403, 3301, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	first.PositionByID, first.OrderTicket = 3302, 9900
	second := deal(404, 3302, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
	second.PositionByID, second.OrderTicket = 3301, 9900
	second.Type = ""

	trades, open, err := metrics.ReconstructDealsValidated(
		contracts.AccountMarginModeRetailHedging,
		[]contracts.Deal{long, short, first, second},
		time.Time{},
	)
	if !errors.Is(err, metrics.ErrRejectedDeal) {
		t.Fatalf("empty paired close-by deal type error = %v, want ErrRejectedDeal", err)
	}
	var rejection *metrics.DealReconstructionError
	if !errors.As(err, &rejection) || rejection.Index != 3 ||
		rejection.Ticket != 404 || rejection.Entry != contracts.DealEntryOutBy {
		t.Fatalf("paired close-by rejection = %#v, want input index 3 and ticket 404", rejection)
	}
	if trades != nil || len(open) != 0 {
		t.Fatalf("invalid close-by history returned partial state: trades=%#v open=%#v", trades, open)
	}
}

func TestReconstructDealsValidatedRejectsInvalidPairedCloseByDealAtomically(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	cases := []struct {
		name   string
		mutate func(*contracts.Deal)
	}{
		{
			name: "known non-trading type",
			mutate: func(d *contracts.Deal) {
				d.Type = contracts.DealTypeBalance
			},
		},
		{
			name: "side and trading type mismatch",
			mutate: func(d *contracts.Deal) {
				d.Type = contracts.DealTypeSell
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			long := deal(501, 3401, contracts.OrderSideBuy, contracts.DealEntryIn, 1, 100, at)
			short := deal(502, 3402, contracts.OrderSideSell, contracts.DealEntryIn, 1, 110, at)
			first := deal(503, 3401, contracts.OrderSideSell, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
			first.PositionByID, first.OrderTicket = 3402, 9910
			second := deal(504, 3402, contracts.OrderSideBuy, contracts.DealEntryOutBy, 1, 105, at.Add(time.Minute))
			second.PositionByID, second.OrderTicket = 3401, 9910
			tc.mutate(&second)

			trades, open, err := metrics.ReconstructDealsValidated(
				contracts.AccountMarginModeRetailHedging,
				[]contracts.Deal{long, short, first, second},
				time.Time{},
			)
			if !errors.Is(err, metrics.ErrRejectedDeal) {
				t.Fatalf("invalid paired close-by deal error = %v, want ErrRejectedDeal", err)
			}
			var rejection *metrics.DealReconstructionError
			if !errors.As(err, &rejection) || rejection.Index != 3 ||
				rejection.Ticket != 504 || rejection.Entry != contracts.DealEntryOutBy {
				t.Fatalf("paired close-by rejection = %#v, want input index 3 and ticket 504", rejection)
			}
			if trades != nil || len(open) != 0 {
				t.Fatalf("invalid close-by history returned partial state: trades=%#v open=%#v", trades, open)
			}
		})
	}
}
