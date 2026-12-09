package contracts

import "time"

// Candle is one OHLCV bar supplied by the configured market-data adapter.
// Prices are expressed in the symbol's native quote currency and volume keeps
// the unit supplied by the MT5 adapter (tick or real volume).
type Candle struct {
	Symbol    string
	Time      time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    float64
}
