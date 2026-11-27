package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"netease-music-mygo/internal/netease"
)

// What the listener played on this computer is kept in history.json in the
// user data directory, the latest first, each song once, as the 最近播放
// page lists it. A song counts once it is heard for a while. The plays
// themselves are kept too, for the 听歌周报.

// playedSong is a song played, when it last was, and how often.
type playedSong struct {
	Track netease.Track `json:"track"`
	At    int64         `json:"at"` // Unix milliseconds
	Plays int           `json:"plays,omitempty"`
}

// playEvent is one play of a song: when, and how long it was heard.
type playEvent struct {
	Track   netease.Track `json:"track"`
	At      int64         `json:"at"`
	Seconds int64         `json:"seconds,omitempty"`
}

// historyFile is what history.json keeps.
type historyFile struct {
	Played []playedSong `json:"played"`
	Plays  []playEvent  `json:"plays"`
}

// historyLimit is how many songs are kept, playsLimit how many plays, and
// historyAfter how long one is heard before it counts.
const (
	historyLimit = 500
	playsLimit   = 5000
	historyAfter = 10 * time.Second
)

// recentState is the songs played on this computer, and their plays.
type recentState struct {
	played []playedSong
	events []playEvent
	loaded bool
}

// playHistoryPath is where the songs played are kept; tests replace it.
var playHistoryPath = func() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "history.json"), nil
}

// historyKey tells songs apart: by NetEase's id and the episode's program.
func historyKey(t *netease.Track) string {
	return strconv.FormatInt(t.ID, 10) + "/" + strconv.FormatInt(t.ProgramID, 10)
}

// addPlayed puts t at the head of played, counting it if it was there, and
// keeps the list to historyLimit.
func addPlayed(played []playedSong, t netease.Track, at time.Time) []playedSong {
	key := historyKey(&t)
	out := make([]playedSong, 0, min(len(played)+1, historyLimit))
	out = append(out, playedSong{Track: t, At: at.UnixMilli(), Plays: 1})
	for _, p := range played {
		if len(out) == historyLimit {
			break
		}
		if historyKey(&p.Track) == key {
			out[0].Plays += p.Plays
			continue
		}
		out = append(out, p)
	}
	return out
}

