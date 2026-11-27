package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// mineView is the search on the listener's own page, the kinds opened
// there and how they are sorted, kept while the page is away.
type mineView struct {
	query        string
	box          ui.Handle
	open         map[string]bool // by the key of the kind
	only         int             // of mineFilters: 0 for all
	playlistSort int
	albumSort    int
}

// mineFilters are the kinds the page may be narrowed to.
var mineFilters = []string{"全部", "歌单", "专辑", "歌手", "播客"}

const (
	onlyAll = iota
	onlyPlaylists
	onlyAlbums
	onlyArtists
	onlyPodcasts
)

// The kinds the page lists, by the keys their opening is kept under.
const (
	mineMade     = "made"
	mineSaved    = "saved"
	mineAlbums   = "albums"
	mineArtists  = "artists"
	minePodcasts = "podcasts"
)

// minePlaylistSorts and mineAlbumSorts are the orders the page may list
// its playlists and albums in.
var (
	minePlaylistSorts = []string{"默认顺序", "按名称", "按歌曲数"}
	mineAlbumSorts    = []string{"默认顺序", "按专辑名", "按艺人"}
)

// shown reports whether the page shows kind, as it is narrowed.
func (v *mineView) shown(kind string) bool {
	switch v.only {
	case onlyPlaylists:
		return kind == mineMade || kind == mineSaved
	case onlyAlbums:
		return kind == mineAlbums
	case onlyArtists:
		return kind == mineArtists
	case onlyPodcasts:
		return kind == minePodcasts
	}
	return true
}

// mineQuery is what a search matches, in lower case.
func mineQuery(q string) string {
	return strings.ToLower(strings.TrimSpace(q))
}

// filterPlaylists returns the playlists whose name or creator has q in it.
func filterPlaylists(lists []netease.Playlist, q string) []netease.Playlist {
	if q == "" {
		return lists
	}
	var out []netease.Playlist
	for _, pl := range lists {
		if strings.Contains(strings.ToLower(pl.Name), q) || strings.Contains(strings.ToLower(pl.Creator.Nickname), q) {
			out = append(out, pl)
		}
	}
	return out
}

