package app

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The 百科 pane of Now Playing: what NetEase's song wiki says of the song
// playing.

// fetchSongWiki reads the wiki of a song; tests replace it.
var fetchSongWiki = netease.SongWikiOf

// wikiState is the wiki of one song, as it loads and is read.
type wikiState struct {
	track     int64
	wiki      *netease.SongWiki
	loading   bool
	err       string
	scroll    ui.ScrollState
	introOpen bool
	opening   int64 // the song similar to this one being opened
}

// wikiShown reports whether tr has a wiki: a song of NetEase's.
func wikiShown(tr *netease.Track) bool {
	return tr != nil && tr.ID > 0 && tr.ProgramID == 0
}

// wikiFor returns the wiki of tr, loading it the first time.
func (a *app) wikiFor(tr *netease.Track) *wikiState {
	ws := &a.wiki
	if ws.track != tr.ID {
		*ws = wikiState{track: tr.ID}
		a.loadWiki()
	}
	return ws
}

// loadWiki reads the wiki of the song Now Playing shows.
func (a *app) loadWiki() {
	ws := &a.wiki
	if ws.loading || ws.wiki != nil || ws.track == 0 {
		return
	}
	id := ws.track
	ws.loading, ws.err = true, ""
	go func() {
		w, err := fetchSongWiki(id)
		a.post(func() {
			if ws.track != id {
				return
			}
			ws.loading = false
			if err != nil {
				ws.err = "百科加载失败"
				return
			}
			ws.wiki = w
		})
	}()
}

// wikiGrid is how many cards go in a row of the wiki pane width wide, and
// how wide each is.
func wikiGrid(width float32) (int, float32) {
	const gap, minCard = 10, 150
	inner := max(240, width-16)
	cols := max(2, min(6, int((inner+gap)/(minCard+gap))))
	return cols, (inner - gap*float32(cols-1)) / float32(cols)
}

// playSimilar plays a song the wiki says is like the one playing, once
// NetEase has said what it is.
func (a *app) playSimilar(s netease.WikiSong) {
	ws := &a.wiki
	if ws.opening != 0 {
		return
	}
	ws.opening = s.ID
	ws.err = ""
	go func() {
		tracks, err := netease.SongDetails([]int64{s.ID})
		a.post(func() {
			ws.opening = 0
			if err != nil || len(tracks) == 0 {
				a.toast = "没能播放「" + s.Name + "」"
				return
			}
			a.play(tracks[:1], 0, "list", 0)
		})
	}()
}

// wikiHeading is the title over a part of the wiki.
func wikiHeading(c *ui.Context, text string) {
	ui.Text(c, text).FontSize(12.5).FontWeight(700).TextColor(white.Alpha(0.5)).Margin(18, 0, 8, 0)
}

// wikiNote says why there is no wiki to show.
func wikiNote(c *ui.Context, text string) {
	ui.Column(c).Grow(1).Center().Gap(14).Children(func() {
		ui.Icon(c, iconInfo).Size(40, 40).TextColor(white.Alpha(0.3))
		ui.Text(c, text).FontSize(17).FontWeight(600).TextColor(white.Alpha(0.45))
	})
}

// wikiMore is a long text, cut to lines until opened.
func wikiMore(c *ui.Context, text string, lines int, open *bool) {
	ui.Column(c).Gap(4).Margin(0, 0, 8, 0).Children(func() {
		t := ui.Text(c, text).FontSize(13.5).LineHeight(1.6).TextColor(white.Alpha(0.8))
		if !*open {
			t.MaxLines(lines)
		}
		if utf8.RuneCountInString(text) > lines*28 {
			label := "展开"
			if *open {
				label = "收起"
			}
			b := ui.ButtonBase(c.Key("more")).FocusRing(false).Label(label).AlignSelf(ui.End)
			b.Children(func() {
				ui.Text(c, label).FontSize(12).FontWeight(600).TextColor(white.Alpha(0.6))
			})
			if b.Clicked() {
				*open = !*open
			}
		}
	})
}

// wikiFact is a label and its values, the values as chips.
func wikiFact(c *ui.Context, label string, values []string) {
	ui.Row(c).Padding(6, 12).Gap(14).AlignItems(ui.Start).Children(func() {
		ui.Text(c, label).FontSize(13).TextColor(white.Alpha(0.5)).Width(64).Shrink(0).Margin(4, 0, 0, 0)
		ui.Row(c).Grow(1).Shrink(1).MinWidth(0).Wrap().Gap(6).Children(func() {
			for _, v := range values {
				ui.Text(c, v).FontSize(13).FontWeight(600).TextColor(white.Alpha(0.88)).
					Padding(3, 10).Radius(999).Background(white.Alpha(0.08))
			}
		})
	})
}

