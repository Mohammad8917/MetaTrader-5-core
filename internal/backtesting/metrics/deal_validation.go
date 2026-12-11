// Package metrics reconstructs backtest trades and computes equity statistics.
package metrics

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// ErrInvalidAccountMarginMode indicates that reconstruction was requested
// with an unsupported MT5 account margin mode.
var ErrInvalidAccountMarginMode = errors.New("invalid account margin mode")

// ErrZeroDealTicket indicates that a deal is missing its broker execution ID.
var ErrZeroDealTicket = errors.New("deal ticket is zero")

// ErrDuplicateDealTicket indicates that multiple input records claim the same
// broker execution ID.
var ErrDuplicateDealTicket = errors.New("duplicate deal ticket")

// ErrRejectedDeal indicates that a trading deal cannot be applied to the
// reconstructed position state without violating its transition contract.
var ErrRejectedDeal = errors.New("deal transition rejected")

// DealIdentityError identifies the exact input records that violate the
// broker deal-ticket identity contract.
type DealIdentityError struct {
	Index      int
	FirstIndex int
	Ticket     uint64
	Kind       error
}

func (err *DealIdentityError) Error() string {
	if errors.Is(err.Kind, ErrZeroDealTicket) {
		return fmt.Sprintf("deals[%d]: %v", err.Index, err.Kind)
	}
	return fmt.Sprintf("deals[%d]: %v %d (first seen at deals[%d])",
		err.Index, err.Kind, err.Ticket, err.FirstIndex)
}

// Unwrap supports errors.Is checks for the identity violation kind.
func (err *DealIdentityError) Unwrap() error {
	return err.Kind
}

// DealReconstructionError identifies a trading deal rejected by strict
// position-state reconstruction.
type DealReconstructionError struct {
	Index  int
	Ticket uint64
	Entry  contracts.DealEntry
	Reason string
}

func (err *DealReconstructionError) Error() string {
	return fmt.Sprintf("deals[%d] ticket %d entry %q rejected: %s",
		err.Index, err.Ticket, err.Entry, err.Reason)
}

// Unwrap supports errors.Is checks for rejected deal transitions.
func (err *DealReconstructionError) Unwrap() error {
	return ErrRejectedDeal
}

// ReconstructDealsValidated is the strict MT5 history entry point. It rejects
// zero or repeated DEAL_TICKET values and any trading deal that cannot be
// applied to the current position state. It returns no partial reconstruction
// on failure. Known non-trading deal types are ignored. DEAL_ORDER is not
// required to be unique because one order may generate multiple deals.
//
// ReconstructDeals remains available as a compatibility API for callers that
// historically supplied incomplete or synthetic deal records.
func ReconstructDealsValidated(
	mode contracts.AccountMarginMode,
	deals []contracts.Deal,
	from time.Time,
) ([]Trade, map[uint64]*OpenPosition, error) {
	positions := make(map[uint64]*OpenPosition)
	if !mode.IsValid() {
		return nil, positions, ErrInvalidAccountMarginMode
	}

	firstSeen := make(map[uint64]int, len(deals))
	for index, deal := range deals {
		if deal.Ticket == 0 {
			return nil, positions, &DealIdentityError{
				Index: index,
				Kind:  ErrZeroDealTicket,
			}
		}
		if firstIndex, exists := firstSeen[deal.Ticket]; exists {
			return nil, positions, &DealIdentityError{
				Index:      index,
				FirstIndex: firstIndex,
				Ticket:     deal.Ticket,
				Kind:       ErrDuplicateDealTicket,
			}
		}
		firstSeen[deal.Ticket] = index
	}

	trades, reconstructed, err := reconstructDealsStrict(mode, deals, from)
	if err != nil {
		return nil, positions, err
	}
	return trades, reconstructed, nil
}

