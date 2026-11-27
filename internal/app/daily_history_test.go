package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The daily page opens the history of the daily recommendations.
func TestDailyHistoryButton(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 7, Nickname: "me"}
	a.daily = []netease.Track{{ID: 1, Name: "今天的第一首", Duration: 60000}}
	a.route = route{page: pageDaily}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("历史日推"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route.page != pageHistoryDaily {
		t.Fatalf("opened %+v, want the daily history", a.route)
	}
}

// The daily history lists the days NetEase keeps, and the songs of the day
// picked among them.
func TestHistoryDailyPage(t *testing.T) {
	today := time.Now().Format("2006-01-02")
	yesterday := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 7, Nickname: "me"}
	a.hist = historyDaily{
		forUser: 7,
		asked:   true,
		days:    []string{today, yesterday},
		note:    "保留最近 5 天",
		date:    today,
		songs:   []netease.Track{{ID: 2, Name: "那天的歌", Duration: 120000}},
	}
	a.route = route{page: pageHistoryDaily}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if !tt.HasText("历史日推") || !tt.HasText("那天的歌") {
		t.Errorf("the history lists no songs: %q", tt.Texts())
	}
	if !tt.HasText("今天") || !tt.HasText("昨天") {
		t.Errorf("the history lists no days: %q", tt.Texts())
	}
	if !tt.HasText("保留最近 5 天") {
		t.Errorf("the history does not say what NetEase keeps: %q", tt.Texts())
	}
}

// 每日推荐 is out of the sidebar; the home page's card opens it.
func TestSidebarDaily(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 7, Nickname: "me"}
	a.mine = []netease.Playlist{{ID: 5, Name: "我喜欢的音乐"}}
	a.saved = []netease.Playlist{{ID: 20, Name: "飙升榜"}}
	a.myAlbums = albumsState{loaded: true, albums: []netease.AlbumProfile{
		{Album: netease.Album{ID: 42, Name: "第一张"}},
	}}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if tt.HasText("每日推荐") {
		t.Errorf("the sidebar still lists 每日推荐: %q", tt.Texts())
	}

	a.route = route{page: pageHome}
	a.featured = []netease.Playlist{{ID: 10, Name: "推荐"}}
	a.charts = []netease.Playlist{{ID: 11, Name: "飙升榜"}}
	a.daily = []netease.Track{{ID: 1, Name: "今天的歌", Duration: 60000}}
	tt.Frame()
	if err := tt.Click("每日推荐"); err != nil {
		t.Fatalf("the home page has no daily card: %v", err)
	}
	tt.Frame()
	if a.route.page != pageDaily {
		t.Fatalf("opened %+v, want the daily page", a.route)
	}
}