// wikiLine is a line with what qualifies it.
func wikiLine(c *ui.Context, title, detail string) {
	ui.Column(c).Padding(6, 12).Gap(3).Children(func() {
		ui.Text(c, title).FontSize(14).FontWeight(600).TextColor(white.Alpha(0.88))
		if detail != "" {
			ui.Text(c, detail).FontSize(12.5).TextColor(white.Alpha(0.55))
		}
	})
}

// wikiCredit is a row of the credits: a part in making the song, and who
// had it, those with a page as links.
func (a *app) wikiCredit(c *ui.Context, cr netease.WikiCredit, rule bool) {
	row := ui.Row(c).Padding(9, 0).Gap(14).AlignItems(ui.Start)
	if rule {
		row.BorderWidth(1, 0, 0, 0).BorderColor(white.Alpha(0.07))
	}
	row.Children(func() {
		ui.Text(c, cr.Role).FontSize(12.5).LineHeight(1.5).TextColor(white.Alpha(0.5)).Width(76).Shrink(0).SingleLine()
		ui.RichText(c.Key("people")).Grow(1).Shrink(1).MinWidth(0).FontSize(13).LineHeight(1.5).FontWeight(600).TextColor(white.Alpha(0.88)).Children(func() {
			for i, p := range cr.People {
				if i > 0 {
					ui.Text(c.Key(-1-i), "  ·  ").TextColor(white.Alpha(0.35))
				}
				if p.ID > 0 {
					a.link(c.Key(i), p.Name, white.Alpha(0.88), white, route{page: pageArtist, id: p.ID})
				} else {
					ui.Text(c.Key(i), p.Name)
				}
			}
		})
	})
}

// wikiAlbumRow is the album the song is on, which opens its page.
func (a *app) wikiAlbumRow(c *ui.Context, al netease.WikiSong) {
	b := ui.ButtonBase(c.Key("album")).Padding(8, 12).Gap(12).Radius(12).AlignItems(ui.Center).FocusRing(false).Label(al.Name)
	if b.Hovered() {
		b.Background(white.Alpha(0.06))
	}
	b.Children(func() {
		a.cover(c, al.CoverURL, 200, 48, 8)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, al.Name).FontSize(14).FontWeight(600).TextColor(white.Alpha(0.9)).SingleLine()
			ui.Text(c, "专辑").FontSize(12).TextColor(white.Alpha(0.5))
		})
	})
	if b.Clicked() && al.ID > 0 {
		a.open(route{page: pageAlbum, id: al.ID})
	}
}

// wikiArtistRow introduces an artist of the song, and opens their page.
func (a *app) wikiArtistRow(c *ui.Context, ar netease.WikiArtist) {
	ui.Column(c).Gap(4).Children(func() {
		b := ui.ButtonBase(c.Key("artist")).Padding(8, 12).Gap(12).Radius(12).AlignItems(ui.Center).FocusRing(false).Label(ar.Name)
		if b.Hovered() {
			b.Background(white.Alpha(0.06))
		}
		b.Children(func() {
			a.cover(c, ar.AvatarURL, 120, 44, 22)
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, ar.Name).FontSize(14).FontWeight(600).TextColor(white.Alpha(0.9)).SingleLine()
				if len(ar.Roles) > 0 {
					ui.Text(c, strings.Join(ar.Roles, " · ")).FontSize(12).TextColor(white.Alpha(0.5)).SingleLine()
				}
			})
			ui.Icon(c, iconForward).Size(13, 13).TextColor(white.Alpha(0.4))
		})
		if b.Clicked() && ar.ID > 0 {
			a.open(route{page: pageArtist, id: ar.ID})
		}
	})
}

