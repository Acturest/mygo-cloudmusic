package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The listener's past daily recommendations: the days NetEase still keeps
// them for, and the songs of the day picked among them.

// historyDaily is what the 历史日推 page has of them: the days, the one
// picked, and the songs fetched while it was open.
type historyDaily struct {
	forUser int64 // the account the days are of
	asked   bool  // the days were asked for

	days    []string // newest first, YYYY-MM-DD
	note    string   // NetEase's words: how many it keeps, or why there are none
	daysErr string

	date    string // the day picked
	songs   []netease.Track
	cache   map[string][]netease.Track // the days answered this time
	err     string
	loading bool
	gen     int // bumped as another day is picked, to drop that day's answer
	scroll  ui.ScrollState
}

// The API, through variables so tests answer without the network.
var (
	historyDates = netease.HistoryRecommendDates
	historySongs = netease.HistoryRecommendSongs
)

// loadHistoryDays asks for the days NetEase keeps of the listener's daily
// recommendations, and then for the newest of them, once per account.
func (a *app) loadHistoryDays() {
	if a.profile == nil {
		a.hist = historyDaily{}
		return
	}
	h := &a.hist
	if h.asked && h.forUser == a.profile.UserID {
		return
	}
	*h = historyDaily{forUser: a.profile.UserID, asked: true}
	uid := h.forUser
	go func() {
		days, err := historyDates()
		a.post(func() {
			if a.profile == nil || a.profile.UserID != uid {
				return
			}
			if err != nil {
				h.daysErr = "历史日推加载失败"
				return
			}
			h.days, h.note = days.Dates, days.Note
			if h.date == "" && len(h.days) > 0 {
				a.pickHistoryDay(h.days[0])
			}
		})
	}()
}

// pickHistoryDay shows the songs NetEase recommended on date, from the
// cache if the page has them, or asks for them. The songs of the day
// before stay until these come.
func (a *app) pickHistoryDay(date string) {
	h := &a.hist
	h.date, h.err = date, ""
	h.gen++
	gen := h.gen
	if songs, ok := h.cache[date]; ok {
		h.songs, h.loading = songs, false
		return
	}
	h.loading = true
	uid := h.forUser
	go func() {
		songs, err := historySongs(date)
		a.post(func() {
			if gen != h.gen || a.profile == nil || a.profile.UserID != uid {
				return
			}
			h.loading = false
			if err != nil {
				h.err = "历史日推加载失败"
				return
			}
			h.cacheOf(date, songs)
		})
	}()
}

// cacheOf shows the songs of day, keeping them for the page.
func (h *historyDaily) cacheOf(day string, songs []netease.Track) {
	if h.cache == nil {
		h.cache = make(map[string][]netease.Track, len(h.days))
	}
	h.cache[day] = songs
	h.songs, h.loading = songs, false
}

// playHistory plays the songs of the day that can play, saying how many it
// left out.
func (a *app) playHistory(songs []netease.Track, shuffled bool) {
	playable := make([]netease.Track, 0, len(songs))
	for _, t := range songs {
		if t.Playable() {
			playable = append(playable, t)
		}
	}
	if len(playable) == 0 {
		a.toast = "这些歌暂时都不能播放"
		return
	}
	if left := len(songs) - len(playable); left > 0 {
		a.toast = fmt.Sprintf("有 %d 首暂时不能播放，已跳过", left)
	}
	if a.pl.Shuffle() != shuffled {
		a.pl.ToggleShuffle()
	}
	a.play(playable, firstPlayable(playable), "recommend", 0)
}

// dayWord names a day of the days kept: today, yesterday, or its date.
func dayWord(day string) string {
	t, err := time.ParseInLocation("2006-01-02", day, time.Local)
	if err != nil {
		return day
	}
	now := time.Now().In(t.Location())
	switch {
	case sameDay(t, now):
		return "今天"
	case sameDay(t, now.AddDate(0, 0, -1)):
		return "昨天"
	}
	return fmt.Sprintf("%d月%d日", t.Month(), t.Day())
}

func sameDay(x, y time.Time) bool {
	return x.Year() == y.Year() && x.YearDay() == y.YearDay()
}

// historyPage shows the days NetEase keeps of the past daily
// recommendations, and the songs of the one picked.
func (a *app) historyPage(c *ui.Context) {
	if a.profile == nil {
		a.centered(c, "登录后才能查看历史日推", nil)
		return
	}
	h := &a.hist
	if !h.asked {
		a.loadHistoryDays()
	}
	switch {
	case h.daysErr != "" && len(h.days) == 0:
		a.centered(c, h.daysErr, func() {
			h.asked = false
			a.loadHistoryDays()
		})
		return
	case len(h.days) == 0:
		note := h.note
		if note == "" {
			note = "还没有可以回看的每日推荐"
		}
		a.centered(c, note, func() {
			h.asked = false
			a.loadHistoryDays()
		})
		return
	}
	p := a.pal
	s := a.pageShimmer(c)
	header := func(c *ui.Context) {
		ui.Column(c).Gap(10).Padding(0, 0, 24, 0).Children(func() {
			ui.Text(c, "每日推荐").FontSize(12).FontWeight(600).TextColor(p.accent)
			ui.Text(c, "历史日推").FontSize(30).FontWeight(800).LetterSpacing(-0.6)
			if h.date != "" {
				ui.Text(c, fmt.Sprintf("%s · %s · %d 首", h.date, dayWord(h.date), len(h.songs))).FontSize(13).TextColor(p.muted)
			}
			ui.Row(c).Gap(10).Margin(8, 0, 0, 0).Children(func() {
				if len(h.songs) == 0 {
					return
				}
				if pillButton(c.Key("play"), iconPlay, "播放全部", p.accent, p.onAccent).Clicked() {
					a.playHistory(h.songs, false)
				}
				if pillButton(c.Key("shuffle"), iconShuffle, "随机播放", p.hover.Over(p.bg), p.text).Clicked() {
					a.playHistory(h.songs, true)
				}
			})
			ui.ScrollHorizontal(c.Key("history-days")).TrackScroll(&h.scroll).Height(44).Gap(8).Children(func() {
				for _, day := range h.days {
					bg, fg := p.hover.Over(p.bg), p.text
					if day == h.date {
						bg, fg = p.accent, p.onAccent
					}
					if pillButton(c.Key("day:"+day), nil, dayWord(day), bg, fg).Clicked() {
						a.pickHistoryDay(day)
					}
				}
			})
			if h.note != "" {
				ui.Text(c, h.note).FontSize(12).TextColor(p.faint)
			}
		})
	}
	switch {
	case h.loading && len(h.songs) == 0:
		a.trackSkeleton(c, s, true, header)
	case h.err != "" && len(h.songs) == 0:
		a.trackRows(c, nil, true, header, func(c *ui.Context) { a.empty(c, h.err) })
	case len(h.songs) == 0:
		a.trackRows(c, nil, true, header, func(c *ui.Context) { a.empty(c, "这一天没有记录") })
	default:
		a.trackRows(c, h.songs, true, header)
	}
}
