package lyrics

import (
	"testing"
	"time"
)

// ParseKRC reads a KRC's lines, words and translations.
func TestParseKRC(t *testing.T) {
	lines := ParseKRC("[100,2000]<0,500,0>你<500,500,0>好\n[2100,1000]<0,400,0>世<400,600,0>界")
	if len(lines) != 2 || !lines[0].Timed || lines[0].At != 100*time.Millisecond {
		t.Fatalf("lines %+v", lines)
	}
	if len(lines[0].Words) != 2 || lines[0].Words[1].Start != 600*time.Millisecond || lines[0].Text != "你好" {
		t.Errorf("first line %+v", lines[0])
	}
	if lines[1].At != 2100*time.Millisecond || lines[1].Words[1].End != 3100*time.Millisecond {
		t.Errorf("second line %+v", lines[1])
	}
}

// Uneven tells word-timed lyrics from words spread evenly over the line.
func TestUneven(t *testing.T) {
	ms := time.Millisecond
	even := []Line{{Words: []Word{{End: 500 * ms}, {Start: 500 * ms, End: 1000 * ms}, {Start: 1000 * ms, End: 1500 * ms}}}}
	if Uneven(even) {
		t.Error("evenly spread words counted as word-timed")
	}
	uneven := []Line{{Words: []Word{{End: 100 * ms}, {Start: 100 * ms, End: 900 * ms}, {Start: 900 * ms, End: 1500 * ms}}}}
	if !Uneven(uneven) {
		t.Error("word-timed words counted as evenly spread")
	}
}
