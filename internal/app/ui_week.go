package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// weekListState is the search over the songs heard in a week, and their
// order.
type weekListState struct {
	query string
	box   ui.Handle
	sort  int
}

// The styles the songs heard in a week are listed in.
var weekListSorts = []string{"默认排序", "按歌名", "按时长"}

// weekReport is 听歌周报: this week, the weeks before, or all of what was
// played, each as cards of figures, charts and lists.
func (a *app) weekReport(c *ui.Context) {
	p := a.pal
	a.loadAccountRecords()
	if a.weekSeen != a.weekMode {
		a.weekSeen = a.weekMode
		a.pageScroll = ui.ScrollState{}
	}
	a.scrollPage(c, func() {
		title := "本周听歌"
		sub := ""
		switch a.weekMode {
		case 1:
			title = "往期"
		case 2:
			title = "全部听歌记录"
			sub = "这台电脑上记下的每一次播放"
		}
		if a.weekMode == 1 {
			sub = "每周的记录，点柱子换一周"
		}
		ui.Row(c).AlignItems(ui.End).Gap(12).Margin(0, 0, 20, 0).Children(func() {
			col := ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(4)
			col.Children(func() {
				ui.Text(c, "听歌周报").FontSize(12).FontWeight(600).TextColor(p.accent)
				ui.Text(c, title).FontSize(30).FontWeight(800).LetterSpacing(-0.6)
				if sub != "" {
					ui.Text(c, sub).FontSize(12.5).TextColor(p.muted)
				}
			})
			segmented(c.Key("week-mode"), &a.weekMode, "本周", "往期", "全部")
		})
		switch a.weekMode {
		case 0:
			a.weekWeek(c, p, 0)
		case 1:
			if a.weekTab == 0 {
				a.weekTab = 1
			}
			a.weekPast(c, p)
		default:
			a.weekEverything(c, p)
		}
	})
}

// weekCard is the card a part of the report shows in.
func weekCard(c *ui.Context, p palette) ui.Element {
	return ui.Column(c).Padding(16, 18).Radius(16).Background(p.bg).Border(1, p.hairline).Gap(10)
}

// weekStat is one figure of the report, as a card.
func (a *app) weekStat(c *ui.Context, p palette, label, big, sub string) {
	card := weekCard(c, p)
	card.Grow(1).Basis(0)
	card.Children(func() {
		ui.Text(c, label).FontSize(11.5).FontWeight(600).TextColor(p.muted)
		ui.Text(c, big).FontSize(24).FontWeight(700).LetterSpacing(-0.3).SingleLine()
		if sub != "" {
			ui.Text(c, sub).FontSize(11.5).TextColor(p.faint).LineHeight(1.35)
		}
	})
}

