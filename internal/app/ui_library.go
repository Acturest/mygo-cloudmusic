package app

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// albumsState is the albums the listener saved, as the 我的专辑 page lists
// them.
type albumsState struct {
	albums  []netease.AlbumProfile
	loading bool
	loaded  bool
	err     string
}

// fetchAlbums reads the listener's saved albums; tests replace it.
var fetchAlbums = netease.SubscribedAlbums

// loadMyAlbums reads the albums the listener saved once, or again with
// again.
func (a *app) loadMyAlbums(again bool) {
	s := &a.myAlbums
	if a.profile == nil || s.loading || (s.loaded && !again) {
		return
	}
	s.loading, s.err = true, ""
	uid := a.profile.UserID
	go func() {
		albums, err := fetchAlbums()
		a.post(func() {
			if a.profile == nil || a.profile.UserID != uid {
				return
			}
			s.loading, s.loaded = false, true
			if err != nil {
				s.err = "无法读取收藏的专辑，请检查网络后重试"
				return
			}
			s.albums, s.err = albums, ""
			a.orderAlbums()
		})
	}()
}

// myAlbumsSection lists the albums the listener saved in the sidebar, a
// row each, under its title as their playlists are.
func (a *app) myAlbumsSection(c *ui.Context) {
	if a.profile == nil {
		return
	}
	s := &a.myAlbums
	if !s.loaded && !s.loading && s.err == "" {
		a.loadMyAlbums(false)
	}
	if s.loaded && len(s.albums) == 0 && s.err == "" {
		return
	}
	p := a.pal
	const title = "我的专辑"
	ui.Row(c.Key(title)).AlignItems(ui.Center).Margin(18, 4, 6, 6).Children(func() {
		b := ui.ButtonBase(c.Key("toggle")).Grow(1).Height(26).PaddingX(4).Gap(6).Radius(6).
			AlignItems(ui.Center).Justify(ui.Start).Role(ui.RoleDisclosure).Label(title)
		if b.Clicked() {
			a.albumsCollapsed = !a.albumsCollapsed
		}
		b.Expanded(!a.albumsCollapsed)
		if b.Hovered() {
			b.Background(p.hover)
		}
		b.Children(func() {
			ui.Text(c, title).FontSize(11.5).FontWeight(600).TextColor(p.faint).Grow(1)
			arrow := iconDown
			if a.albumsCollapsed {
				arrow = iconForward
			}
			ui.Icon(c, arrow).Size(12, 12).TextColor(p.faint)
		})
	})
	if a.albumsCollapsed {
		return
	}
	switch {
	case s.err != "":
		ui.Text(c, s.err).FontSize(12).TextColor(p.faint).Padding(6, 10)
	case s.loading && !s.loaded:
		ui.Text(c, "正在读取…").FontSize(12).TextColor(p.faint).Padding(6, 10)
	default:
		limit, more := len(s.albums), false
		if !a.settings.SideExpandAll && len(s.albums) > 8 {
			more = true
			if !a.albumsExpanded {
				limit = 8
			}
		}
		for i := 0; i < limit; i++ {
			a.albumRow(c, &s.albums[i])
		}
		if more {
			a.sideMore(c, "more-albums", len(s.albums), &a.albumsExpanded)
		}
	}
}

// albumRow is a saved album in the sidebar, which opens its page.
func (a *app) albumRow(c *ui.Context, al *netease.AlbumProfile) {
	p := a.pal
	selected := a.route.page == pageAlbum && a.route.id == al.ID && !a.nowPlaying
	b := ui.ButtonBase(c.Key(al.ID)).Height(34).PaddingX(8).Gap(10).Radius(8).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(al.Name)
	switch {
	case selected:
		b.Background(p.press)
	case b.Hovered():
		b.Background(p.hover)
	}
	b.Children(func() {
		a.cover(c, al.PicURL, 80, 22, 5)
		ui.Text(c, al.Name).FontSize(13).SingleLine().Shrink(1).MinWidth(0)
	})
	if b.Clicked() {
		a.open(route{page: pageAlbum, id: al.ID})
	}
}

