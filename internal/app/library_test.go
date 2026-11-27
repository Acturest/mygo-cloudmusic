package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The list filters on the songs, their artists and their albums, sorts as
// chosen, and groups the songs by artist or album.
func TestListShown(t *testing.T) {
	tracks := []netease.Track{
		{ID: 1, Name: "Beta", Artists: []netease.Artist{{Name: "X"}}, Album: netease.Album{Name: "One"}, Duration: 200000},
		{ID: 2, Name: "Alpha", Artists: []netease.Artist{{Name: "Y"}}, Album: netease.Album{Name: "Two"}, Duration: 100000},
	}
	a := newTestApp()
	v := &plView{}
	if got := a.listShown(tracks, v); len(got) != 2 || got[0].ID != 1 {
		t.Fatalf("the default order changed: %+v", got)
	}
	for _, tc := range []struct {
		query string
		want  int64
	}{
		{"alpha", 2}, {"two", 2}, {"y", 2}, {"x", 1}, {"nothing", 0},
	} {
		v.query = tc.query
		got := a.listShown(tracks, v)
		switch {
		case tc.want == 0 && len(got) != 0:
			t.Errorf("searching %q gave %+v, want nothing", tc.query, got)
		case tc.want != 0 && (len(got) != 1 || got[0].ID != tc.want):
			t.Errorf("searching %q gave %+v, want the song %d", tc.query, got, tc.want)
		}
	}
	v = &plView{sort: 1}
	if got := a.listShown(tracks, v); got[0].ID != 2 {
		t.Error("按歌名 did not order the songs by name")
	}
	if len(v.groups) != 0 {
		t.Error("按歌名 grouped the songs")
	}
	v = &plView{sort: 3}
	if got := a.listShown(tracks, v); got[0].ID != 1 {
		t.Error("按时长 did not order the songs by length")
	}
	v = &plView{sort: sortArtist}
	got := a.listShown(tracks, v)
	if len(got) != 2 || len(v.groups) != 2 || v.groups[0].name != "X" || v.groups[0].n != 1 {
		t.Errorf("按歌手 did not group the songs by artist: %+v %+v", got, v.groups)
	}
	v = &plView{sort: sortAlbum}
	got = a.listShown(tracks, v)
	if len(got) != 2 || len(v.groups) != 2 || v.groups[0].name != "One" || v.groups[0].artist != "X" {
		t.Errorf("按专辑 did not group the songs by album: %+v %+v", got, v.groups)
	}
	// Searching within a grouped list groups what matched.
	v.query = "alpha"
	got = a.listShown(tracks, v)
	if len(got) != 1 || len(v.groups) != 1 || v.groups[0].name != "Two" {
		t.Errorf("searching a grouped list gave %+v %+v", got, v.groups)
	}
}

func TestLongTime(t *testing.T) {
	for _, tc := range []struct {
		secs int
		want string
	}{
		{42, "42 秒"}, {60, "1 分钟"}, {600, "10 分钟"}, {3900, "1 小时 5 分钟"},
	} {
		if got := longTime(time.Duration(tc.secs) * time.Second); got != tc.want {
			t.Errorf("longTime(%d) = %q, want %q", tc.secs, got, tc.want)
		}
	}
}

// A playlist shows how many songs it has and how long they play over its
// list, searches them from there, and groups them by artist or album.
func TestPlaylistListTools(t *testing.T) {
	a := newTestApp()
	a.playlists[5] = &netease.Playlist{ID: 5, Name: "测试歌单", Tracks: []netease.Track{
		{ID: 1, Name: "Alpha", Duration: 120000},
		{ID: 2, Name: "Beta", Duration: 180000},
	}}
	a.route = route{page: pagePlaylist, id: 5}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if !tt.HasText("共 2 首 · 5 分钟") {
		t.Errorf("the list does not say how many songs and how long: %q", tt.Texts())
	}
	if _, ok := tt.Find("在列表内搜索"); !ok {
		t.Error("the list has no search")
	}
	if _, ok := tt.Find("排序"); !ok {
		t.Error("the list has no sort")
	}
	a.plView.query = "alpha"
	tt.Frame()
	if !tt.HasText("找到 1 首") {
		t.Errorf("searching the list did not narrow it: %q", tt.Texts())
	}
	a.plView.query = ""
	a.plView.sort = sortArtist
	tt.Frame()
	if !tt.HasText("未知歌手") || !tt.HasText("1 张专辑 · 2 首 · 5 分钟") {
		t.Errorf("按歌手 built no group title: %q", tt.Texts())
	}
}

// The sidebar lists the saved albums under the saved playlists, and opens
// the cloud drive.
func TestLibrarySidebar(t *testing.T) {
	a := newTestApp()
	a.profile = &netease.Profile{UserID: 7, Nickname: "me"}
	a.myAlbums = albumsState{loaded: true, albums: []netease.AlbumProfile{
		{Album: netease.Album{ID: 42, Name: "第一张"}},
	}}
	a.albums[42] = &albumData{album: &netease.AlbumProfile{
		Album: netease.Album{ID: 42, Name: "第一张"},
		Songs: []netease.Track{{ID: 3, Name: "专辑里的歌", Duration: 120000}},
	}}
	a.cloud = cloudState{drive: &netease.CloudDrive{Songs: []netease.Track{
		{ID: 9, Name: "云上的歌", Duration: 60000},
	}}}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if !tt.HasText("我的专辑") || !tt.HasText("第一张") {
		t.Errorf("the sidebar does not list the saved albums: %q", tt.Texts())
	}
	if err := tt.Click("第一张"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route != (route{page: pageAlbum, id: 42}) {
		t.Fatalf("opened %+v, want the album 42", a.route)
	}
	if !tt.HasText("共 1 首 · 2 分钟") {
		t.Errorf("the album has no list tools: %q", tt.Texts())
	}
	if err := tt.Click("音乐云盘"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.route != (route{page: pageCloud}) {
		t.Fatalf("opened %+v, want the cloud drive", a.route)
	}
	if !tt.HasText("云上的歌") || !tt.HasText("共 1 首 · 1 分钟") {
		t.Errorf("the cloud page lists nothing or has no tools: %q", tt.Texts())
	}
	if err := tt.Click("云上的歌"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(a.pl.Queue()) == 0 {
		t.Error("clicking a cloud song did not queue it")
	}
}