// weekWeek is the report of one week: its figures, its charts, the songs
// and artists heard most, and what the week's plays add up to.
func (a *app) weekWeek(c *ui.Context, p palette, offset int) {
	st := a.weekStats(offset)
	merged := false
	if offset == 0 {
		merged = a.mergeWeek(&st)
	}
	prev := a.weekStats(offset + 1)
	daysLeft := 0
	if offset == 0 {
		daysLeft = 7 - (int(time.Now().Weekday())+6)%7 - 1
	}
	meta := fmt.Sprintf("%s — %s · 共 %s", st.Start.Format("1月2日"), st.Start.AddDate(0, 0, 6).Format("1月2日"),
		longSpan(time.Duration(st.Seconds)*time.Second))
	if daysLeft > 0 {
		meta += fmt.Sprintf(" · 还剩 %d 天", daysLeft)
	}
	if merged {
		meta += " · 次数含账号记录"
	}
	if offset > 0 {
		meta = fmt.Sprintf("第 %d 周 · ", 2+offset) + meta
	}
	ui.Text(c, meta).FontSize(12.5).TextColor(p.muted)
	ui.Row(c).Gap(10).Margin(10, 0, 20, 0).Children(func() {
		topSongs := make([]netease.Track, 0, len(st.Top))
		for _, s := range st.Top {
			topSongs = append(topSongs, s.Track)
		}
		if len(topSongs) > 0 {
			if pillButton(c.Key("play"), iconPlay, "播放全部", p.accent, p.onAccent).Clicked() {
				if a.pl.Shuffle() {
					a.pl.ToggleShuffle()
				}
				a.play(topSongs, firstPlayable(topSongs), "list", 0)
			}
			if pillButton(c.Key("shuffle"), iconShuffle, "随机播放", p.hover.Over(p.bg), p.text).Clicked() {
				if !a.pl.Shuffle() {
					a.pl.ToggleShuffle()
				}
				a.play(topSongs, firstPlayable(topSongs), "list", 0)
			}
		}
		if offset > 0 {
			if pillButton(c.Key("prev-week"), iconBack, "上一周", p.hover.Over(p.bg), p.text).Clicked() {
				a.weekTab = offset + 1
			}
			if pillButton(c.Key("next-week"), iconForward, "下一周", p.hover.Over(p.bg), p.text).Clicked() {
				a.weekTab = offset - 1
			}
		}
	})

	// What the week adds up to.
	liked := a.likedOf(st.All)
	likedShare := 0
	if len(st.All) > 0 {
		likedShare = liked * 100 / len(st.All)
	}
	change := 0
	if prev.Seconds > 0 {
		change = int((st.Seconds - prev.Seconds) * 100 / prev.Seconds)
	}
	ui.Row(c).Gap(12).Margin(0, 0, 14, 0).Children(func() {
		a.weekStat(c, p, "听歌时长", longSpan(time.Duration(st.Seconds)*time.Second),
			fmt.Sprintf("按实际播放的秒数 · 比上一周 %+d%%", change))
		a.weekStat(c, p, "听过的歌", fmt.Sprintf("%d 首", st.Tracks),
			fmt.Sprintf("%d 位歌手 · 共播放 %d 次", len(st.Artists), st.Plays))
		a.weekStat(c, p, "红心的歌", fmt.Sprintf("%d 首", liked),
			fmt.Sprintf("占这周听过的 %d%%", likedShare))
		a.weekStat(c, p, "在哪听", "电脑 100%", "手机 0% · 只算这台电脑")
	})
	ui.Row(c).Gap(12).AlignItems(ui.Stretch).Margin(0, 0, 14, 0).Children(func() {
		a.weekDaysCard(c, p, st, prev)
		a.weekHoursCard(c, p, st)
	})

	// The songs heard most, and the artists and albums.
	weekSection(c, p, "最常听的歌", "次数 · 听了多久")
	if len(st.Top) == 0 {
		a.empty(c, "这一周还没有播放记录")
	} else {
		ui.Grid(c).Columns(2).GapX(18).GapY(6).Margin(0, 0, 20, 0).Children(func() {
			maxPlays := st.Top[0].Plays
			for i := range st.Top {
				a.weekTopRow(c, p, st.Top, i, maxPlays)
			}
		})
	}
	ui.Row(c).Gap(12).AlignItems(ui.Stretch).Margin(0, 0, 14, 0).Children(func() {
		artists := weekCard(c, p)
		artists.Grow(1).Basis(0)
		artists.Children(func() {
			ui.Text(c, "最常听的歌手").FontSize(16).FontWeight(700)
			for i, ar := range st.Artists {
				row := ui.Row(c).Padding(6, 4).Gap(10).Radius(8).AlignItems(ui.Center)
				if row.Hovered() {
					row.Background(p.hover)
				}
				row.Children(func() {
					ui.Textf(c, "%d", i+1).FontSize(12).FontWeight(700).Width(18).TextColor(p.faint)
					ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
						ui.Text(c, ar.Name).FontSize(13.5).FontWeight(600).SingleLine()
						ui.Text(c, fmt.Sprintf("%d 次 · %s", ar.Plays, longSpan(time.Duration(ar.Seconds)*time.Second))).FontSize(11.5).TextColor(p.muted)
					})
				})
			}
			if len(st.Artists) == 0 {
				a.empty(c, "还没有记录")
			}
		})
		albums := weekCard(c, p)
		albums.Grow(1).Basis(0)
		albums.Children(func() {
			ui.Text(c, "最常听的专辑").FontSize(16).FontWeight(700)
			if len(st.Albums) == 0 {
				a.empty(c, "还没有记录")
				return
			}
			ui.Grid(c).Columns(4).GapX(10).GapY(12).Children(func() {
				for _, al := range st.Albums {
					card := ui.Column(c).Gap(5)
					card.Children(func() {
						ui.Box(c).AspectRatio(1).Radius(8).Children(func() { a.coverFill(c, al.Cover, 300, 8) })
						ui.Text(c, al.Name).FontSize(12).FontWeight(600).SingleLine()
						ui.Text(c, fmt.Sprintf("%d 次 · %d 首", al.Plays, al.Tracks)).FontSize(11).TextColor(p.muted).SingleLine()
					})
				}
			})
		})
	})

	// What the week's plays were like.
	weekSection(c, p, "这周的小事", "")
	ui.Row(c).Gap(12).AlignItems(ui.Stretch).Margin(0, 0, 20, 0).Children(func() {
		last, first := "—", "—"
		lastSong, firstSong := "", ""
		if st.Last != nil {
			lastSong = st.Last.Track.Name
			last = momentTime(st.Last.At)
		}
		if st.First != nil {
			first = momentTime(st.First.At)
			firstSong = st.First.Track.Name
		}
		a.weekMoment(c, p, "最晚的一次", last, "还在听《"+lastSong+"》")
		a.weekMoment(c, p, "最早的一次", first, "从《"+firstSong+"》开始")
		streak := a.allStats().Streak
		a.weekMoment(c, p, "连续听歌", fmt.Sprintf("%d 天", streak), "每天都打开来听")
	})

	a.weekHeard(c, p, st)
}

