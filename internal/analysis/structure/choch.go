package structure

// classifyBreak labels the first break, a continuation (BOS), or a change of
// character (CHoCH) relative to the preceding break direction.
func classifyBreak(previous, current Direction) BreakKind {
	if previous == "" {
		return BreakFirst
	}
	if previous == current {
		return BreakBOS
	}
	return BreakCHoCH
}
