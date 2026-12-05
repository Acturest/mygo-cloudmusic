package lyrics

import "time"

// KeepTranslations gives the lines of more, word-timed lyrics from
// elsewhere, the translations of from, NetEase's, if it has any: each goes
// to the line of more of the same words, else the nearest its time, the
// sources' offset taken off (align), in place of more's own (Kugou's are
// often a machine's). Without any in from, more keeps its own.
func KeepTranslations(more, from []Line) []Line {
	has := false
	for _, f := range from {
		has = has || f.Translation != ""
	}
	if !has {
		return KeepRoman(more, from)
	}
	for i := range more {
		more[i].Translation = ""
	}
	pair, _, _ := align(more, from)
	for i, f := range from {
		if best := pair[i]; f.Translation != "" && best >= 0 && more[best].Translation == "" {
			more[best].Translation = f.Translation
		}
	}
	return KeepRoman(more, from)
}

// KeepRoman gives the lines of more the romanizations of from, each to the
// line paired with it as translations are, where more has none of its own.
func KeepRoman(more, from []Line) []Line {
	pair, _, _ := align(more, from)
	for i, f := range from {
		if f.Roma == "" {
			continue
		}
		if best := pair[i]; best >= 0 && more[best].Roma == "" {
			more[best].Roma = f.Roma
		}
	}
	return more
}

// AddRoman pairs lines with the romanization roman, an LRC: each of its
// lines goes to the line nearest its time, as translations do.
func AddRoman(lines []Line, roman string) []Line {
	for _, r := range parseLRC(roman) {
		if r.Text == "" {
			continue
		}
		if best := nearest(lines, r.At); best >= 0 && lines[best].Roma == "" {
			lines[best].Roma = r.Text
		}
	}
	return lines
}

// nearest returns the line of lines nearest at, within a second and a half,
// or -1.
func nearest(lines []Line, at time.Duration) int {
	best, bestGap := -1, 1500*time.Millisecond
	for i := range lines {
		gap := lines[i].At - at
		if gap < 0 {
			gap = -gap
		}
		if gap < bestGap {
			best, bestGap = i, gap
		}
	}
	return best
}
