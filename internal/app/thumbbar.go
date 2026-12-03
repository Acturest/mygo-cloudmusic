package app

import (
	"bytes"
	"image/color"
	"image/png"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/player"
)

// The taskbar's thumbnail toolbar (Windows) runs under the live preview of
// the window: repeat, previous, play, next and the heart, in that order, as
// a player's row of controls. Its name is the window's title.

// thumbState is what the toolbar and the title showed last, so that a frame
// that changes none of it sends nothing to the shell.
type thumbState struct {
	track   int64
	playing bool
	repeat  player.RepeatMode
	liked   bool
	title   string
	mode    string      // which buttons show
	dark    bool        // the color the icons were drawn in
	accent  color.NRGBA // and the red that what is on takes
}

// thumbBar is the toolbar and whether it was set at all: its first call
// fixes the buttons' count and order, so it is made once, with every icon.
type thumbBar struct {
	set   bool
	state thumbState
	// retrying is whether a refused set waits to be tried again, and tries
	// counts the refusals: the shell refuses one made as the taskbar's
	// button comes, and takes the next.
	retrying bool
	tries    int
}

// thumbTries is how many times a refused toolbar is tried again, a second
// apart, before the app leaves it to a set that follows another change.
const thumbTries = 5

// The buttons the settings show under the preview: none, the transport's
// three, or all five.
const (
	thumbBarHidden  = "hidden"
	thumbBarMinimal = "minimal"
	thumbBarFull    = "full"
)

// thumbBarMode is the toolbar the settings ask for.
func (a *app) thumbBarMode() string {
	switch a.settings.ThumbBar {
	case thumbBarHidden, thumbBarFull:
		return a.settings.ThumbBar
	}
	return thumbBarMinimal
}

// thumbNow is the toolbar's state as what plays asks for it.
func (a *app) thumbNow() thumbState {
	st := thumbState{
		playing: a.pl.Playing(), repeat: a.pl.Repeat(), title: mygo.App.Name(), mode: a.thumbBarMode(), dark: a.pal.dark,
		accent: color.NRGBA{R: a.pal.accent.R, G: a.pal.accent.G, B: a.pal.accent.B, A: a.pal.accent.A},
	}
	if tr := a.pl.Current(); tr != nil {
		st.track, st.liked, st.title = tr.ID, a.isLiked(tr), tr.Name
	}
	return st
}

// syncThumbBar brings the window's title, which the taskbar's preview shows,
// and its thumbnail toolbar up with what plays. It runs each frame and sends
// to the shell only what changed.
func (a *app) syncThumbBar() {
	if runtime.GOOS != "windows" || a.win == nil {
		return
	}
	st := a.thumbNow()
	if a.thumb.set && st == a.thumb.state {
		return
	}
	if a.thumb.retrying {
		return
	}
	// The shell takes the toolbar once the window has its taskbar button,
	// which comes as the window shows: a call made before that is kept by
	// mygo for the button's arrival, and one made while the window is out
	// of the taskbar is set again when it shows.
	if !a.win.IsVisible() {
		a.thumb.set = false
		a.thumb.tries = 0
		return
	}
	if !a.thumb.set || st.title != a.thumb.state.title {
		a.win.SetTitle(st.title)
	}
	// The first call adds the buttons; later ones bring their icons, tips and
	// states up, the shell keeping the icons of those that did not change.
	if err := a.win.SetThumbBar(a.thumbButtons(st)); err != nil {
		if a.thumb.tries++; a.thumb.tries < thumbTries {
			a.retryThumbBar()
		}
		return
	}
	a.thumb.tries = 0
	a.thumb.set, a.thumb.state = true, st
}

// retryThumbBar sets the toolbar again once the shell has settled: a set
// made as the taskbar's button comes is refused, and the next one is not.
func (a *app) retryThumbBar() {
	a.thumb.retrying = true
	time.AfterFunc(time.Second, func() {
		a.post(func() {
			a.thumb.retrying = false
			a.syncThumbBar()
		})
	})
}