// cloudState is the listener's music cloud drive, as the 音乐云盘 page
// lists it.
type cloudState struct {
	drive   *netease.CloudDrive
	loading bool
	err     string
}

// fetchCloud reads the drive; tests replace it.
var fetchCloud = netease.CloudSongs

// loadCloud reads the drive once, or again with again.
func (a *app) loadCloud(again bool) {
	s := &a.cloud
	if a.profile == nil || s.loading || (s.drive != nil && !again) {
		return
	}
	s.loading, s.err = true, ""
	uid := a.profile.UserID
	go func() {
		drive, err := fetchCloud()
		a.post(func() {
			if a.profile == nil || a.profile.UserID != uid {
				return
			}
			s.loading = false
			if err != nil {
				s.err = "无法读取音乐云盘，请检查网络后重试"
				return
			}
			s.drive, s.err = drive, ""
		})
	}()
}

// cloudUsage says how much of the drive the songs take.
func cloudUsage(d *netease.CloudDrive) string {
	gb := func(n int64) string {
		if n < 1<<30 {
			return fmt.Sprintf("%d MB", n>>20)
		}
		return fmt.Sprintf("%.1f GB", float64(n)/(1<<30))
	}
	if d.Max <= 0 {
		return fmt.Sprintf("%d 首", len(d.Songs))
	}
	return fmt.Sprintf("%d 首 · 已用 %s / %s", len(d.Songs), gb(d.Used), gb(d.Max))
}

// cloudPage lists the songs the listener uploaded to their cloud drive,
// which play whole whatever their rights.
func (a *app) cloudPage(c *ui.Context) {
	if a.profile == nil {
		a.centered(c, "登录后可以播放上传到网易云音乐云盘的歌曲", nil)
		return
	}
	s := &a.cloud
	if s.drive == nil && !s.loading && s.err == "" {
		a.loadCloud(false)
	}
	switch {
	case s.err != "":
		a.centered(c, s.err, func() { a.loadCloud(true) })
		return
	case s.drive == nil:
		a.centered(c, "正在读取音乐云盘…", nil)
		return
	}
	p := a.pal
	tracks := s.drive.Songs
	v := a.playlistView()
	shown := a.listShown(tracks, v)
	header := func(c *ui.Context) {
		a.heading(c, "音乐云盘", cloudUsage(s.drive))
		ui.Row(c).Wrap().GapX(10).GapY(8).Margin(0, 0, 18, 0).Children(func() {
			if len(shown) > 0 {
				if pillButton(c.Key("play"), iconPlay, "播放全部", p.accent, p.onAccent).Clicked() {
					if a.pl.Shuffle() {
						a.pl.ToggleShuffle()
					}
					a.play(shown, firstPlayable(shown), "list", 0)
				}
				if pillButton(c.Key("shuffle"), iconShuffle, "随机播放", p.hover.Over(p.bg), p.text).Clicked() {
					if !a.pl.Shuffle() {
						a.pl.ToggleShuffle()
					}
					a.play(shown, firstPlayable(shown), "list", 0)
				}
			}
			label := "刷新"
			if s.loading {
				label = "正在刷新…"
			}
			if pillButton(c.Key("reload"), iconReload, label, p.hover.Over(p.bg), p.text).Clicked() {
				s.drive = nil
				a.loadCloud(true)
			}
		})
	}
	if len(tracks) == 0 {
		a.trackRows(c, nil, true, header, func(c *ui.Context) {
			a.empty(c, "云盘里还没有歌曲")
		})
		return
	}
	a.trackListRows(c, shown, v.groups, true, header,
		func(c *ui.Context) { a.listTools(c, tracks, shown) }, a.noMatch(shown, tracks)...)
}
