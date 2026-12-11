package metrics

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

// FuzzReconstructDealsValidatedSequences exercises state transitions across
// multiple broker executions, rather than only validating isolated deals.
func FuzzReconstructDealsValidatedSequences(f *testing.F) {
	f.Add([]byte{0, 3, 17, 29, 41})
	f.Add([]byte{1, 7, 31, 43, 59})
	f.Add([]byte{2, 5, 23, 47, 61})
	f.Add([]byte{3, 6, 19, 37, 53})
	f.Add([]byte{4, 2, 11, 31, 47})

	f.Fuzz(func(t *testing.T, data []byte) {
		scenario, volume, entryPrice, exitPrice := sequenceFuzzParameters(data)
		start := time.Unix(1_800_000_000, 0).UTC()
		deals := sequenceFuzzScenario(scenario, volume, entryPrice, exitPrice, start)
		verifySequenceFuzzResult(t, scenario, deals)
	})
}

func sequenceFuzzParameters(data []byte) (byte, float64, float64, float64) {
	scenario := byteAt(data, 0) % 5
	volume := 0.25 + float64(byteAt(data, 1)%8)*0.25
	entryPrice := 100 + float64(byteAt(data, 2))
	exitPrice := entryPrice + 1 + float64(byteAt(data, 3)%20)/10
	return scenario, volume, entryPrice, exitPrice
}

func verifySequenceFuzzResult(t *testing.T, scenario byte, deals []contracts.Deal) {
	t.Helper()
	trades, positions, err := ReconstructDealsValidated(
		marginModeForSequence(scenario), deals, time.Time{},
	)
	if scenario == 4 {
		assertRejectedSequenceIsAtomic(t, trades, positions, err)
		return
	}
	if err != nil {
		t.Fatalf("valid multi-deal scenario %d rejected: %v", scenario, err)
	}
	assertSequencePermutationInvariant(t, scenario, deals, trades, positions)
	assertSequenceResult(t, scenario, volumeFromSequence(deals), trades, positions)
}

func assertRejectedSequenceIsAtomic(
	t *testing.T,
	trades []Trade,
	positions map[uint64]*OpenPosition,
	err error,
) {
	t.Helper()
	if !errors.Is(err, ErrRejectedDeal) {
		t.Fatalf("invalid multi-deal history error = %v, want ErrRejectedDeal", err)
	}
	if trades != nil || len(positions) != 0 {
		t.Fatalf("rejected history exposed partial results: trades=%#v positions=%#v", trades, positions)
	}
}

func assertSequencePermutationInvariant(
	t *testing.T,
	scenario byte,
	deals []contracts.Deal,
	trades []Trade,
	positions map[uint64]*OpenPosition,
) {
	t.Helper()
	permuted := slices.Clone(deals)
	slices.Reverse(permuted)
	permutedTrades, permutedPositions, err := ReconstructDealsValidated(
		marginModeForSequence(scenario), permuted, time.Time{},
	)
	if err != nil {
		t.Fatalf("permuted valid scenario %d rejected: %v", scenario, err)
	}
	if !reflect.DeepEqual(trades, permutedTrades) ||
		!reflect.DeepEqual(positions, permutedPositions) {
		t.Fatalf("input permutation changed reconstruction: trades=%#v positions=%#v; permuted trades=%#v positions=%#v",
			trades, positions, permutedTrades, permutedPositions)
	}
}

func assertSequenceResult(
	t *testing.T,
	scenario byte,
	volume float64,
	trades []Trade,
	positions map[uint64]*OpenPosition,
) {
	t.Helper()
	switch scenario {
	case 0, 1:
		if len(trades) != 1 || len(positions) != 0 {
			t.Fatalf("closed netting scenario result: trades=%#v positions=%#v", trades, positions)
		}
	case 2:
		position := positions[7001]
		if len(trades) != 1 || len(positions) != 1 || position == nil ||
			position.Side != contracts.OrderSideSell || position.Quantity != volume {
			t.Fatalf("netting reversal result: trades=%#v positions=%#v", trades, positions)
		}
	case 3:
		if len(trades) != 2 || len(positions) != 0 {
			t.Fatalf("close-by result: trades=%#v positions=%#v", trades, positions)
		}
	}
}

