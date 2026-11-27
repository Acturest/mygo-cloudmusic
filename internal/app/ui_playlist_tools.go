package app

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// plView is how a list of songs is looked at: what it is searched for and
// how it is sorted, for as long as its page stays open.
type plView struct {
	route route
	query string
	sort  int
	// groups are the albums or artists the songs shown are grouped by,
	// for 按歌手 and 按专辑; and matched tells whether the cache below
	// holds what the search and sort last gave, for the list as it was.
	groups  []albumGroup
	of      *netease.Track
	n       int
	asked   string
	sorted  int
	tracks  []netease.Track
	matched bool
}

// albumGroup is an album's or an artist's songs, together in a list
// grouped by one: from start, n of them.
type albumGroup struct {
	key                 string
	name, artist, cover string
	id, artistID        int64
	start, n            int
	length              time.Duration
}

// Where 按歌手 and 按专辑 are among plSorts: those whose songs show under a
// title for each artist or album.
const (
	sortDefault = 0
	sortArtist  = 2
	sortAlbum   = 4
)

// plSorts are the orders a list of songs may be listed in.
var plSorts = []string{"默认排序", "按歌名", "按歌手", "按时长", "按专辑"}

// playlistView returns how the list open is looked at, starting afresh
// when another page is opened.
func (a *app) playlistView() *plView {
	v := &a.plView
	if v.route != a.route {
		*v = plView{route: a.route}
	}
	return v
}

// firstArtist is the song's first artist, as the lists group by.
func firstArtist(t *netease.Track) string {
	if len(t.Artists) == 0 {
		return ""
	}
	return t.Artists[0].Name
}

// albumArtist tells apart albums of one name that NetEase does not know,
// as files of the listener's: by their artist. NetEase's own albums are
// told apart by their ID, and keep their songs of several artists together.
func albumArtist(t *netease.Track) string {
	if t.Album.ID != 0 {
		return ""
	}
	return firstArtist(t)
}

// albumKey names the album of t, as the grouped list tells albums apart.
func albumKey(t *netease.Track) string {
	return fmt.Sprintf("%s\x1f%d\x1f%s", t.Album.Name, t.Album.ID, albumArtist(t))
}

// byAlbum orders songs so that each album's keep together: by the album's
// name, then which album of that name it is. Songs of no album come last.
func byAlbum(x, y netease.Track) int {
	if (x.Album.Name == "") != (y.Album.Name == "") {
		if x.Album.Name == "" {
			return 1
		}
		return -1
	}
	if c := strings.Compare(x.Album.Name, y.Album.Name); c != 0 {
		return c
	}
	if x.Album.ID != y.Album.ID {
		if x.Album.ID < y.Album.ID {
			return -1
		}
		return 1
	}
	return strings.Compare(albumArtist(&x), albumArtist(&y))
}

// albumGroups finds the albums of tracks, which byAlbum sorted.
func albumGroups(tracks []netease.Track) []albumGroup {
	var groups []albumGroup
	for i := range tracks {
		t := &tracks[i]
		if n := len(groups); n > 0 && albumKey(&tracks[groups[n-1].start]) == albumKey(t) {
			g := &groups[n-1]
			g.n++
			g.length += t.Length()
			if g.cover == "" {
				g.cover = t.Album.PicURL
			}
			if g.artist != firstArtist(t) {
				g.artist = "多位歌手"
			}
			continue
		}
		name := t.Album.Name
		if name == "" {
			name = "未知专辑"
		}
		artist := firstArtist(t)
		if artist == "" {
			artist = "未知歌手"
		}
		groups = append(groups, albumGroup{key: albumKey(t), name: name, artist: artist, cover: t.Album.PicURL,
			id: t.Album.ID, start: i, n: 1, length: t.Length()})
	}
	return groups
}