// momentTime says when a play was, as 周三 22:53.
func momentTime(t time.Time) string {
	return t.Format("1月2日") + " " + t.Format("15:04")
}

// weekMoment is one of the small things of a week.
func (a *app) weekMoment(c *ui.Context, p palette, label, value, sub string) {
	card := weekCard(c, p)
	card.Grow(1).Basis(0)
	card.Children(func() {
		ui.Text(c, label).FontSize(11.5).FontWeight(600).TextColor(p.muted)
		ui.Text(c, value).FontSize(20).FontWeight(700)
		if sub != "" {
			ui.Text(c, sub).FontSize(11.5).TextColor(p.faint).LineHeight(1.35)
		}
	})
}

// weekSection is the title of a part of the report, with what it lists.
func weekSection(c *ui.Context, p palette, title, note string) {
	ui.Row(c).Margin(20, 0, 10, 0).AlignItems(ui.Baseline).Gap(10).Children(func() {
		ui.Text(c, title).FontSize(19).FontWeight(700).LetterSpacing(-0.3)
		ui.Box(c).Grow(1)
		if note != "" {
			ui.Text(c, note).FontSize(11.5).TextColor(p.faint)
		}
	})
}

// weekTopRow is a song of the report's list, with a bar of how often it
// played against the most played.
func (a *app) weekTopRow(c *ui.Context, p palette, top []weekSong, i, maxPlays int) {
	s := top[i]
	row := ui.ButtonBase(c.Key(s.Track.ID)).Padding(6, 10).Radius(10).Gap(6).FocusRing(false).Label(s.Track.Name)
	if row.Hovered() {
		row.Background(p.hover)
	}
	row.Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Textf(c, "%d", i+1).FontSize(12.5).FontWeight(700).Width(18).TextColor(p.faint)
			a.cover(c, s.Track.Album.PicURL, 96, 34, 5)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, s.Track.Name).FontSize(13.5).FontWeight(600).SingleLine()
				a.artistLinks(c, &s.Track, p.muted, p.text).FontSize(11.5).SingleLine()
			})
			ui.Text(c, fmt.Sprintf("%d 次 · %s", s.Plays, longSpan(time.Duration(s.Seconds)*time.Second))).FontSize(11.5).TextColor(p.muted)
		})
		width := float32(0)
		if maxPlays > 0 {
			width = float32(s.Plays) * 100 / float32(maxPlays)
		}
		ui.Row(c).Height(3).Radius(2).Background(p.accent.Alpha(0.15)).Children(func() {
			ui.Box(c).Height(3).WidthPercent(width).Radius(2).Background(p.accent)
		})
	})
	if row.Clicked() {
		tracks := make([]netease.Track, 0, len(top))
		for _, t := range top {
			tracks = append(tracks, t.Track)
		}
		a.play(tracks, i, "list", 0)
	}
}

