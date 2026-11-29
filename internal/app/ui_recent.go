package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// recentPage lists the songs played on this computer, the latest first.
func (a *app) recentPage(c *ui.Context) {
	a.loadHistory()
	tracks := make([]netease.Track, 0, len(a.recent.played))
	for _, p := range a.recent.played {
		tracks = append(tracks, p.Track)
	}
	header := func(c *ui.Context) {
		p := a.pal
		a.heading(c, "最近播放", fmt.Sprintf("%d 首 · 本机播放记录", len(tracks)))
		ui.Row(c).Wrap().GapX(10).GapY(8).Margin(0, 0, 18, 0).Children(func() {
			if len(tracks) == 0 {
				return
			}
			if pillButton(c.Key("play"), iconPlay, "播放全部", p.accent, p.onAccent).Clicked() {
				if a.pl.Shuffle() {
					a.pl.ToggleShuffle()
				}
				a.play(tracks, firstPlayable(tracks), "list", 0)
			}
			if pillButton(c.Key("shuffle"), iconShuffle, "随机播放", p.hover.Over(p.bg), p.text).Clicked() {
				if !a.pl.Shuffle() {
					a.pl.ToggleShuffle()
				}
				a.play(tracks, firstPlayable(tracks), "list", 0)
			}
			if pillButton(c.Key("clear"), iconTrash, "清空记录", p.hover.Over(p.bg), p.text).Clicked() {
				a.clearHistory()
			}
		})
	}
	if len(tracks) == 0 {
		a.trackRows(c, nil, true, header, func(c *ui.Context) { a.empty(c, "还没有播放记录") })
		return
	}
	v := a.playlistView()
	shown := a.listShown(tracks, v)
	a.trackListRows(c, shown, v.groups, true, header,
		func(c *ui.Context) { a.listTools(c, tracks, shown) }, a.noMatch(shown, tracks)...)
}

// weekTitle names a week: this one, the last, or how many ago.
func weekTitle(offset int) string {
	switch offset {
	case 0:
		return "本周"
	case 1:
		return "上周"
	}
	return fmt.Sprintf("%d 周前", offset)
}

var weekdayShort = [...]string{"一", "二", "三", "四", "五", "六", "日"}