// loadHistory reads the songs played, and their plays, once.
func (a *app) loadHistory() {
	r := &a.recent
	if r.loaded {
		return
	}
	r.loaded = true
	path, err := playHistoryPath()
	if err != nil {
		return
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var f historyFile
	if json.Unmarshal(b, &f) == nil && (f.Played != nil || f.Plays != nil) {
		r.played, r.events = f.Played, f.Plays
		return
	}
	// The file of before the plays were kept: just the songs.
	var played []playedSong
	if json.Unmarshal(b, &played) == nil {
		r.played = played
	}
}

// remember adds a song the listener moved on from, or heard to its end, to
// the songs played, if they heard enough of it, and the play itself.
func (a *app) remember(t netease.Track, played time.Duration) {
	if played < historyAfter {
		return
	}
	a.loadHistory()
	now := time.Now()
	a.recent.played = addPlayed(a.recent.played, t, now)
	a.recent.events = append(a.recent.events, playEvent{Track: t, At: now.UnixMilli(), Seconds: int64(played.Seconds())})
	if len(a.recent.events) > playsLimit {
		a.recent.events = a.recent.events[len(a.recent.events)-playsLimit:]
	}
	a.saveHistory()
	a.redraw()
}

// clearHistory forgets the songs played.
func (a *app) clearHistory() {
	a.recent.played, a.recent.events, a.recent.loaded = nil, nil, true
	a.saveHistory()
	a.redraw()
}

// historyWrites keeps the file to the latest list written: writes run off
// the main thread, and one begun later never loses to one begun before.
var historyWrites struct {
	sync.Mutex
	gen int64
}

// saveHistory writes the songs played, off the main thread.
func (a *app) saveHistory() {
	f := historyFile{
		Played: append([]playedSong(nil), a.recent.played...),
		Plays:  append([]playEvent(nil), a.recent.events...),
	}
	path, err := playHistoryPath()
	if err != nil {
		return
	}
	historyWrites.Lock()
	historyWrites.gen++
	gen := historyWrites.gen
	historyWrites.Unlock()
	go func() {
		b, err := json.Marshal(f)
		if err != nil {
			return
		}
		historyWrites.Lock()
		defer historyWrites.Unlock()
		if historyWrites.gen != gen {
			return
		}
		os.WriteFile(path, b, 0o600)
	}()
}

// weekSongs returns the songs played most over the last seven days, those
// played most first.
func (a *app) weekSongs() []netease.Track {
	st := a.weekStats(0)
	songs := make([]netease.Track, 0, len(st.Top))
	for _, s := range st.Top {
		songs = append(songs, s.Track)
	}
	return songs
}

// weekSong is a song as a week's report counts it.
type weekSong struct {
	Track   netease.Track
	Plays   int
	Seconds int64
}

// weekArtist is an artist as a week's report counts them.
type weekArtist struct {
	Name    string
	Plays   int
	Seconds int64
}

// weekAlbum is an album as a week's report counts it.
type weekAlbum struct {
	Name    string
	Cover   string
	Plays   int
	Tracks  int
	Seconds int64
}

// weekMoment is a play of a week: its track and when it was heard.
type weekMoment struct {
	Track netease.Track
	At    time.Time
}

// allStats is everything the listener played on this computer, as 全部听歌
// 记录 counts it: how long, how often, the songs and artists played most,
// a calendar of the last 26 weeks, and the best week of them.
type allStats struct {
	Seconds  int64
	Plays    int
	Tracks   int
	Days     int
	Top      []weekSong
	Artists  []weekArtist
	Heat     [26 * 7]int64 // by week, Monday first
	Best     time.Time
	BestSecs int64
	Streak   int
}

// weekStats is what a week of the listener's plays adds up to.
type weekStats struct {
	Start, End time.Time
	Seconds    int64
	Plays      int
	Tracks     int
	Days       [7]int64 // seconds heard, Monday first
	Hours      [24]int64
	All        []weekSong // every song heard, most played first
	Top        []weekSong // the first of them, the report's list
	Artists    []weekArtist
	Albums     []weekAlbum
	First      *weekMoment
	Last       *weekMoment
}

// allStats adds up every play kept, and the calendar of the last 26 weeks.
func (a *app) allStats() allStats {
	a.loadHistory()
	now := time.Now()
	st := allStats{}
	songs := map[string]*weekSong{}
	artists := map[string]*weekArtist{}
	var order, artistOrder []string
	week := map[time.Time]int64{}
	days := map[string]bool{}
	thisWeek := weekStart(now, 0)
	for _, e := range a.recent.events {
		at := time.UnixMilli(e.At).In(now.Location())
		secs := e.Seconds
		if secs <= 0 {
			secs = int64(e.Track.Length().Seconds())
		}
		st.Seconds += secs
		st.Plays++
		days[at.Format("2006-01-02")] = true
		week[weekStart(at, 0)] += secs
		key := historyKey(&e.Track)
		s := songs[key]
		if s == nil {
			s = &weekSong{Track: e.Track}
			songs[key] = s
			order = append(order, key)
			st.Tracks++
		}
		s.Plays++
		s.Seconds += secs
		name := e.Track.ArtistNames()
		if name == "" {
			name = "未知歌手"
		}
		ar := artists[name]
		if ar == nil {
			ar = &weekArtist{Name: name}
			artists[name] = ar
			artistOrder = append(artistOrder, name)
		}
		ar.Plays++
		ar.Seconds += secs
		// The calendar: the last 26 weeks, this one first.
		col := int(thisWeek.Sub(weekStart(at, 0)).Hours()/24) / 7
		if col >= 0 && col < 26 {
			st.Heat[col*7+(int(at.Weekday())+6)%7] += secs
		}
	}
	st.Days = len(days)
	for w, secs := range week {
		if secs > st.BestSecs {
			st.Best, st.BestSecs = w, secs
		}
	}
	for _, key := range order {
		st.Top = append(st.Top, *songs[key])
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
	for _, name := range artistOrder {
		st.Artists = append(st.Artists, *artists[name])
	}
	slices.SortStableFunc(st.Artists, func(x, y weekArtist) int {
		if x.Plays != y.Plays {
			return y.Plays - x.Plays
		}
		return int(y.Seconds - x.Seconds)
	})
	if len(st.Artists) > 10 {
		st.Artists = st.Artists[:10]
	}
	// The days heard in a row, up to today.
	for i := 0; i < 400; i++ {
		d := now.AddDate(0, 0, -i).Format("2006-01-02")
		if days[d] {
			st.Streak++
			continue
		}
		if i == 0 {
			continue // today may not be heard yet
		}
		break
	}
	return st
}

// likedOf counts the songs of songs the listener likes.
func (a *app) likedOf(songs []weekSong) int {
	n := 0
	for _, s := range songs {
		if a.liked[s.Track.ID] {
			n++
		}
	}
	return n
}

// topHour returns the hour of the day the listener heard most, and how much
// of the week's time was heard at night, from 22 to 6.
func topHour(hours [24]int64) (int, int64) {
	best, bestN := 0, int64(0)
	var total, night int64
	for h, n := range hours {
		total += n
		if h >= 22 || h < 6 {
			night += n
		}
		if n > bestN {
			best, bestN = h, n
		}
	}
	if total == 0 {
		return 0, 0
	}
	return best, night * 100 / total
}

// weekStart returns the Monday of the week offset weeks before this one, at
// midnight, local time.
func weekStart(now time.Time, offset int) time.Time {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	back := (int(day.Weekday()) + 6) % 7
	return day.AddDate(0, 0, -back-offset*7)
}

// weekStats adds up the plays of the week offset weeks before this one.
func (a *app) weekStats(offset int) weekStats {
	a.loadHistory()
	now := time.Now()
	st := weekStats{Start: weekStart(now, offset)}
	st.End = st.Start.AddDate(0, 0, 7)
	songs := map[string]*weekSong{}
	artists := map[string]*weekArtist{}
	albums := map[string]*weekAlbum{}
	albumTracks := map[string]map[string]bool{}
	var order, artistOrder, albumOrder []string
	for _, e := range a.recent.events {
		at := time.UnixMilli(e.At).In(now.Location())
		if at.Before(st.Start) || !at.Before(st.End) {
			continue
		}
		secs := e.Seconds
		if secs <= 0 {
			secs = int64(e.Track.Length().Seconds())
		}
		st.Seconds += secs
		st.Plays++
		st.Days[(int(at.Weekday())+6)%7] += secs
		st.Hours[at.Hour()] += secs
		m := weekMoment{Track: e.Track, At: at}
		if st.First == nil || at.Before(st.First.At) {
			st.First = &m
		}
		if st.Last == nil || at.After(st.Last.At) {
			st.Last = &m
		}
		key := historyKey(&e.Track)
		s := songs[key]
		if s == nil {
			s = &weekSong{Track: e.Track}
			songs[key] = s
			order = append(order, key)
			st.Tracks++
		}
		s.Plays++
		s.Seconds += secs
		name := e.Track.ArtistNames()
		if name == "" {
			name = "未知歌手"
		}
		ar := artists[name]
		if ar == nil {
			ar = &weekArtist{Name: name}
			artists[name] = ar
			artistOrder = append(artistOrder, name)
		}
		ar.Plays++
		ar.Seconds += secs
		album := e.Track.Album.Name
		if album == "" {
			album = "未知专辑"
		}
		alKey := fmt.Sprintf("%s\x1f%d", album, e.Track.Album.ID)
		al := albums[alKey]
		if al == nil {
			al = &weekAlbum{Name: album, Cover: e.Track.Album.PicURL}
			albums[alKey] = al
			albumOrder = append(albumOrder, alKey)
		}
		al.Plays++
		al.Seconds += secs
		if al.Cover == "" {
			al.Cover = e.Track.Album.PicURL
		}
		if albumTracks[alKey] == nil {
			albumTracks[alKey] = map[string]bool{}
		}
		if !albumTracks[alKey][key] {
			albumTracks[alKey][key] = true
			al.Tracks++
		}
	}
	for _, key := range order {
		st.Top = append(st.Top, *songs[key])
	}
	slices.SortStableFunc(st.Top, func(x, y weekSong) int {
		if x.Plays != y.Plays {
			return y.Plays - x.Plays
		}
		return int(y.Seconds - x.Seconds)
	})
	st.All = st.Top
	if len(st.Top) > 20 {
		st.Top = st.Top[:20]
	}
	for _, name := range artistOrder {
		st.Artists = append(st.Artists, *artists[name])
	}
	slices.SortStableFunc(st.Artists, func(x, y weekArtist) int {
		if x.Plays != y.Plays {
			return y.Plays - x.Plays
		}
		return int(y.Seconds - x.Seconds)
	})
	if len(st.Artists) > 10 {
		st.Artists = st.Artists[:10]
	}
	for _, key := range albumOrder {
		st.Albums = append(st.Albums, *albums[key])
	}
	slices.SortStableFunc(st.Albums, func(x, y weekAlbum) int {
		if x.Plays != y.Plays {
			return y.Plays - x.Plays
		}
		return int(y.Seconds - x.Seconds)
	})
	if len(st.Albums) > 8 {
		st.Albums = st.Albums[:8]
	}
	return st
}

// longSpan says how long a week's plays took, in hours and minutes.
func longSpan(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	if m < 60 {
		return fmt.Sprintf("%d 分", m)
	}
	return fmt.Sprintf("%d 小时 %d 分", m/60, m%60)
}
