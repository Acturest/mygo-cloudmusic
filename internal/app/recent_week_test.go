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

// The home page has 听歌周报 under the daily card, and it opens the week's
// songs.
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
	if !tt.HasText("听歌周报") || !tt.HasText("最常听 最常听") {
		t.Errorf("the home page has no 听歌周报: %q", tt.Texts())
	}
	if err := tt.Click("听歌周报"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.page != pageWeek {
		t.Fatalf("opened %+v, want the week", a.route)
	}
	if !tt.HasText("最常听") {
		t.Error("the week page lists nothing")
	}
}
