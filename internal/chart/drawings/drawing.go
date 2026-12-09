// Package drawings defines chart annotations independently of the chart backend.
package drawings

// Kind identifies the geometry and price fields of a drawing.
type Kind string

const (
	KindZone   Kind = "zone"
	KindSupply Kind = "supply"
	KindDemand Kind = "demand"
	KindLevel  Kind = "level"
	KindMarker Kind = "marker"
)

// Bias describes the directional interpretation of a drawing.
type Bias string

const (
	BiasBullish Bias = "bullish"
	BiasBearish Bias = "bearish"
	BiasNeutral Bias = "neutral"
)

// ZoneState is the lifecycle state of a supply or demand zone.
type ZoneState string

const (
	ZoneFresh  ZoneState = "fresh"
	ZoneTested ZoneState = "tested"
	ZoneBroken ZoneState = "broken"
)

// Drawing is a time-bounded chart annotation. Zone-like drawings use Low and
// High; levels and markers use Price. State applies only to supply/demand.
type Drawing struct {
	ID        string     `json:"id"`
	Kind      Kind       `json:"kind"`
	Label     string     `json:"label"`
	Bias      Bias       `json:"bias"`
	Timeframe string     `json:"timeframe"`
	From      string     `json:"from"`
	To        *string    `json:"to,omitempty"`
	Price     *float64   `json:"price,omitempty"`
	Low       *float64   `json:"low,omitempty"`
	High      *float64   `json:"high,omitempty"`
	State     *ZoneState `json:"state,omitempty"`
}
