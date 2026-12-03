package app

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
)

// The taskbar's preview names the song playing, and the app when none does.
func TestThumbTitleFollowsTheSong(t *testing.T) {
	a := newTestApp()
	if got, want := a.thumbNow().title, mygo.App.Name(); got != want {
		t.Errorf("no song: title %q, want %q", got, want)
	}
	a.pl.Cue([]netease.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	if got := a.thumbNow().title; got != "宝船" {
		t.Errorf("playing: title %q, want 宝船", got)
	}
}

// The toolbar holds the five buttons, its transport idle until a song plays.
func TestThumbButtonsFollowThePlayer(t *testing.T) {
	a := newTestApp()
	a.pal = paletteFor(&ui.Theme{})
	st := a.thumbNow()
	ic := thumbIcons(st.dark, st.accent)
	buttons := a.thumbButtons(st)
	if len(buttons) != 5 {
		t.Fatalf("%d buttons, want 5", len(buttons))
	}
	for i, b := range buttons {
		if len(b.Icon) == 0 {
			t.Errorf("button %d has no icon", i)
		}
	}
	if buttons[0].ToolTip != "循环播放：关" || buttons[1].ToolTip != "上一首" ||
		buttons[2].ToolTip != "播放" || buttons[3].ToolTip != "下一首" || buttons[4].ToolTip != "喜欢" {
		t.Errorf("tooltips %q, %q, %q, %q, %q", buttons[0].ToolTip, buttons[1].ToolTip,
			buttons[2].ToolTip, buttons[3].ToolTip, buttons[4].ToolTip)
	}
	if !buttons[1].Disabled || !buttons[2].Disabled || !buttons[3].Disabled || !buttons[4].Disabled {
		t.Error("the transport takes a click with nothing playing")
	}
	if !bytes.Equal(buttons[0].Icon, ic.ink.repeat) {
		t.Error("the repeat button takes the accent with the repeat off")
	}
	if !bytes.Equal(buttons[4].Icon, ic.ink.heart) {
		t.Error("the heart takes the accent without a like")
	}

	a.pl.Cue([]netease.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	a.liked = map[int64]bool{7: true}
	a.pl.Hold(0)
	a.pl.SetRepeat(player.RepeatOne)
	buttons = a.thumbButtons(a.thumbNow())
	if !bytes.Equal(buttons[0].Icon, ic.accent.repeatOne) || buttons[0].ToolTip != "循环播放：单曲" {
		t.Error("the repeat button does not show the single repeat in the accent")
	}
	if !bytes.Equal(buttons[2].Icon, ic.ink.pause) || buttons[2].ToolTip != "暂停" {
		t.Error("the play button does not show pause while playing")
	}
	if !bytes.Equal(buttons[4].Icon, ic.accent.heartFill) || buttons[4].ToolTip != "取消喜欢" {
		t.Error("the heart does not show liked in the accent")
	}
	if bytes.Equal(ic.ink.heartFill, ic.accent.heartFill) {
		t.Error("the liked heart is not drawn in the accent")
	}
	a.pl.SetRepeat(player.RepeatAll)
	if got := a.thumbButtons(a.thumbNow())[0]; !bytes.Equal(got.Icon, ic.accent.repeat) {
		t.Error("the list repeat is not drawn in the accent")
	}
	for i := 1; i < 5; i++ {
		if buttons[i].Disabled {
			t.Errorf("button %d is disabled while a song plays", i)
		}
	}
}

// The settings choose which of the five buttons show: none, the transport's
// three, or all five.
func TestThumbBarModes(t *testing.T) {
	a := newTestApp()
	want := func(name, mode string, hiddenAt ...int) {
		t.Helper()
		a.settings.ThumbBar = mode
		buttons := a.thumbButtons(a.thumbNow())
		if len(buttons) != 5 {
			t.Fatalf("%s: %d buttons, want 5", name, len(buttons))
		}
		hidden := map[int]bool{}
		for _, at := range hiddenAt {
			hidden[at] = true
		}
		for i, b := range buttons {
			if b.Hidden != hidden[i] {
				t.Errorf("%s: button %d hidden=%v, want %v", name, i, b.Hidden, hidden[i])
			}
		}
	}
	want("unset", "", 0, 4)
	want("minimal", thumbBarMinimal, 0, 4)
	want("full", thumbBarFull)
	want("hidden", thumbBarHidden, 0, 1, 2, 3, 4)
	if got := defaultSettings().ThumbBar; got != thumbBarMinimal {
		t.Errorf("the default is %q, want minimal", got)
	}
}

// The liked heart and the repeat that loops are red; the rest take the
// preview's color.
func TestThumbAccentIconsAreRed(t *testing.T) {
	a := newTestApp()
	a.pal = paletteFor(&ui.Theme{})
	st := a.thumbNow()
	ic := thumbIcons(st.dark, st.accent)
	red := func(icon []byte) bool {
		img, err := png.Decode(bytes.NewReader(icon))
		if err != nil {
			t.Fatalf("decoding an icon: %v", err)
		}
		var r, g, b, n int
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				rr, gg, bb, aa := img.At(x, y).RGBA()
				if aa == 0 {
					continue
				}
				r += int(rr >> 8)
				g += int(gg >> 8)
				b += int(bb >> 8)
				n++
			}
		}
		return n > 0 && r/n > g/n+40 && r/n > b/n+40
	}
	for name, icon := range map[string][]byte{
		"heart": ic.accent.heartFill, "repeat": ic.accent.repeat, "repeat one": ic.accent.repeatOne,
	} {
		if !red(icon) {
			t.Errorf("the accent %s is not red", name)
		}
	}
	for name, icon := range map[string][]byte{"heart": ic.ink.heart, "repeat": ic.ink.repeat} {
		if red(icon) {
			t.Errorf("the ink %s is red", name)
		}
	}
}

// The repeat button cycles the player's repeat mode.
func TestThumbRepeatCycles(t *testing.T) {
	a := newTestApp()
	a.pl.Cue([]netease.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	b := a.thumbButtons(a.thumbNow())[0]
	b.Click(nil, nil)
	if got := a.pl.Repeat(); got != player.RepeatAll {
		t.Errorf("repeat %v, want RepeatAll", got)
	}
}
