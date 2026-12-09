package levels

// isStrong reports whether a zone has been touched at least twice. Repeated
// touches are preferred over single-swing levels when selecting nearby zones.
func isStrong(zone Zone) bool {
	return zone.Touches >= 2
}
