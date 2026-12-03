package app

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo"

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
	ic := thumbIcons(false)
	buttons := a.thumbButtons(a.thumbNow())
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

	a.pl.Cue([]netease.Track{{ID: 7, Name: "宝船", Duration: 200000}})
	a.liked = map[int64]bool{7: true}
	a.pl.Hold(0)
	a.pl.SetRepeat(player.RepeatOne)
	buttons = a.thumbButtons(a.thumbNow())
	if !bytes.Equal(buttons[0].Icon, ic.repeatOne) || buttons[0].ToolTip != "循环播放：单曲" {
		t.Error("the repeat button does not show the single repeat")
	}
	if !bytes.Equal(buttons[2].Icon, ic.pause) || buttons[2].ToolTip != "暂停" {
		t.Error("the play button does not show pause while playing")
	}
	if !bytes.Equal(buttons[4].Icon, ic.heartFill) || buttons[4].ToolTip != "取消喜欢" {
		t.Error("the heart does not show liked")
	}
	for i := 1; i < 5; i++ {
		if buttons[i].Disabled {
			t.Errorf("button %d is disabled while a song plays", i)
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