// weekDaysCard is how long each day of a week took, over the week before.
func (a *app) weekDaysCard(c *ui.Context, p palette, st, prev weekStats) {
	card := weekCard(c, p)
	card.Grow(1).Basis(0)
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "每天听了多久").FontSize(16).FontWeight(700).Grow(1)
			ui.Box(c).Size(8, 8).Radius(4).Background(p.accent)
			ui.Text(c, "这周").FontSize(11).TextColor(p.muted)
			ui.Box(c).Size(8, 8).Radius(4).Background(p.faint.Alpha(0.5)).Margin(8, 0, 0, 0)
			ui.Text(c, "前一周").FontSize(11).TextColor(p.muted)
		})
		var maxSec int64 = 1
		for i := 0; i < 7; i++ {
			maxSec = max(maxSec, st.Days[i], prev.Days[i])
		}
		ui.Row(c).Height(120).AlignItems(ui.End).Gap(8).Children(func() {
			for i := 0; i < 7; i++ {
				h := float32(st.Days[i]) / float32(maxSec) * 82
				hp := float32(prev.Days[i]) / float32(maxSec) * 82
				ui.Column(c).Grow(1).AlignItems(ui.Center).Gap(3).Children(func() {
					if st.Days[i] > 0 {
						ui.Textf(c, "%d", st.Days[i]/60).FontSize(10).TextColor(p.faint)
					}
					ui.Row(c).Height(86).AlignItems(ui.End).Gap(2).Children(func() {
						if prev.Days[i] > 0 {
							ui.Box(c).Width(6).Height(hp).Radius(3).Background(p.faint.Alpha(0.4))
						}
						ui.Box(c).Width(12).Height(h).Radius(3).Background(p.accent)
					})
					ui.Text(c, weekdayShort[i]).FontSize(11).TextColor(p.faint)
				})
			}
		})
		ui.Text(c, "柱子上的数字是分钟").FontSize(10.5).TextColor(p.faint)
	})
}

