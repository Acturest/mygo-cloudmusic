package app

import (
	"testing"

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