// artistGroups finds the artists of tracks, which are sorted by them.
func artistGroups(tracks []netease.Track) []albumGroup {
	var groups []albumGroup
	albums := map[string]bool{}
	for i := range tracks {
		t := &tracks[i]
		name := firstArtist(t)
		if n := len(groups); n > 0 && groups[n-1].key == "artist\x1f"+name {
			g := &groups[n-1]
			g.n++
			g.length += t.Length()
			if g.cover == "" {
				g.cover = t.Album.PicURL
			}
			albums[albumKey(t)] = true
			g.artist = fmt.Sprintf("%d 张专辑", len(albums))
			continue
		}
		clear(albums)
		albums[albumKey(t)] = true
		artist := name
		if artist == "" {
			artist = "未知歌手"
		}
		var id int64
		if len(t.Artists) > 0 {
			id = t.Artists[0].ID
		}
		groups = append(groups, albumGroup{key: "artist\x1f" + name, name: artist, artist: "1 张专辑",
			cover: t.Album.PicURL, artistID: id, start: i, n: 1, length: t.Length()})
	}
	return groups
}

// trackWords is what a song can be found by, in lower case.
func trackWords(t *netease.Track) string {
	words := []string{t.Name, t.Album.Name}
	words = append(words, t.Alias...)
	for _, ar := range t.Artists {
		words = append(words, ar.Name)
	}
	return strings.ToLower(strings.Join(words, "\n"))
}

// listShown returns the songs of tracks the view shows: those its search
// matched, in the order it chose, and their groups when it sorts by artist
// or album.
func (a *app) listShown(tracks []netease.Track, v *plView) []netease.Track {
	if len(tracks) == 0 {
		v.groups = nil
		return tracks
	}
	q := strings.ToLower(strings.TrimSpace(v.query))
	if q == "" && v.sort == sortDefault {
		v.groups = nil
		return tracks
	}
	if v.matched && v.of == &tracks[0] && v.n == len(tracks) && v.asked == q && v.sorted == v.sort {
		return v.tracks
	}
	out := make([]netease.Track, 0, len(tracks))
	for i := range tracks {
		if q == "" || strings.Contains(trackWords(&tracks[i]), q) {
			out = append(out, tracks[i])
		}
	}
	switch v.sort {
	case 1:
		slices.SortStableFunc(out, func(x, y netease.Track) int { return strings.Compare(x.Name, y.Name) })
	case sortArtist:
		slices.SortStableFunc(out, func(x, y netease.Track) int {
			return strings.Compare(firstArtist(&x), firstArtist(&y))
		})
	case 3:
		slices.SortStableFunc(out, func(x, y netease.Track) int {
			return int(y.Length() - x.Length())
		})
	case sortAlbum:
		slices.SortStableFunc(out, byAlbum)
	}
	v.groups = nil
	switch {
	case v.sort == sortArtist && a.route.page != pageArtist:
		v.groups = artistGroups(out)
	case v.sort == sortAlbum && a.route.page != pageAlbum:
		v.groups = albumGroups(out)
	}
	v.of, v.n, v.asked, v.sorted, v.tracks, v.matched = &tracks[0], len(tracks), q, v.sort, out, true
	return out
}

// longTime formats a duration in hours, minutes and seconds, as a list's
// whole play time reads.
func longTime(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	if s < 60 {
		return fmt.Sprintf("%d 秒", s)
	}
	m := s / 60
	if h := m / 60; h > 0 {
		return fmt.Sprintf("%d 小时 %d 分钟", h, m%60)
	}
	return fmt.Sprintf("%d 分钟", m)
}

// totalOf returns how long the songs play together.
func totalOf(tracks []netease.Track) time.Duration {
	var total time.Duration
	for i := range tracks {
		total += tracks[i].Length()
	}
	return total
}

// noMatch is the footer of a list whose search matched no songs.
func (a *app) noMatch(shown, all []netease.Track) []func(c *ui.Context) {
	if len(shown) > 0 || len(all) == 0 {
		return nil
	}
	return []func(c *ui.Context){func(c *ui.Context) { a.empty(c, "没有匹配的歌曲") }}
}