// weekHoursCard is when in the day the week's plays were.
func (a *app) weekHoursCard(c *ui.Context, p palette, st weekStats) {
	card := weekCard(c, p)
	card.Grow(1).Basis(0)
	card.Children(func() {
		ui.Text(c, "一天里什么时候听").FontSize(16).FontWeight(700)
		var maxSec int64 = 1
		for _, v := range st.Hours {
			maxSec = max(maxSec, v)
		}
		top, night := topHour(st.Hours)
		ui.Row(c).Height(74).AlignItems(ui.End).Gap(3).Children(func() {
			for h, v := range st.Hours {
				fill := p.accent.Alpha(0.18)
				if v > 0 {
					fill = p.accent.Alpha(0.18 + 0.82*float32(v)/float32(maxSec))
				}
				ui.Box(c).Grow(1).Height(8 + float32(v)/float32(maxSec)*64).Radius(3).Background(fill)
				_ = h
			}
		})
		ui.Row(c).Justify(ui.SpaceBetween).Children(func() {
			ui.Text(c, "0 点").FontSize(10.5).TextColor(p.faint)
			ui.Text(c, "6 点").FontSize(10.5).TextColor(p.faint)
			ui.Text(c, "12 点").FontSize(10.5).TextColor(p.faint)
			ui.Text(c, "18 点").FontSize(10.5).TextColor(p.faint)
			ui.Text(c, "24 点").FontSize(10.5).TextColor(p.faint)
		})
		ui.Row(c).Wrap().Gap(6).Children(func() {
			ui.Text(c, fmt.Sprintf("最常在 %d 点前后听", top)).FontSize(11.5).Padding(3, 9).Radius(999).Background(p.hover)
			ui.Text(c, fmt.Sprintf("夜里（22 点到 5 点）听占 %d%%", night)).FontSize(11.5).Padding(3, 9).Radius(999).Background(p.hover)
		})
		ui.Text(c, "按这台电脑的时间").FontSize(10.5).TextColor(p.faint)
	})
}

// weekHeard is the songs heard in the week, searched and sorted.
func (a *app) weekHeard(c *ui.Context, p palette, st weekStats) {
	v := &a.weekList
	weekSection(c, p, "这周听过的歌", "")
	ui.Row(c).Gap(10).AlignItems(ui.Center).Margin(0, 0, 10, 0).Children(func() {
		ui.Text(c, fmt.Sprintf("%d 首 · %s", len(st.All), longSpan(time.Duration(st.Seconds)*time.Second))).
			FontSize(12.5).TextColor(p.muted).Grow(1)
		field := ui.Row(c).Width(200).Height(30).PaddingX(11).Gap(7).Radius(999).AlignItems(ui.Center)
		if c.Focused(v.box) {
			field.Background(p.bg).Shadow(0, 0, 0, 3, p.accent.Alpha(0.25)).Border(1, p.accent.Alpha(0.6))
		} else {
			field.Background(p.hover).Border(1, p.hairline)
		}
		field.Children(func() {
			ui.Icon(c, iconSearch).Size(12, 12).TextColor(p.muted)
			ui.TextInputBase(c.Key("week-filter"), &v.query).Bind(&v.box).Grow(1).MinWidth(0).
				Placeholder("在列表内搜索").FontSize(12).Label("在列表内搜索")
		})
		sort := ui.ButtonBase(c.Key("week-sort")).Height(30).PaddingX(11).Gap(5).Radius(999).AlignItems(ui.Center).FocusRing(false).Label("排序")
		if sort.Hovered() {
			sort.Background(p.hover)
		}
		sort.Children(func() {
			ui.Text(c, weekListSorts[v.sort]).FontSize(12).SingleLine()
			ui.Icon(c, iconDown).Size(11, 11).TextColor(p.muted)
		})
		sort.Menu(func(m *ui.Menu) {
			for i, label := range weekListSorts {
				if m.Item(label).Checked(i == v.sort).Chosen() {
					v.sort = i
				}
			}
		})
	})
	songs := append([]weekSong(nil), st.All...)
	if q := strings.ToLower(strings.TrimSpace(v.query)); q != "" {
		var out []weekSong
		for _, s := range songs {
			hay := strings.ToLower(s.Track.Name + " " + s.Track.ArtistNames() + " " + s.Track.Album.Name)
			if strings.Contains(hay, q) {
				out = append(out, s)
			}
		}
		songs = out
	}
	switch v.sort {
	case 1:
		sortWeekSongs(songs, func(x, y weekSong) int {
			return strings.Compare(strings.ToLower(x.Track.Name), strings.ToLower(y.Track.Name))
		})
	case 2:
		sortWeekSongs(songs, func(x, y weekSong) int { return int(y.Seconds - x.Seconds) })
	}
	if len(songs) == 0 {
		a.empty(c, "没有匹配的歌曲")
		return
	}
	ui.Column(c).Gap(1).Margin(0, 0, 20, 0).Children(func() {
		for i := range songs {
			s := &songs[i]
			row := ui.ButtonBase(c.Key(s.Track.ID)).Height(46).PaddingX(10).Gap(12).Radius(8).AlignItems(ui.Center).FocusRing(false).Label(s.Track.Name)
			if row.Hovered() {
				row.Background(p.hover)
			}
			row.Children(func() {
				a.cover(c, s.Track.Album.PicURL, 64, 30, 5)
				ui.Column(c).Grow(3).Basis(0).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, s.Track.Name).FontSize(13.5).FontWeight(500).SingleLine()
					a.artistLinks(c, &s.Track, p.muted, p.text).FontSize(11.5).SingleLine()
				})
				ui.Column(c).Grow(2).Basis(0).MinWidth(0).Children(func() {
					ui.Text(c, s.Track.Album.Name).FontSize(11.5).TextColor(p.muted).SingleLine()
				})
				ui.Text(c, fmt.Sprintf("%d 次 · %s", s.Plays, longSpan(time.Duration(s.Seconds)*time.Second))).FontSize(11.5).TextColor(p.faint)
			})
			if row.Clicked() {
				tracks := make([]netease.Track, 0, len(songs))
				for _, w := range songs {
					tracks = append(tracks, w.Track)
				}
				a.play(tracks, i, "list", 0)
			}
		}
	})
}

