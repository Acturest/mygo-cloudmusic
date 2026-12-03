package app

import (
	"runtime"
	"runtime/debug"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
)

type pageKind int

const (
	pageHome pageKind = iota
	pageDaily
	pageCharts
	pagePlaylist
	pageSearch
	pageFM
	pageArtist
	pageAlbum
	pageUser
	pageRecord
	pagePodcast
	pagePodcasts
	pageCloud
	pageHistoryDaily
	pageRecent
	pageWeek
)

type route struct {
	page pageKind
	// id is the playlist, artist, album, user or podcast the page shows.
	id int64
	// query and kind are what a search page searched for.
	query string
	kind  netease.SearchType
}

// app is the state both windows show. Everything in it is read and changed
// on the main thread: by the views, and by goroutines through post.
type app struct {
	win   *mygo.Window
	notch *notch
	tray  *mygo.Tray // the icon in the menu bar or notification area, while it shows
	// instance listens for a later launch of the app, which asks this one
	// to show its window rather than opening another player: nil while
	// the app allows more than one.
	instance *instanceServer
	// lite is light mode: the window away, only the icon showing.
	lite bool
	// liteRepeat is the repeat mode light mode found, to go back to when
	// the window comes back.
	liteRepeat player.RepeatMode
	art        *artCache
	pl         *player.Player
	pal        palette
	// thumb is the taskbar's thumbnail toolbar (Windows), with what it
	// showed last.
	thumb thumbBar

	route   route
	history []route
	// recent is the songs played on this computer, as 最近播放 lists them.
	recent  recentState
	forward []route // the pages gone back from, the last first to go to
	// The pages whose loads are kept, the last shown last: the pages
	// before it go once more than pagesKept of them are kept.
	pagesUsed []route

	profile     *netease.Profile
	mine, saved []netease.Playlist // the listener's playlists: made, and saved
	myAlbums    albumsState        // the albums the listener saved
	// albumsCollapsed is whether the sidebar's saved albums are folded;
	// albumsExpanded, whether they all show rather than the first eight.
	albumsCollapsed bool
	albumsExpanded  bool
	cloud           cloudState         // the listener's music cloud drive
	savingPl        map[int64]bool     // the playlists whose saving or its end is on its way
	recPlaylists    []netease.Playlist // the day's playlists picked for the listener
	login           loginState
	accountOpen     bool           // the dropdown of the account row shows
	styleOpen       bool           // the dropdown of the stage's styles shows
	naming          nameDialog     // the name of a playlist asked for
	deleting        deleteDialog   // whether to delete a playlist, asked
	liked           map[int64]bool // the songs the listener likes
	toast           string         // a message to show once
	picked          pickedUp       // the song a login picked up, waiting to play
	scrobbles       *scrobbleLog   // the play logs queued or on their way
	scrobbleSkip    int64          // the track whose whole play is left unreported

	// The episodes the listener likes, and doesn't, as far as NetEase has
	// answered, and those asked about: see ui_like.go.
	likedPrograms, askedPrograms map[int64]bool

	daily       []netease.Track
	hist        historyDaily // the past days of the daily recommendations
	dailySpin   spinState    // the record on the daily card
	dailyBars   barState     // the bars on its play button
	featured    []netease.Playlist
	charts      []netease.Playlist
	homeErr     string
	homeLoading bool
	homeAt      time.Time // when what the home page shows was asked for

	playlists map[int64]*netease.Playlist
	loadingPl map[int64]bool
	plErr     map[int64]string
	artists   map[int64]*artistData
	artistTab int // what an artist's page lists: artistHot, artistLatest, artistAlbums or artistEvents
	albums    map[int64]*albumData
	users     map[int64]*userData
	weekTab   int // the week 听歌周报 shows: 0 for this one
	// weekMode is 听歌周报's page: this week, the weeks before, or all of it.
	acct     acctRecord // the listener's NetEase play record, for 听歌周报
	weekMode int
	weekSeen int           // the mode the page last showed, to start it at the top
	weekList weekListState // the search over the songs heard in a week
	wiki     wikiState     // the 百科 of the song playing
	npPaneW  float32       // how wide Now Playing's pane is, laid out last
	// mineView is how the listener's own page is searched, narrowed,
	// folded and sorted, kept while the page is away.
	mineView   mineView
	records    map[int64]*recordData
	podcasts   map[int64]*podcastData
	podcastTab *podcastTab // the podcasts tab's lists
	trackList  ui.ListState
	// plView is how a playlist's songs are searched and sorted, and
	// filterBox the search among them.
	plView    plView
	filterBox ui.Handle
	// Where the page and the sidebar are scrolled, kept while Now Playing
	// covers them, unbuilt.
	pageScroll ui.ScrollState
	navScroll  ui.ScrollState
	scrolled   route // the page trackList and pageScroll are of

	mineCollapsed, savedCollapsed bool
	// The sidebar lists show all their playlists or albums while these are
	// set; else the first eight, with a fold under them.
	mineExpanded, savedExpanded bool

	query       string
	searchBox   ui.Handle
	searches    map[route]*searchData // the results of each search, by its page
	searched    route                 // the search last shown, which the sidebar goes back to
	suggestions suggestState          // what the search field's query may be after

	nowPlaying  bool
	npOpen      bool      // Now Playing as it last showed: open or not
	npChangedAt time.Time // when it last opened or closed
	npPane      int       // paneLyrics, paneQueue, paneStage, paneComments or paneProgram
	npPaneTop   float32   // how far the cover beside the pane starts below its top
	lyricScroll ui.ScrollState
	lyricGlide  lyricGlide
	lyricAt     int
	lyricTrack  int64
	queueList   ui.ListState
	queueAt     int // the row of the queue pane last scrolled to, -1 while it is hidden
	comments    commentState
	tabCount    rollState // the count on the comments' tab, as it rolls

	fmMode        int    // the FM mode chosen, in fmModes
	radioStarting string // the radio asked for its first songs, or ""

	scrub      float64
	scrubbing  bool
	volume     float64
	volumeOpen bool // the volume popover of the player bar shows
	mutedFrom  float64

	ring ringState // 回环's turn, sound and measured lines

	rowBars barState
	// underTop and underBottom say whether the page has content under its
	// bars, which show their scroll edges then.
	underTop, underBottom bool
	barScrub              scrubState
	npScrub               scrubState
	backdropCache         backdropCache // the backdrop of Now Playing, as last painted
	npArt                 *artwork      // the cover whose colors Now Playing shows
	npCoverState          coverState    // the cover of Now Playing, as it is tilted and flicked
	vinyl                 vinylState    // the record cover's turn and tonearm
	wallState             wallState     // the wall of the queue's covers, as it is dragged
	quiet                 quietState    // the quiet parts of the song playing, for its hot comments
	sig                   playerSig
	quitting              bool

	settings    settings
	settingsWin *mygo.Window
	settingsTab int // the page of the settings window chosen
	// settingsSearch narrows the settings window's pages to those it matches.
	settingsSearch    string
	settingsSearchBox ui.Handle
	effectsWin        *mygo.Window
	vinylWin          *mygo.Window
	// effectsHPos and effectsLPos are the cutoff sliders' log positions
	// while the effects window is open.
	effectsHPos, effectsLPos float64
	cacheUsed                int64 // the bytes the song cache takes, -1 until measured
	otherCacheUsed           int64 // the bytes the other caches take, -1 until measured

	restored     bool      // playback picked up where it was left
	savedSession string    // the session as last kept
	sessionDue   bool      // a save of the session is due
	releasedAt   time.Time // when the heap last went back to Windows
}