// thumbButtons is the toolbar for st: the five buttons, their tooltips
// telling what a click does from what it does now.
func (a *app) thumbButtons(st thumbState) []mygo.ThumbButton {
	ic := thumbIcons(st.dark, st.accent)
	repeat, repeatTip := ic.ink.repeat, "循环播放：关"
	switch st.repeat {
	case player.RepeatAll:
		repeat, repeatTip = ic.accent.repeat, "循环播放：列表"
	case player.RepeatOne:
		repeat, repeatTip = ic.accent.repeatOne, "循环播放：单曲"
	}
	play, playTip := ic.ink.play, "播放"
	if st.playing {
		play, playTip = ic.ink.pause, "暂停"
	}
	heart, heartTip := ic.ink.heart, "喜欢"
	if st.liked {
		heart, heartTip = ic.accent.heartFill, "取消喜欢"
	}
	idle := st.track == 0
	// The first set fixes the toolbar's five buttons; the settings hide the
	// ones they leave out.
	hidden := func(at int) bool {
		switch st.mode {
		case thumbBarHidden:
			return true
		case thumbBarMinimal:
			return at != 1 && at != 2 && at != 3
		}
		return false
	}
	return []mygo.ThumbButton{
		{Icon: repeat, ToolTip: repeatTip, Hidden: hidden(0), Click: func(*mygo.ThumbButton, *mygo.Window) {
			a.pl.CycleRepeat()
			a.syncThumbBar()
		}},
		{Icon: ic.ink.prev, ToolTip: "上一首", Disabled: idle, Hidden: hidden(1), Click: func(*mygo.ThumbButton, *mygo.Window) {
			a.pl.Prev()
			a.syncThumbBar()
		}},
		{Icon: play, ToolTip: playTip, Disabled: idle, Hidden: hidden(2), Click: func(*mygo.ThumbButton, *mygo.Window) {
			a.pl.TogglePlay()
			a.syncThumbBar()
		}},
		{Icon: ic.ink.next, ToolTip: "下一首", Disabled: idle, Hidden: hidden(3), Click: func(*mygo.ThumbButton, *mygo.Window) {
			a.pl.Next()
			a.syncThumbBar()
		}},
		{Icon: heart, ToolTip: heartTip, Disabled: idle, Hidden: hidden(4), Click: func(*mygo.ThumbButton, *mygo.Window) {
			if tr := a.pl.Current(); tr != nil {
				a.toggleLike(tr)
			}
			a.syncThumbBar()
		}},
	}
}

// thumbGlyphs are the toolbar's buttons as PNGs, which the shell takes as
// they are.
type thumbGlyphs struct {
	repeat, repeatOne, play, pause, prev, next, heart, heartFill []byte
}

// thumbIconSet is the toolbar's icons in the app's text color, white over a
// dark preview and near-black over a light one, and in its accent for what
// is on: the repeat that loops, and the heart that likes.
type thumbIconSet struct {
	ink, accent thumbGlyphs
}

type thumbIconKey struct {
	dark   bool
	accent color.NRGBA
}

var thumbIconSets = map[thumbIconKey]*thumbIconSet{}

// thumbIcons draws the toolbar's buttons for a preview of the given
// appearance, once: an icon is a 32-pixel PNG.
func thumbIcons(dark bool, accent color.NRGBA) *thumbIconSet {
	key := thumbIconKey{dark: dark, accent: accent}
	if set := thumbIconSets[key]; set != nil {
		return set
	}
	ink := color.NRGBA{R: 0x1d, G: 0x1d, B: 0x1f, A: 0xff}
	if dark {
		ink = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	}
	if accent.A == 0 {
		accent.A = 0xff
	}
	draw := func(icon *ui.SVG, c color.NRGBA) []byte {
		var buf bytes.Buffer
		if err := png.Encode(&buf, icon.Image(32, 32, c)); err != nil {
			return nil
		}
		return buf.Bytes()
	}
	glyphs := func(c color.NRGBA) thumbGlyphs {
		return thumbGlyphs{
			repeat: draw(iconRepeat, c), repeatOne: draw(iconRepeat1, c),
			play: draw(iconPlay, c), pause: draw(iconPause, c),
			prev: draw(iconPrev, c), next: draw(iconNext, c),
			heart: draw(iconHeart, c), heartFill: draw(iconHeartFill, c),
		}
	}
	set := &thumbIconSet{ink: glyphs(ink), accent: glyphs(accent)}
	thumbIconSets[key] = set
	return set
}
