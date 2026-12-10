package contracts_test

import (
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/contracts"
)

func TestAccountMarginModeContract(t *testing.T) {
	tests := []struct {
		name    string
		mode    contracts.AccountMarginMode
		valid   bool
		netting bool
	}{
		{"retail netting", contracts.AccountMarginModeRetailNetting, true, true},
		{"exchange", contracts.AccountMarginModeExchange, true, true},
		{"retail hedging", contracts.AccountMarginModeRetailHedging, true, false},
		{"unknown", contracts.AccountMarginMode("UNKNOWN"), false, false},
		{"empty", contracts.AccountMarginMode(""), false, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.mode.IsValid(); got != tt.valid {
				t.Errorf("IsValid() = %v, want %v", got, tt.valid)
			}
			if got := tt.mode.IsNetting(); got != tt.netting {
				t.Errorf("IsNetting() = %v, want %v", got, tt.netting)
			}
		})
	}
}

func TestDealTypeTradingContract(t *testing.T) {
	tests := []struct {
		dealType contracts.DealType
		want     bool
	}{
		{contracts.DealTypeBuy, true},
		{contracts.DealTypeSell, true},
		{contracts.DealTypeBalance, false},
		{contracts.DealTypeCommission, false},
		{contracts.DealType("UNKNOWN"), false},
		{contracts.DealType(""), false},
	}
	for _, tt := range tests {
		if got := tt.dealType.IsTrading(); got != tt.want {
			t.Errorf("IsTrading(%q) = %v, want %v", tt.dealType, got, tt.want)
		}
	}
}
