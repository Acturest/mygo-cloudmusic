package app

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The sidebar's playlists follow the last one listened to, under the liked
// songs, which stay first.
func TestPlaylistOrderFollowsListening(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.mine = []netease.Playlist{
		{ID: 1, Name: "我喜欢的音乐", SpecialType: 5},
		{ID: 2, Name: "A"},
		{ID: 3, Name: "B"},
		{ID: 4, Name: "C"},
	}
	ids := func() []int64 {
		var out []int64
		for _, pl := range a.mine {
			out = append(out, pl.ID)
		}
		return out
	}
	a.playlistPlayed(3)
	if got := ids(); len(got) != 4 || got[0] != 1 || got[1] != 3 || got[2] != 2 || got[3] != 4 {
		t.Fatalf("after B the sidebar lists %v", got)
	}
	a.playlistPlayed(4)
	if got := ids(); len(got) != 4 || got[0] != 1 || got[1] != 4 || got[2] != 3 || got[3] != 2 {
		t.Fatalf("after C the sidebar lists %v", got)
	}
	a.playlistPlayed(1)
	if got := ids(); got[0] != 1 || got[1] != 4 {
		t.Fatalf("the liked songs moved: %v", got)
	}
	// The order kept in the settings comes back as it was.
	a.settings = defaultSettings()
	a.settings.PlaylistOrder = []int64{4, 3}
	a.mine = []netease.Playlist{
		{ID: 2, Name: "A"},
		{ID: 1, Name: "我喜欢的音乐", SpecialType: 5},
		{ID: 3, Name: "B"},
		{ID: 4, Name: "C"},
	}
	a.orderMine()
	if got := ids(); got[0] != 1 || got[1] != 4 || got[2] != 3 || got[3] != 2 {
		t.Fatalf("the kept order loaded as %v", got)
	}
}

// Saved playlists and albums follow the last one listened to, with no pin.
func TestSavedAndAlbumsOrderFollowListening(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.saved = []netease.Playlist{{ID: 2, Name: "A"}, {ID: 3, Name: "B"}, {ID: 4, Name: "C"}}
	a.playlistPlayed(3)
	if a.saved[0].ID != 3 || a.saved[1].ID != 2 || a.saved[2].ID != 4 {
		t.Fatalf("saved after B: %+v", a.saved)
	}
	a.playlistPlayed(4)
	if a.saved[0].ID != 4 || a.saved[1].ID != 3 || a.saved[2].ID != 2 {
		t.Fatalf("saved after C: %+v", a.saved)
	}
	a.settings.SavedOrder = []int64{4, 3}
	a.saved = []netease.Playlist{{ID: 2}, {ID: 3}, {ID: 4}}
	a.orderSaved()
	if a.saved[0].ID != 4 || a.saved[1].ID != 3 || a.saved[2].ID != 2 {
		t.Fatalf("saved kept order loaded as %+v", a.saved)
	}

	a.myAlbums.albums = []netease.AlbumProfile{{ID: 11}, {ID: 12}, {ID: 13}}
	a.albumPlayed(12)
	if a.myAlbums.albums[0].ID != 12 || a.myAlbums.albums[1].ID != 11 || a.myAlbums.albums[2].ID != 13 {
		t.Fatalf("albums after 12: %+v", a.myAlbums.albums)
	}
	a.albumPlayed(13)
	if a.myAlbums.albums[0].ID != 13 || a.myAlbums.albums[1].ID != 12 || a.myAlbums.albums[2].ID != 11 {
		t.Fatalf("albums after 13: %+v", a.myAlbums.albums)
	}
	a.settings.AlbumOrder = []int64{13, 12}
	a.myAlbums.albums = []netease.AlbumProfile{{ID: 11}, {ID: 12}, {ID: 13}}
	a.orderAlbums()
	if a.myAlbums.albums[0].ID != 13 || a.myAlbums.albums[1].ID != 12 || a.myAlbums.albums[2].ID != 11 {
		t.Fatalf("albums kept order loaded as %+v", a.myAlbums.albums)
	}
}

// The sidebar lists eight of a longer set, with a fold for the rest, unless
// the settings show them all.
func TestSidebarPlaylistsFoldAtEight(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.mine = []netease.Playlist{{ID: 1, Name: "我喜欢的音乐", SpecialType: 5}}
	for i := 2; i <= 11; i++ {
		a.mine = append(a.mine, netease.Playlist{ID: int64(i), Name: fmt.Sprintf("歌单%d", i)})
	}
	tt := ui.NewTester(a.view, 1200, 1000)
	tt.Frame()
	tt.Frame()
	if tt.HasText("歌单10") || !tt.HasText("展开全部 11") {
		t.Fatalf("the sidebar did not fold at eight: %q", tt.Texts())
	}
	if err := tt.Click("展开全部 11"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("歌单10") {
		t.Fatal("the fold did not show the rest")
	}
	a.settings.SideExpandAll = true
	tt.Frame()
	tt.Frame()
	if !tt.HasText("歌单10") || tt.HasText("展开全部 11") {
		t.Fatal("全部展开 did not show every playlist")
	}
}