// sortPlaylists returns the playlists in the order chosen, the liked songs
// first whatever it is.
func sortPlaylists(lists []netease.Playlist, by int) []netease.Playlist {
	if by == 0 || len(lists) < 2 {
		return lists
	}
	out := slices.Clone(lists)
	slices.SortStableFunc(out, func(x, y netease.Playlist) int {
		if lx, ly := x.SpecialType == 5, y.SpecialType == 5; lx != ly {
			if lx {
				return -1
			}
			return 1
		}
		if by == 2 {
			return y.TrackCount - x.TrackCount
		}
		return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return out
}

// filterAlbums returns the albums q is in: those of an artist it is in
// first, then those by their own name.
func filterAlbums(albums []netease.AlbumProfile, q string) []netease.AlbumProfile {
	if q == "" {
		return albums
	}
	var byArtist, byName []netease.AlbumProfile
	for _, al := range albums {
		switch {
		case slices.ContainsFunc(al.Artists, func(ar netease.Artist) bool { return strings.Contains(strings.ToLower(ar.Name), q) }):
			byArtist = append(byArtist, al)
		case strings.Contains(strings.ToLower(al.Name), q):
			byName = append(byName, al)
		}
	}
	return append(byArtist, byName...)
}

// sortAlbums returns the albums in the order chosen.
func sortAlbums(albums []netease.AlbumProfile, by int) []netease.AlbumProfile {
	if by == 0 || len(albums) < 2 {
		return albums
	}
	out := slices.Clone(albums)
	slices.SortStableFunc(out, func(x, y netease.AlbumProfile) int {
		if by == 2 {
			return strings.Compare(strings.ToLower(x.ArtistNames()), strings.ToLower(y.ArtistNames()))
		}
		return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return out
}

// filterArtists returns the artists whose name has q in it.
func filterArtists(artists []netease.ArtistProfile, q string) []netease.ArtistProfile {
	if q == "" {
		return artists
	}
	var out []netease.ArtistProfile
	for _, ar := range artists {
		if strings.Contains(strings.ToLower(ar.Name), q) {
			out = append(out, ar)
		}
	}
	return out
}

// filterPodcasts returns the podcasts whose name or host has q in it.
func filterPodcasts(pods []netease.Podcast, q string) []netease.Podcast {
	if q == "" {
		return pods
	}
	var out []netease.Podcast
	for _, pod := range pods {
		if strings.Contains(strings.ToLower(pod.Name), q) || strings.Contains(strings.ToLower(pod.DJ.Nickname), q) {
			out = append(out, pod)
		}
	}
	return out
}

// mineSearch is the search and the kinds' filters over the listener's
// page, under who they are.
func (a *app) mineSearch(c *ui.Context) {
	v := &a.mineView
	ui.Row(c).AlignItems(ui.Center).Gap(14).Margin(24, 0, 22, 0).Children(func() {
		p := a.pal
		field := ui.Row(c).Width(300).Height(34).PaddingX(12).Gap(7).Radius(999).AlignItems(ui.Center)
		if c.Focused(v.box) {
			field.Background(p.bg).Shadow(0, 0, 0, 3, p.accent.Alpha(0.25)).Border(1, p.accent.Alpha(0.6))
		} else {
			field.Background(p.hover).Border(1, p.hairline)
		}
		hint := "搜索歌单、专辑、歌手和播客"
		if v.only != onlyAll {
			hint = [...]string{"", "搜索歌单名或创建者", "搜索专辑名或歌手名", "搜索歌手名", "搜索播客名或主播"}[v.only]
		}
		field.Children(func() {
			ui.Icon(c, iconSearch).Size(13, 13).TextColor(p.muted)
			ui.TextInputBase(c.Key("mine-filter"), &v.query).Bind(&v.box).Grow(1).MinWidth(0).
				Placeholder(hint).FontSize(12.5).Label(hint)
			if v.query != "" && iconButton(c.Key("clear"), iconX, 11, p.muted, "清除搜索").Size(20, 20).Clicked() {
				v.query = ""
			}
		})
		if segmented(c.Key("mine-only"), &v.only, mineFilters...) {
			v.box.Focus(c)
		}
	})
}

// foldHead is the title of a kind on the page, with how many there are, a
// control of their order if order is set, and the button that shows those
// past the first row, or hides them again. It reports whether they show:
// all do while the page is searched or narrowed.
func (a *app) foldHead(c *ui.Context, kind, title string, n, perRow int, order func(c *ui.Context)) bool {
	p := a.pal
	v := &a.mineView
	searching := mineQuery(v.query) != "" || v.only != onlyAll
	open := searching || v.open[kind]
	ui.Row(c.Key("head-"+kind)).AlignItems(ui.Center).Gap(10).Margin(34, 0, 14, 0).Children(func() {
		ui.Text(c, title).FontSize(19).FontWeight(700).LetterSpacing(-0.3)
		ui.Text(c, fmt.Sprint(n)).FontSize(13).FontWeight(600).TextColor(p.faint).Margin(3, 0, 0, 0)
		ui.Box(c).Grow(1)
		if order != nil && n > 1 {
			order(c)
		}
		if searching || n <= perRow {
			return
		}
		label := fmt.Sprintf("展开全部 %d", n)
		if open {
			label = "收起"
		}
		b := ui.ButtonBase(c.Key("fold")).Height(28).PaddingX(12).Gap(6).Radius(999).AlignItems(ui.Center).FocusRing(false).
			Role(ui.RoleDisclosure).Label(label)
		b.Expanded(open)
		bg := p.hover
		if b.Hovered() {
			bg = p.press
		}
		b.Background(b.AnimateColor("bg", bg, ui.Animation{Duration: 100 * time.Millisecond}))
		b.Children(func() {
			ui.Text(c, label).FontSize(12.5).SingleLine()
			ui.Icon(c, iconDown).Size(12, 12).TextColor(p.muted)
		})
		if b.Clicked() {
			if v.open == nil {
				v.open = map[string]bool{}
			}
			v.open[kind] = !open
		}
	})
	return open
}

// foldGrid lays n things out as grid does, the first row of them, and the
// rest under it while open.
func (a *app) foldGrid(c *ui.Context, kind string, open bool, n, perRow int, gapY float32, grid func(c *ui.Context) ui.Element, item func(c *ui.Context, i int)) {
	first := min(n, perRow)
	grid(c.Key(kind + "-first")).Children(func() {
		for i := range first {
			item(c, i)
		}
	})
	if n <= first || !open {
		return
	}
	ui.Column(c.Key(kind+"-rest")).Margin(gapY, 0, 0, 0).Children(func() {
		grid(c).Children(func() {
			for i := first; i < n; i++ {
				item(c, i)
			}
		})
	})
}

// orderChip is the button of an order, which opens the menu of the others.
func (a *app) orderChip(c *ui.Context, opts []string, cur *int) {
	p := a.pal
	b := ui.ButtonBase(c.Key("order")).Height(28).PaddingX(10).Gap(5).Radius(999).AlignItems(ui.Center).FocusRing(false).Label("排序：" + opts[*cur])
	color := p.muted
	if b.Hovered() {
		b.Background(p.hover)
		color = p.text
	}
	b.Children(func() {
		ui.Icon(c, iconUpDown).Size(12, 12).TextColor(color)
		ui.Text(c, opts[*cur]).FontSize(12.5).TextColor(color).SingleLine()
	})
	b.Menu(func(m *ui.Menu) {
		for i, label := range opts {
			if m.Item(label).Checked(i == *cur).Chosen() {
				*cur = i
			}
		}
	})
}

// minePage is the part of the listener's own page under who they are: what
// they keep, searched across, narrowed to a kind, folded and sorted.
func (a *app) minePage(c *ui.Context, d *userData) {
	a.loadMyAlbums(false)
	v := &a.mineView
	if v.open == nil {
		v.open = map[string]bool{}
	}
	a.mineSearch(c)
	q := mineQuery(v.query)
	cardCols := a.columns(c, 168)
	cardGrid := func(c *ui.Context) ui.Element {
		return ui.Grid(c).Columns(cardCols).GapX(20).GapY(28)
	}
	found := 0
	shows := func(n int) bool {
		found += n
		return q == "" || n > 0
	}

	// The playlists come a moment after the page; had the sidebar's not
	// come, those the page loaded show.
	made, saved := a.mine, a.saved
	if made == nil && saved == nil && d.loading == 0 {
		made = d.playlists
	}
	for _, kind := range []string{mineMade, mineSaved} {
		if !v.shown(kind) {
			continue
		}
		mine := kind == mineMade
		all, title := made, "创建的歌单"
		if !mine {
			all, title = saved, "收藏的歌单"
		}
		if !mine && len(all) == 0 {
			continue
		}
		lists := sortPlaylists(filterPlaylists(all, q), v.playlistSort)
		if !shows(len(lists)) {
			continue
		}
		open := a.foldHead(c, kind, title, len(lists), cardCols, func(c *ui.Context) {
			a.orderChip(c, minePlaylistSorts, &v.playlistSort)
		})
		if len(all) == 0 {
			a.empty(c, "还没有创建歌单")
			continue
		}
		a.foldGrid(c, kind, open, len(lists), cardCols, 28, cardGrid, func(c *ui.Context, i int) {
			a.playlistCard(c.Key(lists[i].ID), &lists[i])
		})
	}

	if v.shown(mineAlbums) {
		albums := sortAlbums(filterAlbums(a.myAlbums.albums, q), v.albumSort)
		if shows(len(albums)) {
			open := a.foldHead(c, mineAlbums, "收藏的专辑", len(albums), cardCols, func(c *ui.Context) {
				a.orderChip(c, mineAlbumSorts, &v.albumSort)
			})
			if len(a.myAlbums.albums) == 0 {
				a.empty(c, "还没有收藏专辑")
			} else {
				a.foldGrid(c, mineAlbums, open, len(albums), cardCols, 28, cardGrid, func(c *ui.Context, i int) {
					a.albumCard(c.Key(albums[i].ID), &albums[i])
				})
			}
		}
	}

	if d.artistsShown && v.shown(mineArtists) {
		artists := filterArtists(d.artists, q)
		if shows(len(artists)) {
			cols := a.columns(c, 132)
			open := a.foldHead(c, mineArtists, "关注的歌手", len(artists), cols, nil)
			if len(d.artists) == 0 {
				a.empty(c, "还没有关注歌手")
			}
			a.foldGrid(c, mineArtists, open, len(artists), cols, 28, func(c *ui.Context) ui.Element {
				return ui.Grid(c).Columns(cols).GapX(20).GapY(28)
			}, func(c *ui.Context, i int) {
				a.artistCard(c.Key(artists[i].ID), &artists[i])
			})
		}
	}

	if d.podcastsShown && v.shown(minePodcasts) {
		pods := filterPodcasts(d.podcasts, q)
		if shows(len(pods)) {
			cols := a.columns(c, 340)
			open := a.foldHead(c, minePodcasts, "订阅的播客", len(pods), cols, nil)
			if len(d.podcasts) == 0 {
				a.empty(c, "还没有订阅播客")
			}
			a.foldGrid(c, minePodcasts, open, len(pods), cols, 4, func(c *ui.Context) ui.Element {
				return ui.Grid(c).Columns(cols).GapX(8).GapY(4).Margin(0, -12)
			}, func(c *ui.Context, i int) {
				a.podcastRow(c.Key(pods[i].ID), &pods[i])
			})
		}
	}

	if q != "" && found == 0 {
		a.empty(c, "没有找到")
	}
}
