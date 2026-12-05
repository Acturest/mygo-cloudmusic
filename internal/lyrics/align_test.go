package lyrics

import (
	"testing"
	"time"
)

// The word-timed lines are taken as they come, even where they tell other
// times than the timed lines: nothing checks them against the timed lines.
func TestBuildTakesWordTimesAsTheyAre(t *testing.T) {
	lrc := "[00:10.00]从不 主动 示弱\n[03:02.95]あなたから\n[03:05.70]終電まで\n[03:09.20]悲しみが\n[03:12.52]もう遠く\n"
	yrc := "[10000,3000](10000,900,0)从(10900,900,0)不(11800,900,0)\n" +
		"[154630,6300](154630,1260,0)あなたから\n" +
		"[160960,270](160960,67,0)終電まで\n" +
		"[161460,3130](161460,780,0)悲しみが\n" +
		"[164590,3320](164590,830,0)もう遠く\n"
	lines := Build(lrc, "", yrc)
	if len(lines) != 5 || !lines[0].Timed {
		t.Fatalf("lines %+v", lines)
	}
	if lines[1].At != 154630*time.Millisecond {
		t.Errorf("line at %v, want the word-timed 2:34.63", lines[1].At)
	}
	if words := lines[1].Words; len(words) != 1 || words[0].Start != 154630*time.Millisecond {
		t.Errorf("words %+v", words)
	}
}

func TestLineEndKeepsALongBreak(t *testing.T) {
	// 場末 - DADARAY: 2:29.03 必要以上の乾杯, then nothing till 3:02.95.
	end := lineEnd("必要以上の乾杯", 149030*time.Millisecond, 182950*time.Millisecond, true)
	if end != 154530*time.Millisecond {
		t.Errorf("line ends at %v, want 2:34.53", end)
	}
	if end := lineEnd("一", 10*time.Second, 0, false); end != 15*time.Second {
		t.Errorf("last line ends at %v, want 15s", end)
	}
}

func TestBuildKeepsWordTimesThatAgree(t *testing.T) {
	lrc := "[00:10.00]从不\n[00:20.00]主动\n[00:30.00]示弱\n[00:40.00]曾经\n"
	yrc := "[10010,900](10010,450,0)从(10460,450,0)不\n" +
		"[20000,900](20000,450,0)主(20450,450,0)动\n" +
		"[30000,900](30000,450,0)示(30450,450,0)弱\n" +
		"[40000,900](40000,450,0)曾(40450,450,0)经\n"
	lines := Build(lrc, "", yrc)
	if len(lines) != 4 || !lines[0].Timed || lines[0].At != 10010*time.Millisecond {
		t.Fatalf("lines %+v", lines)
	}
}

func TestSpreadWordsGivesPunctuationLittleTime(t *testing.T) {
	s := time.Second
	w := SpreadWords("悲しみが、", 0, 4*s)
	if len(w) != 5 {
		t.Fatalf("words %+v", w)
	}
	if last := w[4]; last.Text != "、" || last.End-last.Start > 60*time.Millisecond {
		t.Errorf("punctuation took %v", last.End-last.Start)
	}
	if w[0].End-w[0].Start <= 0 || w[0].Start != 0 {
		t.Errorf("first word %+v", w[0])
	}
	if joined := wordsText(w); joined != "悲しみが、" {
		t.Errorf("words join to %q", joined)
	}
}

func wordsText(words []Word) string {
	text := ""
	for _, w := range words {
		text += w.Text
	}
	return text
}
func TestPairTranslationsGivesLinesTheirOwn(t *testing.T) {
	// Two lines a moment apart, each with the translation that follows it:
	// the second no longer has to do without.
	times := []time.Duration{10 * time.Second, 10400 * time.Millisecond}
	entries := parseLRC("[00:10.10]one\n[00:10.50]two\n")
	got := pairTranslations(times, entries)
	if got[0] != "one" || got[1] != "two" {
		t.Fatalf("translations were %q, want one and two", got)
	}
}

func TestPairTranslationsUsesEachTranslationOnce(t *testing.T) {
	// Lines starting together take the closer translation, and the other
	// line waits for one of its own rather than taking a neighbour's.
	times := []time.Duration{10 * time.Second, 10050 * time.Millisecond}
	entries := parseLRC("[00:10.02]shared\n")
	got := pairTranslations(times, entries)
	if got[0] != "shared" || got[1] != "" {
		t.Fatalf("translations were %q, want shared and nothing", got)
	}
}

func TestPairTranslationsLetsFarLinesWait(t *testing.T) {
	// A line whose translation is further off than the window stays
	// without one, as a translation of another line does.
	times := []time.Duration{10 * time.Second, 60 * time.Second}
	entries := parseLRC("[00:15.00]elsewhere\n")
	got := pairTranslations(times, entries)
	if got[0] != "" || got[1] != "" {
		t.Fatalf("translations were %q, want none", got)
	}
}