func volumeFromSequence(deals []contracts.Deal) float64 {
	if len(deals) == 0 {
		return 0
	}
	switch deals[0].Entry {
	case contracts.DealEntryIn:
		if len(deals) > 1 && deals[1].Entry == contracts.DealEntryIn {
			return deals[0].Volume
		}
		return deals[0].Volume
	default:
		return deals[0].Volume
	}
}

func sequenceFuzzScenario(
	scenario byte,
	volume, entryPrice, exitPrice float64,
	start time.Time,
) []contracts.Deal {
	switch scenario {
	case 0:
		return []contracts.Deal{
			sequenceFuzzDeal(1, 7001, contracts.OrderSideBuy, contracts.DealEntryIn, volume, entryPrice, start),
			sequenceFuzzDeal(2, 7001, contracts.OrderSideSell, contracts.DealEntryOut, volume, exitPrice, start.Add(time.Second)),
		}
	case 1:
		return []contracts.Deal{
			sequenceFuzzDeal(1, 7001, contracts.OrderSideBuy, contracts.DealEntryIn, 2*volume, entryPrice, start),
			sequenceFuzzDeal(2, 7001, contracts.OrderSideSell, contracts.DealEntryOut, volume, exitPrice, start.Add(time.Second)),
			sequenceFuzzDeal(3, 7001, contracts.OrderSideSell, contracts.DealEntryOut, volume, exitPrice+1, start.Add(2*time.Second)),
		}
	case 2:
		return []contracts.Deal{
			sequenceFuzzDeal(1, 7001, contracts.OrderSideBuy, contracts.DealEntryIn, volume, entryPrice, start),
			sequenceFuzzDeal(2, 7001, contracts.OrderSideSell, contracts.DealEntryInOut, 2*volume, exitPrice, start.Add(time.Second)),
		}
	case 3:
		long := sequenceFuzzDeal(1, 7001, contracts.OrderSideBuy, contracts.DealEntryIn, volume, entryPrice, start)
		short := sequenceFuzzDeal(2, 7002, contracts.OrderSideSell, contracts.DealEntryIn, volume, exitPrice, start)
		closeLong := sequenceFuzzDeal(3, 7001, contracts.OrderSideSell, contracts.DealEntryOutBy, volume, exitPrice, start.Add(time.Second))
		closeShort := sequenceFuzzDeal(4, 7002, contracts.OrderSideBuy, contracts.DealEntryOutBy, volume, entryPrice, start.Add(time.Second))
		closeLong.PositionByID, closeShort.PositionByID = 7002, 7001
		closeLong.OrderTicket, closeShort.OrderTicket = 9900, 9900
		return []contracts.Deal{long, short, closeLong, closeShort}
	default:
		entry := sequenceFuzzDeal(1, 7001, contracts.OrderSideBuy, contracts.DealEntryIn, volume, entryPrice, start)
		exit := sequenceFuzzDeal(2, 7001, contracts.OrderSideSell, contracts.DealEntryOut, volume, exitPrice, start.Add(time.Second))
		orphanExit := sequenceFuzzDeal(3, 7002, contracts.OrderSideSell, contracts.DealEntryOut, volume, exitPrice, start.Add(2*time.Second))
		return []contracts.Deal{entry, exit, orphanExit}
	}
}

func sequenceFuzzDeal(
	ticket, positionID uint64,
	side contracts.OrderSide,
	entry contracts.DealEntry,
	volume, price float64,
	executedAt time.Time,
) contracts.Deal {
	dealType := contracts.DealTypeBuy
	if side == contracts.OrderSideSell {
		dealType = contracts.DealTypeSell
	}
	return contracts.Deal{
		Ticket: ticket, PositionID: positionID, Symbol: "EURUSD",
		Type: dealType, Side: side, Entry: entry,
		Volume: volume, Price: price, Profit: 1,
		ExecutedAt: executedAt,
	}
}

func marginModeForSequence(scenario byte) contracts.AccountMarginMode {
	if scenario == 3 {
		return contracts.AccountMarginModeRetailHedging
	}
	return contracts.AccountMarginModeRetailNetting
}

func byteAt(data []byte, index int) byte {
	if len(data) == 0 {
		return 0
	}
	return data[index%len(data)]
}
