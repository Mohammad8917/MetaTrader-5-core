// Package metrics reconstructs backtest trades and computes equity statistics.
package metrics

import (
	"errors"
	"fmt"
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

// ReconstructDealsValidated is the strict MT5 history entry point. It rejects
// a zero or repeated DEAL_TICKET before reconstruction, so no partial result
// can be mistaken for a complete history. DEAL_ORDER is deliberately not
// required to be unique: one order may generate multiple execution deals.
//
// ReconstructDeals remains available as a compatibility API for existing
// callers that historically supplied incomplete or synthetic deal records.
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

	trades, reconstructed := ReconstructDeals(mode, deals, from)
	return trades, reconstructed, nil
}