// sortWeekSongs sorts songs by cmp.
func sortWeekSongs(songs []weekSong, cmp func(x, y weekSong) int) {
	slices.SortStableFunc(songs, cmp)
}

// weekPast is the weeks before this one: a bar for each, and the report of
// the week chosen.
func (a *app) weekPast(c *ui.Context, p palette) {
	stats := make([]weekStats, 8)
	for i := range stats {
		stats[i] = a.weekStats(i)
	}
	card := weekCard(c, p)
	card.Margin(0, 0, 16, 0)
	card.Children(func() {
		ui.Row(c).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "每周听了多久").FontSize(16).FontWeight(700).Grow(1)
			if len(a.recent.events) > 0 {
				ui.Text(c, fmt.Sprintf("记录了 %d 周", len(stats))).FontSize(11.5).TextColor(p.faint)
			}
		})
		var maxSec int64 = 1
		for _, s := range stats {
			maxSec = max(maxSec, s.Seconds)
		}
		ui.Row(c).Height(100).AlignItems(ui.End).Gap(10).Children(func() {
			for i := len(stats) - 1; i >= 0; i-- {
				s := stats[i]
				h := 8 + float32(s.Seconds)/float32(maxSec)*76
				bg := p.accent.Alpha(0.25)
				if i == a.weekTab {
					bg = p.accent
				}
				b := ui.ButtonBase(c.Key("past:" + fmt.Sprint(i))).Column().Grow(1).AlignItems(ui.Center).Gap(4).FocusRing(false).Label(weekTitle(i))
				b.Children(func() {
					ui.Text(c, fmt.Sprintf("%.1f", float64(s.Seconds)/3600)).FontSize(10).TextColor(p.faint)
					ui.Box(c).Width(18).Height(h).Radius(4).Background(bg)
					ui.Text(c, s.Start.Format("1.2")).FontSize(10).TextColor(p.faint)
				})
				if b.Clicked() {
					a.weekTab = i
					a.weekTab = i
				}
			}
		})
	})
	a.weekWeek(c, p, a.weekTab)
}

