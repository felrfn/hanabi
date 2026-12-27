package api

import "time"

func pruneWindow(entries []time.Time, cutoff time.Time) []time.Time {
	out := entries[:0]
	for _, entry := range entries {
		if entry.After(cutoff) {
			out = append(out, entry)
		}
	}
	return out
}

func sweepWindow(hits map[string][]time.Time, cutoff time.Time) {
	for key, entries := range hits {
		if len(entries) == 0 || !entries[len(entries)-1].After(cutoff) {
			delete(hits, key)
		}
	}
}
