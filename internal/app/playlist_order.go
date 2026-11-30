package app

import (
	"slices"
	"sort"

	"netease-music-mygo/internal/netease"
)

// orderedPlaylists puts lists in the order ids keeps them, by NetEase's id;
// those not in it follow, in the order they came. With liked set, the liked
// songs stay first whatever the order says.
func orderedPlaylists(lists []netease.Playlist, ids []int64, liked bool) []netease.Playlist {
	if len(lists) < 2 {
		return lists
	}
	rank := make(map[int64]int, len(ids))
	for i, id := range ids {
		rank[id] = i
	}
	pinned := -1
	if liked {
		pinned = slices.IndexFunc(lists, func(pl netease.Playlist) bool { return pl.SpecialType == 5 })
	}
	rest := make([]netease.Playlist, 0, len(lists))
	for i, pl := range lists {
		if i != pinned {
			rest = append(rest, pl)
		}
	}
	sort.SliceStable(rest, func(i, j int) bool {
		ri, iok := rank[rest[i].ID]
		rj, jok := rank[rest[j].ID]
		switch {
		case iok && jok:
			return ri < rj
		case iok:
			return true
		case jok:
			return false
		}
		return false
	})
	if pinned >= 0 {
		return append([]netease.Playlist{lists[pinned]}, rest...)
	}
	return rest
}

// orderedAlbums puts albums in the order ids keeps them; those not in it
// follow.
func orderedAlbums(albums []netease.AlbumProfile, ids []int64) []netease.AlbumProfile {
	if len(albums) < 2 {
		return albums
	}
	rank := make(map[int64]int, len(ids))
	for i, id := range ids {
		rank[id] = i
	}
	out := slices.Clone(albums)
	sort.SliceStable(out, func(i, j int) bool {
		ri, iok := rank[out[i].ID]
		rj, jok := rank[out[j].ID]
		switch {
		case iok && jok:
			return ri < rj
		case iok:
			return true
		case jok:
			return false
		}
		return false
	})
	return out
}

// orderMine puts the listener's own playlists in the order they last
// listened to them, the liked songs first.
func (a *app) orderMine() {
	a.mine = orderedPlaylists(a.mine, a.settings.PlaylistOrder, true)
}

// orderSaved puts the saved playlists in the order they last listened to.
func (a *app) orderSaved() {
	a.saved = orderedPlaylists(a.saved, a.settings.SavedOrder, false)
}

// orderAlbums puts the saved albums in the order they last listened to.
func (a *app) orderAlbums() {
	a.myAlbums.albums = orderedAlbums(a.myAlbums.albums, a.settings.AlbumOrder)
}

// bumpedIDs puts id first in a kept order, without it elsewhere.
func bumpedIDs(ids []int64, id int64) []int64 {
	out := []int64{id}
	for _, was := range ids {
		if was != id {
			out = append(out, was)
		}
	}
	return out
}

// playlistPlayed moves the playlist just listened to to the top of the
// sidebar's lists: under the liked songs among those the listener made, and
// first among those they saved.
func (a *app) playlistPlayed(id int64) {
	changed := false
	if at := slices.IndexFunc(a.mine, func(pl netease.Playlist) bool { return pl.ID == id }); at >= 0 && a.mine[at].SpecialType != 5 {
		pl := a.mine[at]
		a.mine = slices.Delete(slices.Clone(a.mine), at, at+1)
		liked := slices.IndexFunc(a.mine, func(pl netease.Playlist) bool { return pl.SpecialType == 5 })
		under := 0
		if liked >= 0 {
			under = liked + 1
		}
		a.mine = slices.Insert(a.mine, under, pl)
		a.settings.PlaylistOrder = bumpedIDs(a.settings.PlaylistOrder, id)
		changed = true
	}
	if at := slices.IndexFunc(a.saved, func(pl netease.Playlist) bool { return pl.ID == id }); at >= 0 {
		pl := a.saved[at]
		a.saved = slices.Delete(slices.Clone(a.saved), at, at+1)
		a.saved = slices.Insert(a.saved, 0, pl)
		a.settings.SavedOrder = bumpedIDs(a.settings.SavedOrder, id)
		changed = true
	}
	if changed {
		a.settings.save()
		a.redraw()
	}
}

// albumPlayed moves the album just listened to to the top of the sidebar's
// saved albums.
func (a *app) albumPlayed(id int64) {
	albums := a.myAlbums.albums
	at := slices.IndexFunc(albums, func(al netease.AlbumProfile) bool { return al.ID == id })
	if at < 0 {
		return
	}
	al := albums[at]
	albums = slices.Delete(slices.Clone(albums), at, at+1)
	a.myAlbums.albums = slices.Insert(albums, 0, al)
	a.settings.AlbumOrder = bumpedIDs(a.settings.AlbumOrder, id)
	a.settings.save()
	a.redraw()
}