// weekEverything is all of what was played: figures, a calendar of the
// last 26 weeks, the songs and artists heard most.
func (a *app) weekEverything(c *ui.Context, p palette) {
	st := a.allStats()
	merged := a.mergeAll(&st)
	hero := ui.Column(c).Padding(22, 24).Radius(18).Background(p.accent).Gap(4).Margin(0, 0, 16, 0)
	hero.Children(func() {
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, "累计听过").FontSize(12).FontWeight(600).TextColor(p.onAccent.Alpha(0.8))
			ui.Text(c, longSpan(time.Duration(st.Seconds)*time.Second)).FontSize(38).FontWeight(800).LetterSpacing(-0.8).TextColor(p.onAccent)
			ui.Text(c, fmt.Sprintf("%d 次播放 · %d 首不同的歌 · 听过的 %d 天里最长连续 %d 天", st.Plays, st.Tracks, st.Days, st.Streak)).
				FontSize(12.5).TextColor(p.onAccent.Alpha(0.85))
		})
	})
	ui.Row(c).Gap(12).Margin(0, 0, 16, 0).Children(func() {
		a.weekStat(c, p, "播放次数", fmt.Sprintf("%d 次", st.Plays), "")
		a.weekStat(c, p, "听过的歌", fmt.Sprintf("%d 首", st.Tracks), "")
		a.weekStat(c, p, "听歌的天数", fmt.Sprintf("%d 天", st.Days), "")
		best := "—"
		if !st.Best.IsZero() {
			best = st.Best.Format("1.2") + " 那周"
		}
		a.weekStat(c, p, "听得最多的一周", best, "")
	})
	card := weekCard(c, p)
	card.Margin(0, 0, 16, 0)
	card.Children(func() {
		ui.Text(c, "每天听了多少").FontSize(16).FontWeight(700)
		var maxSec int64 = 1
		for _, v := range st.Heat {
			maxSec = max(maxSec, v)
		}
		ui.Row(c).Gap(3).Children(func() {
			for week := 0; week < 26; week++ {
				col := ui.Column(c).Gap(3)
				col.Children(func() {
					for d := 0; d < 7; d++ {
						v := st.Heat[week*7+d]
						fill := p.hover
						if v > 0 {
							fill = p.accent.Alpha(0.15 + 0.8*float32(v)/float32(maxSec))
						}
						ui.Box(c).Size(12, 12).Radius(3).Background(fill)
					}
				})
			}
		})
		ui.Text(c, "最近 26 周，每列一周，从上到下是周一到周日").FontSize(10.5).TextColor(p.faint)
	})
	weekSection(c, p, "历史最常听", "次数 · 听了多久")
	if len(st.Top) > 0 {
		ui.Grid(c).Columns(2).GapX(18).GapY(6).Margin(0, 0, 20, 0).Children(func() {
			maxPlays := st.Top[0].Plays
			for i := range st.Top {
				if i == 20 {
					break
				}
				a.weekTopRow(c, p, st.Top, i, maxPlays)
			}
		})
	}
	card2 := weekCard(c, p)
	card2.Margin(0, 0, 16, 0)
	card2.Children(func() {
		ui.Text(c, "一直在听的歌手").FontSize(16).FontWeight(700)
		for i, ar := range st.Artists {
			row := ui.Row(c).Padding(6, 4).Gap(12).AlignItems(ui.Center)
			row.Children(func() {
				ui.Textf(c, "%d", i+1).FontSize(12).FontWeight(700).Width(18).TextColor(p.faint)
				ui.Text(c, ar.Name).FontSize(13.5).FontWeight(600).Grow(1).SingleLine()
				ui.Text(c, fmt.Sprintf("%d 次 · %s", ar.Plays, longSpan(time.Duration(ar.Seconds)*time.Second))).FontSize(11.5).TextColor(p.muted)
			})
		}
	})
	note := "「累计听过」和上周的时间，来自本机记下的每一次播放；手机上的播放不在其中。"
	if merged {
		note = "次数、历史最常听与一直在听的歌手，含网易云账号（包括手机）的记录；时长、天数与日历只算本机记下的。"
	}
	ui.Text(c, note).FontSize(11).TextColor(p.faint).LineHeight(1.4)
}
