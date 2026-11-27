package app

import (
	"slices"

	"netease-music-mygo/internal/netease"
)

// What the listener played on NetEase's own record, which counts the plays
// of their phone too, is mixed with what this computer heard: the counts
// and the rankings, not the hours or the calendar.

// acctRecord is the listener's NetEase play record: this week's and all
// time, as loaded.
type acctRecord struct {
	forUser int64
	loaded  bool
	loading bool
	week    []netease.PlayRecord
	all     []netease.PlayRecord
}

// loadAccountRecords reads the listener's play record from NetEase once,
// for the 听歌周报 to mix with what this computer heard.
func (a *app) loadAccountRecords() {
	if a.profile == nil {
		return
	}
	ac := &a.acct
	if ac.loading || (ac.loaded && ac.forUser == a.profile.UserID) {
		return
	}
	ac.loading, ac.forUser = true, a.profile.UserID
	uid := ac.forUser
	go func() {
		week, _ := userRecord(uid, true)
		all, _ := userRecord(uid, false)
		a.post(func() {
			if a.profile == nil || a.profile.UserID != uid {
				return
			}
			ac.loading = false
			ac.week = week
			if all != nil {
				ac.all, ac.loaded = all, true
			}
		})
	}()
}

// accountPlays adds up the plays of a record.
func accountPlays(recs []netease.PlayRecord) int {
	n := 0
	for _, r := range recs {
		n += r.PlayCount
	}
	return n
}

// mergeWeek mixes the account's week into st, its counts over this
// computer's: the songs of the phone join those heard here, their plays
// the account's where they are more.
func (a *app) mergeWeek(st *weekStats) bool {
	ac := &a.acct
	if a.profile == nil || !ac.loaded || len(ac.week) == 0 {
		return false
	}
	idx := map[string]int{}
	for i := range st.All {
		idx[historyKey(&st.All[i].Track)] = i
	}
	for _, r := range ac.week {
		k := historyKey(&r.Track)
		if i, ok := idx[k]; ok {
			if r.PlayCount > st.All[i].Plays {
				st.All[i].Plays = r.PlayCount
			}
			continue
		}
		st.All = append(st.All, weekSong{Track: r.Track, Plays: r.PlayCount})
		idx[k] = len(st.All) - 1
		st.Tracks++
	}
	st.Plays = max(st.Plays, accountPlays(ac.week))
	resortWeek(st)
	return true
}

// resortWeek orders the songs of st again, most played first, and takes
// the list of the report.
func resortWeek(st *weekStats) {
	slices.SortStableFunc(st.All, func(x, y weekSong) int {
		if x.Plays != y.Plays {
			return y.Plays - x.Plays
		}
		return int(y.Seconds - x.Seconds)
	})
	st.Top = st.All
	if len(st.Top) > 20 {
		st.Top = st.Top[:20]
	}
}

// mergeAll mixes the account's all time record into st: the songs of the
// phone join those heard here, and the artists add up.
func (a *app) mergeAll(st *allStats) bool {
	ac := &a.acct
	if a.profile == nil || len(ac.all) == 0 {
		return false
	}
	idx := map[string]int{}
	for i := range st.Top {
		idx[historyKey(&st.Top[i].Track)] = i
	}
	for _, r := range ac.all {
		k := historyKey(&r.Track)
		if i, ok := idx[k]; ok {
			if r.PlayCount > st.Top[i].Plays {
				st.Top[i].Plays = r.PlayCount
			}
			continue
		}
		st.Top = append(st.Top, weekSong{Track: r.Track, Plays: r.PlayCount})
		idx[k] = len(st.Top) - 1
		st.Tracks++
	}
	slices.SortStableFunc(st.Top, func(x, y weekSong) int {
		if x.Plays != y.Plays {
			return y.Plays - x.Plays
		}
		return int(y.Seconds - x.Seconds)
	})
	if len(st.Top) > 100 {
		st.Top = st.Top[:100]
	}
	st.Plays = max(st.Plays, accountPlays(ac.all))
	// The artists, from the account's songs too.
	artists := map[string]int{}
	for i := range st.Artists {
		artists[st.Artists[i].Name] = i
	}
	for _, r := range ac.all {
		name := r.Track.ArtistNames()
		if name == "" {
			continue
		}
		if i, ok := artists[name]; ok {
			if r.PlayCount > st.Artists[i].Plays {
				st.Artists[i].Plays = r.PlayCount
			}
			continue
		}
		artists[name] = len(st.Artists)
		st.Artists = append(st.Artists, weekArtist{Name: name, Plays: r.PlayCount})
	}
	slices.SortStableFunc(st.Artists, func(x, y weekArtist) int { return y.Plays - x.Plays })
	if len(st.Artists) > 10 {
		st.Artists = st.Artists[:10]
	}
	return true
}
