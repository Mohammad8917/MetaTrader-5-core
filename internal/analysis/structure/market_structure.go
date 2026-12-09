// Package structure detects confirmed breaks of market structure.
package structure

// BreakKind describes the relationship of a break to the preceding break.
type BreakKind string

const (
	// BreakFirst marks the first detected break, before direction is established.
	BreakFirst BreakKind = "break"
	// BreakBOS marks a break continuing the preceding break direction.
	BreakBOS BreakKind = "bos"
	// BreakCHoCH marks the first break against the preceding break direction.
	BreakCHoCH BreakKind = "choch"
)

// Direction is the direction in which a swing level was broken.
type Direction string

const (
	DirectionUp   Direction = "up"
	DirectionDown Direction = "down"
)

// Break is a candle close beyond a confirmed swing level. Indices refer to the
// chronological input slice; CandlesAgo is measured from its final candle.
type Break struct {
	Kind       BreakKind
	Direction  Direction
	Level      float64
	SwingIndex int
	BreakIndex int
	CandlesAgo int
}
