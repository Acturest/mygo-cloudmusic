package app

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The songs played are kept as history, each once, the latest first, and
// those heard too briefly are not.
func TestPlayHistory(t *testing.T) {
	old := playHistoryPath
	playHistoryPath = func() (string, error) { return filepath.Join(t.TempDir(), "history.json"), nil }
	defer func() { playHistoryPath = old }()
	a := newTestApp()
	a.remember(netease.Track{ID: 1, Name: "一"}, 11*time.Second)
	a.remember(netease.Track{ID: 2, Name: "二"}, 11*time.Second)
	a.remember(netease.Track{ID: 1, Name: "一"}, 11*time.Second)
	a.remember(netease.Track{ID: 3, Name: "三"}, 2*time.Second)
	if len(a.recent.played) != 2 {
		t.Fatalf("kept %d songs, want 2", len(a.recent.played))
	}
	if a.recent.played[0].Track.ID != 1 || a.recent.played[0].Plays != 2 {
		t.Errorf("the latest is %+v, want 一 played twice", a.recent.played[0])
	}
	if got := a.weekSongs(); len(got) != 2 || got[0].ID != 1 {
		t.Errorf("the week's songs are %+v, want 一 first", got)
	}
	a.clearHistory()
	if len(a.recent.played) != 0 {
		t.Error("clearing the history kept songs")
	}
}

// The week and its all time report mix the account's record, which counts
// the phone's plays too.
func TestWeekAccountMixing(t *testing.T) {
	a := newTestApp()
	a.profile = &netease.Profile{UserID: 7}
	song := netease.Track{ID: 2, Name: "手机听过的", Artists: []netease.Artist{{Name: "歌手"}}}
	a.acct = acctRecord{loaded: true,
		week: []netease.PlayRecord{{PlayCount: 5, Track: song}},
		all:  []netease.PlayRecord{{PlayCount: 42, Track: song}},
	}
	st := a.weekStats(0)
	if !a.mergeWeek(&st) || len(st.Top) != 1 || st.Top[0].Plays != 5 || st.Plays != 5 {
		t.Fatalf("the week did not mix the account: %+v", st.Top)
	}
	if len(st.Top) > 0 && a.weekStats(0).Tracks != 0 {
		t.Error("the account was mixed into the local stats")
	}
	all := a.allStats()
	if !a.mergeAll(&all) || len(all.Top) != 1 || all.Top[0].Plays != 42 {
		t.Fatalf("all time did not mix the account: %+v", all.Top)
	}
}

// 最近播放 lists the songs played on this computer.
func TestRecentPage(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.recent = recentState{loaded: true, played: addPlayed(nil, netease.Track{ID: 1, Name: "最近的歌"}, time.Now())}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if !tt.HasText("最近播放") {
		t.Error("the sidebar has no 最近播放")
	}
	a.route = route{page: pageRecent}
	tt.Frame()
	if !tt.HasText("最近的歌") || !tt.HasText("1 首 · 本机播放记录") {
		t.Errorf("the page lists nothing: %q", tt.Texts())
	}
}

// 听歌周报 has no entry on the home page now; the page still lists the
// week's songs when opened.
func TestWeekCard(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.featured = []netease.Playlist{{ID: 10, Name: "推荐"}}
	a.charts = []netease.Playlist{{ID: 11, Name: "飙升榜"}}
	a.daily = []netease.Track{{ID: 1, Name: "今天的歌", Duration: 60000}}
	song := netease.Track{ID: 2, Name: "最常听"}
	a.recent = recentState{
		loaded: true,
		played: addPlayed(nil, song, time.Now()),
		events: []playEvent{{Track: song, At: time.Now().UnixMilli(), Seconds: 120}},
	}
	a.route = route{page: pageHome}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if tt.HasText("听歌周报") {
		t.Errorf("the home page still has the 听歌周报 entry: %q", tt.Texts())
	}
	a.route = route{page: pageWeek}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("最常听") {
		t.Error("the week page lists nothing")
	}
}