func reconstructDealsStrict(
	mode contracts.AccountMarginMode,
	deals []contracts.Deal,
	from time.Time,
) ([]Trade, map[uint64]*OpenPosition, error) {
	positions := make(map[uint64]*OpenPosition)
	sorted := slices.Clone(deals)
	slices.SortStableFunc(sorted, func(a, b contracts.Deal) int {
		if comparison := a.ExecutedAt.Compare(b.ExecutedAt); comparison != 0 {
			return comparison
		}
		// DEAL_TICKET uniqueness was validated before sorting, so equal-time
		// records always have a strict, deterministic ticket order.
		if a.Ticket < b.Ticket {
			return -1
		}
		return 1
	})

	var closed []Trade
	handledCloseBy := make([]bool, len(sorted))
	for index, deal := range sorted {
		if handledCloseBy[index] {
			continue
		}
		if deal.Type != "" && !deal.Type.IsTrading() {
			if isKnownNonTradingDealType(deal.Type) {
				continue
			}
			return nil, positions, rejectedDeal(index, deal, "unknown deal type")
		}
		if !validDealInput(deal) {
			return nil, positions, rejectedDeal(index, deal, "invalid deal fields or side/type mismatch")
		}

		if deal.Entry == contracts.DealEntryOutBy {
			if mode != contracts.AccountMarginModeRetailHedging {
				return nil, positions, rejectedDeal(index, deal, "close-by requires a retail hedging account")
			}
			pairIndex := findCloseByPair(sorted, index)
			if pairIndex < 0 {
				return nil, positions, rejectedDeal(index, deal, "no unique reciprocal close-by execution pair")
			}
			pairTrades, accepted := applyCloseByPair(positions, deal, sorted[pairIndex], from)
			if !accepted {
				return nil, positions, rejectedDeal(index, deal, "close-by pair failed position or accounting validation")
			}
			handledCloseBy[pairIndex] = true
			closed = append(closed, pairTrades...)
			continue
		}

		cost := deal.Commission + deal.Fee - deal.Swap
		if !finite(cost) {
			return nil, positions, rejectedDeal(index, deal, "non-finite deal costs")
		}
		position := positions[deal.PositionID]
		switch deal.Entry {
		case contracts.DealEntryIn:
			if !applyDealEntryIn(mode, positions, deal, cost) {
				return nil, positions, rejectedDeal(index, deal, "entry conflicts with the active position state")
			}
		case contracts.DealEntryOut:
			trade, fullyClosed, accepted := applyDealEntryOutDetailed(position, deal, cost, from)
			if !accepted {
				return nil, positions, rejectedDeal(index, deal, "exit does not validly reduce the referenced position")
			}
			if fullyClosed {
				delete(positions, deal.PositionID)
			}
			if trade.Symbol != "" {
				closed = append(closed, trade)
			}
		case contracts.DealEntryInOut:
			trade, accepted := applyDealEntryInOut(mode, positions, position, deal, from)
			if !accepted {
				return nil, positions, rejectedDeal(index, deal, "reversal violates netting position or volume constraints")
			}
			if trade.Symbol != "" {
				closed = append(closed, trade)
			}
		default:
			return nil, positions, rejectedDeal(index, deal, "unsupported deal entry")
		}
	}
	return closed, positions, nil
}

func rejectedDeal(index int, deal contracts.Deal, reason string) *DealReconstructionError {
	return &DealReconstructionError{
		Index: index, Ticket: deal.Ticket, Entry: deal.Entry, Reason: reason,
	}
}

func isKnownNonTradingDealType(dealType contracts.DealType) bool {
	switch dealType {
	case contracts.DealTypeBalance, contracts.DealTypeCredit, contracts.DealTypeCharge,
		contracts.DealTypeCorrection, contracts.DealTypeBonus, contracts.DealTypeCommission,
		contracts.DealTypeCommissionDaily, contracts.DealTypeCommissionMonthly,
		contracts.DealTypeCommissionAgentDaily, contracts.DealTypeCommissionAgentMonthly,
		contracts.DealTypeInterest, contracts.DealTypeBuyCanceled, contracts.DealTypeSellCanceled,
		contracts.DealTypeDividend, contracts.DealTypeDividendFranked, contracts.DealTypeTax:
		return true
	default:
		return false
	}
}
