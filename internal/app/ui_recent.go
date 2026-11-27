package app

import (
	"fmt"
	"strings"
	"time"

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

// weekPage is 听歌周报: what the listener played in a week, its length, the
// songs and artists played most, and how long each day of it took.
func (a *app) weekPage(c *ui.Context) {
	p := a.pal
	offset := a.weekTab
	if offset < 0 {
		offset = 0
	}
	st := a.weekStats(offset)
	songs := make([]netease.Track, 0, len(st.Top))
	for _, s := range st.Top {
		songs = append(songs, s.Track)
	}
	a.scrollPage(c, func() {
		ui.Text(c, "听歌周报").FontSize(12).FontWeight(600).TextColor(p.accent)
		ui.Text(c, weekTitle(offset)).FontSize(30).FontWeight(800).LetterSpacing(-0.6)
		ui.Text(c, fmt.Sprintf("%s — %s · 共 %s", st.Start.Format("1月2日"), st.Start.AddDate(0, 0, 6).Format("1月2日"),
			longSpan(time.Duration(st.Seconds)*time.Second))).FontSize(13).TextColor(p.muted)
		ui.Row(c).Wrap().GapX(10).GapY(8).Margin(14, 0, 20, 0).Children(func() {
			if len(songs) > 0 {
				if pillButton(c.Key("play"), iconPlay, "播放全部", p.accent, p.onAccent).Clicked() {
					if a.pl.Shuffle() {
						a.pl.ToggleShuffle()
					}
					a.play(songs, firstPlayable(songs), "list", 0)
				}
				if pillButton(c.Key("shuffle"), iconShuffle, "随机播放", p.hover.Over(p.bg), p.text).Clicked() {
					if !a.pl.Shuffle() {
						a.pl.ToggleShuffle()
					}
					a.play(songs, firstPlayable(songs), "list", 0)
				}
			}
			for i := 0; i < 5; i++ {
				bg, fg := p.hover.Over(p.bg), p.text
				if i == offset {
					bg, fg = p.accent, p.onAccent
				}
				if pillButton(c.Key("week:"+fmt.Sprint(i)), nil, weekTitle(i), bg, fg).Clicked() {
					a.weekTab = i
				}
			}
		})

		// What the week adds up to.
		ui.Row(c).Gap(10).Margin(0, 0, 24, 0).Children(func() {
			var top string
			if len(st.Artists) > 0 {
				top = st.Artists[0].Name
			}
			a.weekTile(c, p, "总时长", longSpan(time.Duration(st.Seconds)*time.Second))
			a.weekTile(c, p, "播放次数", fmt.Sprintf("%d 次", st.Plays))
			a.weekTile(c, p, "听过的歌", fmt.Sprintf("%d 首", st.Tracks))
			a.weekTile(c, p, "最常听的歌手", emptyDash(top))
		})

		// How long each day of the week took.
		var maxDay int64 = 1
		for _, d := range st.Days {
			maxDay = max(maxDay, d)
		}
		a.section(c, "每天听了多久")
		ui.Row(c).Height(130).Gap(10).AlignItems(ui.End).Margin(0, 0, 30, 0).Children(func() {
			for i := 0; i < 7; i++ {
				h := float32(4)
				if st.Days[i] > 0 {
					h = 8 + float32(st.Days[i])/float32(maxDay)*96
				}
				ui.Column(c).Grow(1).AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Box(c).Width(22).Height(h).Radius(5).Background(p.accent.Alpha(0.75))
					ui.Text(c, weekdayShort[i]).FontSize(11).TextColor(p.faint)
				})
			}
		})

		if st.Plays == 0 {
			a.empty(c, "这一周还没有播放记录")
			return
		}
		a.section(c, "最常听的歌")
		ui.Column(c).Gap(2).Margin(0, 0, 26, 0).Children(func() {
			for i := range st.Top {
				if i == 10 {
					break
				}
				a.weekSongRow(c, st.Top, i)
			}
		})
		a.section(c, "最常听的歌手")
		ui.Column(c).Gap(2).Margin(0, 0, 26, 0).Children(func() {
			for rank, ar := range st.Artists {
				row := ui.Row(c).Padding(8, 12).Gap(14).Radius(10).AlignItems(ui.Center)
				if row.Hovered() {
					row.Background(p.hover)
				}
				row.Children(func() {
					ui.Textf(c, "%d", rank+1).FontSize(13).FontWeight(700).Width(20).FontFeatures("tnum").TextColor(p.faint)
					ui.Text(c, ar.Name).FontSize(14).FontWeight(600).Grow(1).Shrink(1).MinWidth(0).SingleLine()
					ui.Text(c, fmt.Sprintf("%d 次 · %s", ar.Plays, longSpan(time.Duration(ar.Seconds)*time.Second))).FontSize(12.5).TextColor(p.muted)
				})
			}
		})
	})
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

