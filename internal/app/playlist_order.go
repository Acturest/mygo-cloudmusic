package app

import (
	"slices"
	"sort"

	"netease-music-mygo/internal/netease"
)

// orderMine puts the listener's playlists in the order they last listened
// to them, the liked songs first: their recent order is kept in the
// settings, and those it does not know yet follow.
func (a *app) orderMine() {
	if len(a.mine) < 2 {
		return
	}
	rank := make(map[int64]int, len(a.settings.PlaylistOrder))
	for i, id := range a.settings.PlaylistOrder {
		rank[id] = i
	}
	liked := slices.IndexFunc(a.mine, func(pl netease.Playlist) bool { return pl.SpecialType == 5 })
	rest := make([]netease.Playlist, 0, len(a.mine))
	for i, pl := range a.mine {
		if i != liked {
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
	if liked >= 0 {
		a.mine = append([]netease.Playlist{a.mine[liked]}, rest...)
	} else {
		a.mine = rest
	}
}

// playlistPlayed moves the listener's playlist id under the liked songs:
// it is the one they just listened to. The liked songs stay first.
func (a *app) playlistPlayed(id int64) {
	at := slices.IndexFunc(a.mine, func(pl netease.Playlist) bool { return pl.ID == id })
	if at < 0 || a.mine[at].SpecialType == 5 {
		return
	}
	pl := a.mine[at]
	a.mine = slices.Delete(slices.Clone(a.mine), at, at+1)
	liked := slices.IndexFunc(a.mine, func(pl netease.Playlist) bool { return pl.SpecialType == 5 })
	under := 0
	if liked >= 0 {
		under = liked + 1
	}
	a.mine = slices.Insert(a.mine, under, pl)
	order := []int64{id}
	for _, was := range a.settings.PlaylistOrder {
		if was != id {
			order = append(order, was)
		}
	}
	a.settings.PlaylistOrder = order
	a.settings.save()
	a.redraw()
}