// post runs fn on the main thread and redraws both windows. Without a
// window, as in tests, it drops fn.
func (a *app) post(fn func()) {
	if a.win == nil {
		return
	}
	a.win.Update(func() {
		fn()
		a.redraw()
	})
}

func (a *app) redraw() {
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.notch != nil && a.notch.win != nil {
		a.notch.win.Invalidate()
	}
}

// shotHook, when set, drives the app to check its design.
var shotHook func(a *app)

func (a *app) showMain() {
	if a.win != nil {
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Show()
		a.win.Focus()
		// From the menu bar alone the app may be inactive.
		mygo.App.Focus()
	}
}

// Run runs the app until it quits.
func Run() error {
	debug.SetMemoryLimit(heapLimit)
	debug.SetGCPercent(gcPercent)
	a := &app{
		playlists:      map[int64]*netease.Playlist{},
		loadingPl:      map[int64]bool{},
		plErr:          map[int64]string{},
		artists:        map[int64]*artistData{},
		albums:         map[int64]*albumData{},
		users:          map[int64]*userData{},
		records:        map[int64]*recordData{},
		podcasts:       map[int64]*podcastData{},
		podcastTab:     &podcastTab{},
		searches:       map[route]*searchData{},
		lyricAt:        -1,
		queueAt:        -1,
		cacheUsed:      -1,
		otherCacheUsed: -1,
	}
	moveOldData()
	a.settings = loadSettings()
	// What Windows picks for Han characters follows the language the app
	// is written in: without this it takes English and Japanese glyphs.
	mygo.App.SetLanguages(appLanguage)
	if !a.settings.MultiInstance {
		// One instance: a later launch asks this one to show its window
		// and exits, rather than opening another player over it. The
		// window comes back from behind a closed one or light mode alike.
		srv, running := serveInstances(mygo.App.Name(), func() {
			mygo.RunOnMain(func() { a.showWindow() })
		})
		if running {
			return nil
		}
		a.instance = srv
	}
	mygo.App.WhenReady(func() {
		a.settings = loadSettings()
		a.useMoreWords()
		a.settings.applyAppearance()
		a.npPane = a.lyricsPaneChosen()
		// Before the window: on Windows it lays out its content as it is
		// made, and the view asks the player what plays.
		a.art = newArtCache(a.post)
		a.applyOtherCache()
		a.pl = player.New(a.post)
		a.pl.Quality = func() string { return a.settings.Quality }
		a.pl.Normalize = func() bool { return a.settings.Normalize }
		a.pl.Cache = newSongCache(a.songCacheDir(), a.settings.CacheMB)
		a.pl.Changed = func() {
			a.keepSession()
		}
		a.pl.Played = func(t netease.Track, played time.Duration) {
			a.remember(t, played)
			a.reportPlay(t, played)
		}
		a.pl.Started = a.reportStart
		a.volume = a.settings.Volume
		a.pl.SetVolume(a.volume)
		a.applyEffects()
		a.applyVinylMix()
		a.win = mygo.NewWindow(mygo.WindowOptions{
			Title:         mygo.App.Name(),
			Width:         1180,
			Height:        780,
			MinWidth:      880,
			MinHeight:     580,
			StateKey:      "main",
			TitleBarStyle: mygo.TitleBarHidden,
			// As tall as the edge over a page (Linux, Windows).
			TitleBarHeight: buttonsHeight,
			// Inset from the corner, within the sidebar, as macOS 26's
			// apps with a sidebar place them.
			TrafficLightPosition: &mygo.Point{X: 20, Y: 20},
			Vibrancy:             mygo.VibrancySidebar,
			BackgroundColor:      "light-dark(#ffffff, #141416)",
			Content:              ui.View(a.view),
		})
		a.setMenu()
		a.boot()
		// The notch player is macOS's, over its menu bar: elsewhere it would
		// hang at the top of the screen as a black box.
		if runtime.GOOS == "darwin" {
			a.notch = newNotch(a)
		}
		// From the menu bar alone, the Dock icon shows while the window
		// does.
		a.syncDock()
		a.win.OnShow(a.syncDock)
		// Shown again, the taskbar's button is back: so is its toolbar.
		a.win.OnShow(func() {
			a.thumb.set = false
			a.thumb.tries = 0
			a.syncThumbBar()
		})
		a.win.OnHide(a.syncDock)
		// Shown or switched to the morning after, it shows the new day's.
		a.win.OnFocus(a.freshenHome)
		a.applyTray()
		if shotHook != nil {
			shotHook(a)
		}
		// Closing the window hides it: music plays on, and the Dock icon
		// or the tray's brings it back. A Linux desktop without a tray
		// has neither, so there closing it quits.
		a.win.OnClose(func(e *mygo.CloseEvent) {
			if a.quitting {
				return
			}
			e.PreventDefault()
			if runtime.GOOS == "darwin" || a.tray != nil {
				a.win.Hide()
			} else {
				mygo.App.Quit()
			}
		})
	})
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitting = true
		// Light mode's list repeat is not the listener's own: theirs is
		// what the next launch plays with.
		if a.lite {
			a.pl.SetRepeat(a.liteRepeat)
		}
		a.settings.Volume = a.volume
		a.settings.save()
		a.saveSession()
	})
	// Windows leaves an icon in the notification area after its app until
	// the pointer passes over it.
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		if a.tray != nil {
			a.tray.Destroy()
		}
		if a.instance != nil {
			a.instance.ln.Close()
		}
	})
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(bool) { a.showWindow() })
	return mygo.App.Run()
}