// wikiSongCard is a song the wiki says is like the one playing: a click
// plays it.
func (a *app) wikiSongCard(c *ui.Context, s netease.WikiSong, opening bool, width float32) {
	card := ui.ButtonBase(c).Width(width).Column().Gap(5).Padding(0, 0, 4, 0).FocusRing(false).
		Label("播放 " + s.Name).Tooltip(s.Name + " - " + s.Artist)
	hot := card.Hovered()
	card.Children(func() {
		art := ui.Box(c.Key("art")).Width(width).Height(width)
		art.Children(func() {
			if s.CoverURL != "" {
				a.cover(c, s.CoverURL, int(min(300, width*2)), width, 10)
			} else {
				ui.Column(c).Width(width).Height(width).Radius(10).Background(white.Alpha(0.08)).Center().Children(func() {
					ui.Icon(c, iconNote).Size(width*0.28, width*0.28).TextColor(white.Alpha(0.35))
				})
			}
			if hot || opening {
				ui.Column(c).Absolute().Left(0).Top(0).Width(width).Height(width).Radius(10).Background(ui.RGBA(0, 0, 0, 0.35)).Center().Children(func() {
					if opening {
						ui.Text(c, "正在打开…").FontSize(12).TextColor(white)
					} else {
						ui.Icon(c, iconPlay).Size(24, 24).TextColor(white)
					}
				})
			}
		})
		ui.Text(c, s.Name).FontSize(12.5).FontWeight(600).TextColor(white.Alpha(0.9)).SingleLine()
		ui.Text(c, strings.ReplaceAll(s.Artist, "/", " / ")).FontSize(11.5).TextColor(white.Alpha(0.55)).SingleLine()
	})
	if card.Clicked() {
		a.playSimilar(s)
	}
}

// wikiVersionRow is another version of the song, without a cover: its name
// and who sings it. A click plays it.
func (a *app) wikiVersionRow(c *ui.Context, s netease.WikiSong, opening bool) {
	card := ui.ButtonBase(c.Key(s.ID)).Padding(9, 12).Gap(10).Radius(12).AlignItems(ui.Center).FocusRing(false).Label("播放 " + s.Name)
	bg := white.Alpha(0.06)
	if card.Hovered() {
		bg = white.Alpha(0.11)
	}
	card.Background(bg).Children(func() {
		icon := iconPlay
		if opening {
			icon = iconReload
		}
		ui.Icon(c, icon).Size(14, 14).TextColor(white.Alpha(0.6)).Shrink(0)
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
			ui.Text(c, s.Name).FontSize(13).FontWeight(600).TextColor(white.Alpha(0.9)).SingleLine()
			ui.Text(c, strings.ReplaceAll(s.Artist, "/", " / ")).FontSize(11.5).TextColor(white.Alpha(0.55)).SingleLine()
		})
	})
	if card.Clicked() {
		a.playSimilar(s)
	}
}

// wikiPlaylistCard is a playlist with the song in it, which opens it.
func (a *app) wikiPlaylistCard(c *ui.Context, p netease.WikiPlaylist, width float32) {
	card := ui.ButtonBase(c.Key(p.ID)).Width(width).Column().Gap(5).Padding(0, 0, 4, 0).FocusRing(false).Label("打开歌单 " + p.Name).Tooltip(p.Name)
	hot := card.Hovered()
	card.Children(func() {
		art := a.cover(c, p.CoverURL, int(min(300, width*2)), width, 10)
		if hot {
			art.Opacity(0.85)
		}
		ui.Text(c, p.Name).FontSize(12.5).FontWeight(600).LineHeight(1.35).TextColor(white.Alpha(0.9)).MaxLines(2)
	})
	if card.Clicked() {
		a.open(route{page: pagePlaylist, id: p.ID})
	}
}