// listTools is over a list of songs: how many there are and how long they
// play, a search among them, and how they are sorted.
func (a *app) listTools(c *ui.Context, all, shown []netease.Track) {
	if len(all) == 0 {
		return
	}
	p, v := a.pal, &a.plView
	ui.Row(c.Key("list-tools")).Gap(10).AlignItems(ui.Center).Margin(0, 4, 10, 4).Children(func() {
		line := fmt.Sprintf("共 %d 首 · %s", len(all), longTime(totalOf(all)))
		if strings.TrimSpace(v.query) != "" {
			line = fmt.Sprintf("找到 %d 首 · %s", len(shown), longTime(totalOf(shown)))
		}
		ui.Text(c, line).FontSize(12.5).TextColor(p.muted).Grow(1).Shrink(1).MinWidth(0).SingleLine()

		field := ui.Row(c).Width(210).Height(32).PaddingX(12).Gap(7).Radius(999).AlignItems(ui.Center)
		if c.Focused(a.filterBox) {
			field.Background(p.bg).Shadow(0, 0, 0, 3, p.accent.Alpha(0.25)).Border(1, p.accent.Alpha(0.6))
		} else {
			field.Background(p.hover).Border(1, p.hairline)
		}
		field.Children(func() {
			ui.Icon(c, iconSearch).Size(13, 13).TextColor(p.muted)
			ui.TextInputBase(c.Key("filter"), &v.query).Bind(&a.filterBox).Grow(1).MinWidth(0).
				Placeholder("在列表内搜索").FontSize(12.5).Label("在列表内搜索")
			if v.query != "" && iconButton(c.Key("clear"), iconX, 11, p.muted, "清除搜索").Size(20, 20).Clicked() {
				v.query = ""
			}
		})

		sort := ui.ButtonBase(c.Key("sort")).Height(32).PaddingX(12).Gap(6).Radius(999).AlignItems(ui.Center).FocusRing(false).Label("排序")
		bg := p.hover
		if sort.Hovered() {
			bg = p.press
		}
		sort.Background(sort.AnimateColor("bg", bg, ui.Animation{Duration: 100 * time.Millisecond}))
		sort.Children(func() {
			ui.Text(c, plSorts[v.sort]).FontSize(12.5).SingleLine()
			ui.Icon(c, iconDown).Size(12, 12).TextColor(p.muted)
		})
		sort.Menu(func(m *ui.Menu) {
			for i, label := range plSorts {
				if m.Item(label).Checked(i == v.sort).Chosen() {
					v.sort = i
				}
			}
		})
	})
}

// groupTitle is an album's or an artist's songs together in a list sorted
// by one, over them.
func (a *app) groupTitle(c *ui.Context, g albumGroup, first bool) {
	p := a.pal
	top := float32(18)
	if first {
		top = 6
	}
	ui.Row(c.Key(fmt.Sprintf("group-%d-%s", g.start, g.key))).Padding(top, 12, 6, 12).Gap(12).AlignItems(ui.Center).Children(func() {
		a.cover(c, g.cover, 96, 40, 8)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			title := ui.RichText(c).FontSize(15).FontWeight(700).TextColor(p.text).SingleLine()
			title.Children(func() {
				switch {
				case g.id > 0:
					a.link(c.Key("album"), g.name, p.text, p.accent, route{page: pageAlbum, id: g.id})
				case g.artistID > 0:
					a.link(c.Key("artist"), g.name, p.text, p.accent, route{page: pageArtist, id: g.artistID})
				default:
					ui.Text(c, g.name)
				}
			})
			ui.Text(c, fmt.Sprintf("%s · %d 首 · %s", g.artist, g.n, longTime(g.length))).
				FontSize(12).TextColor(p.muted).SingleLine()
		})
	})
}
