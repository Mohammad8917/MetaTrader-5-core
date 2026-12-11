package metrics

import (
	"math"
	"testing"
	"time"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func FuzzReconstructDealsValidated(f *testing.F) {
	f.Add(uint64(1), math.Float64bits(1), math.Float64bits(100), "BUY", "IN")
	f.Add(uint64(0), math.Float64bits(math.NaN()), math.Float64bits(math.Inf(1)), "INVALID", "UNKNOWN")
	f.Fuzz(func(t *testing.T, ticket, volumeBits, priceBits uint64, side, entry string) {
		input := contracts.Deal{
			Ticket: ticket, PositionID: 1, Symbol: "EURUSD",
			Side: contracts.OrderSide(side), Entry: contracts.DealEntry(entry),
			Volume: math.Float64frombits(volumeBits), Price: math.Float64frombits(priceBits),
			ExecutedAt: time.Unix(1, 0),
		}

		trades, positions, err := ReconstructDealsValidated(
			contracts.AccountMarginModeRetailNetting, []contracts.Deal{input}, time.Time{},
		)
		if err != nil {
			if trades != nil || len(positions) != 0 {
				t.Fatalf("rejected input returned partial reconstruction: trades=%#v positions=%#v", trades, positions)
			}
			return
		}
		if len(trades) != 0 {
			t.Fatalf("single deal unexpectedly produced completed trades: %#v", trades)
		}
	})
}

func BenchmarkReconstructDealsValidated(b *testing.B) {
	const dealCount = 512
	deals := make([]contracts.Deal, dealCount)
	start := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	for index := range deals {
		deals[index] = contracts.Deal{
			Ticket: uint64(index + 1), OrderTicket: 9000, PositionID: 5001,
			Type: contracts.DealTypeBuy, Symbol: "EURUSD", Side: contracts.OrderSideBuy,
			Entry: contracts.DealEntryIn, Volume: 0.01, Price: 1.1,
			ExecutedAt: start.Add(time.Duration(index) * time.Millisecond),
		}
	}

	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		if _, _, err := ReconstructDealsValidated(
			contracts.AccountMarginModeRetailNetting, deals, time.Time{},
		); err != nil {
			b.Fatal(err)
		}
	}
}