// emptyDash is s, or a dash when it is empty.
func emptyDash(s string) string {
	if s == "" {
		return "—"
	}
	return s
}

// weekTile is one figure of a week's report.
func (a *app) weekTile(c *ui.Context, p palette, label, value string) {
	ui.Column(c).Grow(1).Basis(0).Padding(14, 16).Radius(12).Background(p.bg).Border(1, p.hairline).Gap(3).Children(func() {
		ui.Text(c, value).FontSize(19).FontWeight(700).SingleLine()
		ui.Text(c, label).FontSize(11.5).TextColor(p.muted)
	})
}

// weekSongRow is a song of the week's report, with how often it played.
func (a *app) weekSongRow(c *ui.Context, top []weekSong, i int) {
	p := a.pal
	s := top[i]
	row := ui.ButtonBase(c.Key(s.Track.ID)).Height(54).PaddingX(10).Gap(12).Radius(10).AlignItems(ui.Center).FocusRing(false).Label(s.Track.Name)
	if row.Hovered() {
		row.Background(p.hover)
	}
	row.Children(func() {
		ui.Textf(c, "%d", i+1).FontSize(13).FontWeight(700).Width(22).FontFeatures("tnum").TextColor(p.faint)
		a.cover(c, s.Track.Album.PicURL, 96, 36, 6)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, s.Track.Name).FontSize(14).FontWeight(500).SingleLine()
			a.artistLinks(c, &s.Track, p.muted, p.text).FontSize(12.5).SingleLine()
		})
		ui.Text(c, fmt.Sprintf("%d 次 · %s", s.Plays, longSpan(time.Duration(s.Seconds)*time.Second))).FontSize(12.5).TextColor(p.muted)
	})
	if row.Clicked() {
		tracks := make([]netease.Track, 0, len(top))
		for _, t := range top {
			tracks = append(tracks, t.Track)
		}
		a.play(tracks, i, "list", 0)
	}
}

// weekCard is 听歌周报 over the home page, under the daily card.
func (a *app) weekCard(c *ui.Context) {
	p := a.pal
	songs := a.weekSongs()
	card := ui.ButtonBase(c.Key("week")).Padding(14, 16).Radius(14).Gap(14).AlignItems(ui.Center).FocusRing(false).
		Label("听歌周报").Margin(16, 0, 24, 0)
	bg := p.bg
	if card.Hovered() {
		bg = p.hover
	}
	card.Background(card.AnimateColor("bg", bg, ui.Animation{Duration: 140 * time.Millisecond}))
	card.Children(func() {
		art := ""
		if len(songs) > 0 {
			art = songs[0].Album.PicURL
		}
		a.cover(c, art, 96, 52, 8)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, "本周").FontSize(11.5).FontWeight(600).TextColor(p.accent)
			ui.Text(c, "听歌周报").FontSize(17).FontWeight(700).LetterSpacing(-0.2)
			line := "这一周还没有播放记录"
			if len(songs) > 0 {
				names := make([]string, 0, 3)
				for i := 0; i < len(songs) && i < 3; i++ {
					names = append(names, songs[i].Name)
				}
				line = "最常听 " + strings.Join(names, " · ")
			}
			ui.Text(c, line).FontSize(12.5).TextColor(p.muted).SingleLine()
		})
		ui.Icon(c, iconForward).Size(16, 16).TextColor(p.faint)
	})
	if card.Clicked() {
		a.open(route{page: pageWeek})
	}
}
