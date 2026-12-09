package protection

// BreakevenLevel returns the entry price moved by the configured ATR margin
// and costs, rounded toward greater protection for the position.
func BreakevenLevel(side Side, entry, margin, atr, costs, tick float64) float64 {
	return RoundProtective(side, entry+sign(side)*(margin*atr+costs), tick)
}