// wikiPane is the 百科 of the song Now Playing shows.
func (a *app) wikiPane(c *ui.Context, tr *netease.Track) {
	if !wikiShown(tr) {
		wikiNote(c, "本地歌曲和节目没有百科")
		return
	}
	ws := a.wikiFor(tr)
	w := ws.wiki
	if w == nil {
		if ws.err != "" {
			ui.Column(c).Grow(1).Center().Gap(14).Children(func() {
				ui.Text(c, ws.err).FontSize(15).TextColor(white.Alpha(0.5))
				if pillButton(c.Key("retry"), iconReload, "重试", white.Alpha(0.14), white).Clicked() {
					a.loadWiki()
				}
			})
			return
		}
		ui.Column(c).Grow(1).Padding(4, 8, 0, 0).Gap(10).Children(func() {
			s := npShimmer(c)
			s.text(c, 13, 1.3).Width(72).Margin(18, 12, 6, 12)
			for i := 0; i < 5; i++ {
				s.text(c, 14, 1.4).Width(float32(220+40*(i%3))).Margin(0, 12, 0, 12)
			}
		})
		return
	}
	if w.Empty() {
		wikiNote(c, "这首歌还没有百科")
		return
	}
	cols, cardW := wikiGrid(a.npPaneW)
	scroll := ui.Scroll(c.Key("wiki")).Grow(1).TrackScroll(&ws.scroll).Padding(4, 16, 32, 0)
	scroll.Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			if len(w.Memory) > 0 {
				wikiHeading(c, "回忆坐标")
				// Every card takes the same width and height: as many lines
				// as the longest of them needs, none cut short.
				lines := 1
				for _, l := range w.Memory {
					if n := len([]rune(l.Detail)); n > 0 {
						lines = max(lines, (n+7)/8)
					}
				}
				cardH := float32(42 + lines*18)
				ui.Row(c).Wrap().Gap(8).Children(func() {
					for i, l := range w.Memory {
						ui.Column(c.Key(i)).Width(150).Height(cardH).Padding(10, 12).Gap(3).Radius(12).Background(white.Alpha(0.07)).Children(func() {
							ui.Text(c, l.Title).FontSize(12).TextColor(white.Alpha(0.55)).SingleLine()
							ui.Text(c, l.Detail).FontSize(13.5).FontWeight(600).LineHeight(1.35).TextColor(white.Alpha(0.88))
						})
					}
				})
			}
			if len(w.Facts) > 0 || w.Album != nil || len(w.Shows) > 0 || w.Sheets > 0 {
				wikiHeading(c, "歌曲详情")
				if w.Album != nil {
					a.wikiAlbumRow(c, *w.Album)
				}
				for _, f := range w.Facts {
					wikiFact(c, f.Label, f.Values)
				}
				if len(w.Shows) > 0 {
					wikiFact(c, "影视节目", w.Shows)
				}
				if w.Sheets > 0 {
					wikiFact(c, "乐谱", []string{fmt.Sprintf("%d 份", w.Sheets)})
				}
			}
			if w.Intro != "" || len(w.Credits) > 0 {
				wikiHeading(c, "创作信息")
				if w.Intro != "" {
					wikiMore(c, w.Intro, 4, &ws.introOpen)
				}
				if len(w.Credits) > 0 {
					ui.Column(c.Key("credits")).Margin(0, 0, 8, 0).Padding(4, 14).Radius(12).Background(white.Alpha(0.05)).Children(func() {
						for i, cr := range w.Credits {
							a.wikiCredit(c.Key(i), cr, i > 0)
						}
					})
				}
			}
			if len(w.Awards) > 0 || len(w.AlbumAwards) > 0 {
				wikiHeading(c, "获奖成就")
				for i, l := range w.Awards {
					wikiLine(c.Key(i), l.Title, l.Detail)
				}
				for i, l := range w.AlbumAwards {
					wikiLine(c.Key(100+i), l.Title, "专辑 · "+l.Detail)
				}
			}
			if w.Review != nil {
				wikiHeading(c, "乐评")
				ui.Column(c).Padding(12).Margin(0, 0, 8, 0).Gap(8).Radius(12).Background(white.Alpha(0.06)).Children(func() {
					ui.Text(c, w.Review.Text).FontSize(13.5).LineHeight(1.6).TextColor(white.Alpha(0.86))
					if w.Review.By != "" {
						ui.Text(c, "—— "+w.Review.By).FontSize(12).TextColor(white.Alpha(0.5)).AlignSelf(ui.End)
					}
				})
			}
			if len(w.Artists) > 0 {
				wikiHeading(c, "关于艺人")
				for _, ar := range w.Artists {
					a.wikiArtistRow(c, ar)
				}
			}
			if len(w.Similar) > 0 {
				wikiHeading(c, "相似歌曲")
				ui.Grid(c).Columns(cols).GapX(10).GapY(14).Children(func() {
					for i := range w.Similar {
						a.wikiSongCard(c.Key(w.Similar[i].ID), w.Similar[i], ws.opening == w.Similar[i].ID, cardW)
					}
				})
			}
			if len(w.Versions) > 0 {
				wikiHeading(c, "更多版本")
				ui.Column(c).Gap(6).Children(func() {
					for i := range w.Versions {
						a.wikiVersionRow(c, w.Versions[i], ws.opening == w.Versions[i].ID)
					}
				})
			}
			if len(w.Playlists) > 0 {
				wikiHeading(c, "相关歌单")
				ui.Grid(c).Columns(cols).GapX(10).GapY(14).Children(func() {
					for i := range w.Playlists {
						a.wikiPlaylistCard(c, w.Playlists[i], cardW)
					}
				})
			}
		})
	})
}
