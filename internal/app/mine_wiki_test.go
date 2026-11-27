package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The listener's page searches across what they keep, narrows to a kind,
// folds what is long and sorts the playlists and albums.
func TestMinePage(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 7, Nickname: "me"}
	var made []netease.Playlist
	for i := 0; i < 10; i++ {
		made = append(made, netease.Playlist{ID: int64(100 + i), Name: "歌单" + string(rune('a'+i))})
	}
	a.mine = made
	a.saved = []netease.Playlist{{ID: 20, Name: "收藏的一个"}}
	a.myAlbums = albumsState{loaded: true, albums: []netease.AlbumProfile{
		{Album: netease.Album{ID: 42, Name: "第一张专辑"}, Artists: []netease.Artist{{Name: "某人"}}},
	}}
	a.users[7] = &userData{
		user:          &netease.User{UserID: 7, Nickname: "me"},
		artistsShown:  true,
		artists:       []netease.ArtistProfile{{ID: 3, Name: "某歌手"}},
		podcastsShown: true,
		podcasts:      []netease.Podcast{{ID: 4, Name: "某播客"}},
	}
	a.route = route{page: pageUser, id: 7}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if _, ok := tt.Find("搜索歌单、专辑、歌手和播客"); !ok {
		t.Error("the page has no search")
	}
	if a.mineView.open[mineMade] {
		t.Fatal("the long section starts open")
	}
	if err := tt.Click("展开全部 10"); err != nil {
		t.Fatalf("the long section cannot be folded open: %v", err)
	}
	tt.Frame()
	if !a.mineView.open[mineMade] {
		t.Error("folding open did not open the section")
	}

	// Narrowed to albums, the playlists go.
	if err := tt.Click("专辑"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if tt.HasText("创建的歌单") {
		t.Error("the albums filter still shows the playlists")
	}
	if !tt.HasText("收藏的专辑") {
		t.Error("the albums filter hides the albums")
	}
	if err := tt.Click("全部"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()

	// A search over the page finds in every kind at once.
	a.mineView.query = "第一张"
	tt.Frame()
	if !tt.HasText("收藏的专辑") || tt.HasText("创建的歌单") {
		t.Errorf("searching the page did not narrow it: %q", tt.Texts())
	}
	a.mineView.query = ""
	a.mineView.playlistSort = 1
	tt.Frame()
	if !tt.HasText("按名称") {
		t.Error("the order chip does not say the order chosen")
	}
}

// The playlists take the order chosen, the liked songs first.
func TestMineSortPlaylists(t *testing.T) {
	lists := []netease.Playlist{
		{ID: 1, Name: "b", TrackCount: 2},
		{ID: 2, Name: "a", TrackCount: 9},
		{ID: 3, Name: "liked", TrackCount: 1, SpecialType: 5},
	}
	if got := sortPlaylists(lists, 1); got[0].ID != 3 || got[1].Name != "a" {
		t.Errorf("按名称 gave %+v, want the liked first, then a", got)
	}
	if got := sortPlaylists(lists, 2); got[1].ID != 2 {
		t.Errorf("按歌曲数 gave %+v, want a before b", got)
	}
}

// Now Playing has a 百科 pane for a song of NetEase's.
func TestWikiPane(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := netease.Track{ID: 9, Name: "一首歌", Duration: 200000}
	a.pl.Cue([]netease.Track{tr})
	a.pl.SetLyrics(nil)
	a.wiki = wikiState{track: 9, wiki: &netease.SongWiki{
		Facts:  []netease.WikiFact{{Label: "曲风", Values: []string{"J-Pop"}}},
		Intro:  "这首歌的创作背景。",
		Memory: []netease.WikiLine{{Title: "第一次听", Detail: "2024-08-01 · 夏"}},
	}}
	a.nowPlaying = true
	a.npPane = paneWiki
	tt := ui.NewTester(a.view, 1200, 800)
	settle := func() {
		tt.Frame()
		tt.Advance(time.Second)
		tt.Frame()
	}
	settle()
	if _, ok := tt.Find("百科"); !ok {
		t.Errorf("Now Playing has no 百科 tab: %q", tt.Texts())
	}
	if !tt.HasText("回忆坐标") || !tt.HasText("第一次听") || !tt.HasText("2024-08-01 · 夏") {
		t.Errorf("the wiki has no memory: %q", tt.Texts())
	}
	if !tt.HasText("歌曲详情") || !tt.HasText("J-Pop") || !tt.HasText("这首歌的创作背景。") {
		t.Errorf("the wiki pane shows nothing: %q", tt.Texts())
	}
	// A program has no wiki, and no tab for it.
	p := netease.Track{ID: 10, Name: "一期节目", ProgramID: 5}
	if wikiShown(&p) {
		t.Error("a program is said to have a wiki")
	}
}
