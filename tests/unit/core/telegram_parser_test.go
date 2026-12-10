package core_test

import (
	"testing"

	"github.com/Mohammad8917/MetaTrader-5-core/internal/telegram/commands"
)

func TestReanalysisTargetMatchesSourceCases(t *testing.T) {
	one := []string{"BTCUSDm"}
	two := []string{"BTCUSDm", "XAUUSDm"}
	cases := []struct {
		payload string
		pairs   []string
		pair    string
		note    string
	}{
		{"", one, "BTCUSDm", ""},
		{"", two, "", ""},
		{"xauusdm", two, "XAUUSDm", ""},
		{" XAUUSDm  in profit,\nclose it? ", two, "XAUUSDm", "in profit,\nclose it?"},
		{"XAUUSDm\nclose it?", two, "XAUUSDm", "close it?"},
		{"in profit, close it?", one, "BTCUSDm", "in profit, close it?"},
		{"in profit, close it?", two, "", "in profit, close it?"},
		{"\u2003XAUUSDm\u00a0note", two, "XAUUSDm", "note"},
	}
	for _, tc := range cases {
		pair, note := commands.ReanalysisTarget(tc.payload, tc.pairs)
		if pair != tc.pair || note != tc.note {
			t.Errorf("ReanalysisTarget(%q) = %q, %q; want %q, %q",
				tc.payload, pair, note, tc.pair, tc.note)
		}
	}
}
