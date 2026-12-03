package app

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
)

// settings are the listener's choices, kept in settings.json in the user
// data directory.
type settings struct {
	// Notch shows the quick player around the notch: the listener turns
	// it on.
	Notch bool `json:"notch"`
	// NotchActivity shows the cover and the music's levels beside the
	// notch while music plays, which hides the menu bar there.
	NotchActivity bool `json:"notchActivity"`
	// NotchVirtual keeps a notch of the app's own showing at the top of a
	// display without one; else it shows only while the pointer asks.
	NotchVirtual bool `json:"notchVirtual"`
	// NotchGreeted says the notch showed itself, once, as the first song
	// played (greet).
	NotchGreeted bool `json:"notchGreeted"`
	// Quality is the level of the streams: standard, higher, exhigh,
	// lossless or hires.
	Quality string `json:"quality"`
	// Appearance is light, dark, or system to follow the system.
	Appearance string `json:"appearance"`
	// Font is the family the interface is set in: empty for the default,
	// or fontSweiSpring for the app's own (fonts.go).
	Font string `json:"font,omitempty"`
	// LyricFont is the font of the lyrics: empty follows the interface's.
	LyricFont string `json:"lyricFont,omitempty"`
	// Smoke makes the progress bars comets trailing smoke as music plays,
	// for a few percent of a core: the listener turns it on.
	Smoke bool `json:"smoke"`
	// LyricScale is how large the lyrics are, against their usual size.
	LyricScale float64 `json:"lyricScale,omitempty"`
	// LyricUnder is what the lyrics show under their original lines: the
	// translation (0), the romanization (1), or nothing (2).
	LyricUnder int `json:"lyricUnder,omitempty"`
	// LyricPerspective lays the lyrics on an arc in Now Playing, the line
	// sung centered, the others along it above and below.
	LyricPerspective bool `json:"lyricPerspective,omitempty"`
	// LyricTilt is how strongly that arc bends, 0 to 1; 0.5 as designed.
	LyricTilt float64 `json:"lyricTilt"`
	// LyricBounce is how far the scroll to a line overshoots, 0 to 1.
	LyricBounce float64 `json:"lyricBounce"`
	// LyricBlur blurs the lines other than the one sung, the more the
	// farther they are, as the perspective lyrics always did.
	LyricBlur bool `json:"lyricBlur"`
	// LyricBlurLevel is how strongly those lines blur, 0 to 1; 0.5 as
	// designed. Zero is meaningful.
	LyricBlurLevel float64 `json:"lyricBlurLevel"`
	// LyricGlow lights the line sung, a soft aura around what has been
	// sung, as iOS's lyrics have it.
	LyricGlow bool `json:"lyricGlow"`
	// LyricGlowLevel is how strongly it glows, 0 to 1; 0.5 as designed.
	LyricGlowLevel float64 `json:"lyricGlowLevel"`
	// MoreWords looks for word-timed lyrics elsewhere where NetEase has
	// only line-timed ones.
	MoreWords bool `json:"moreWords"`
	// LyricsStage shows lyrics on the stage, Folia's style, in Now
	// Playing, rather than scrolling.
	LyricsStage bool `json:"lyricsStage"`
	// StageStyle is how the stage sets its lyrics (stageStyles): empty for
	// Folia's classic, or the id of another of its visualizers.
	StageStyle string `json:"stageStyle,omitempty"`
	// StageSparks throws sparks off each word on the stage as it is sung,
	// whatever its style.
	StageSparks bool `json:"stageSparks,omitempty"`
	// SideOrder is the order of the sidebar's items, by id; and SideHidden
	// the items it doesn't show, 为你推荐 always among them.
	SideOrder  []string `json:"sideOrder,omitempty"`
	SideHidden []string `json:"sideHidden,omitempty"`
	// PlaylistOrder is the listener's own playlists as last listened to, by
	// NetEase's id, the liked songs first whatever it says; SavedOrder and
	// AlbumOrder do the same for the saved playlists and albums.
	PlaylistOrder []int64 `json:"playlistOrder,omitempty"`
	SavedOrder    []int64 `json:"savedOrder,omitempty"`
	AlbumOrder    []int64 `json:"albumOrder,omitempty"`
	// SideExpandAll shows every playlist and album in the sidebar, rather
	// than the first few with a fold.
	SideExpandAll bool `json:"sideExpandAll"`
	// OtherCacheMB is how many megabytes the caches besides the songs may
	// take, 1 GB at most.
	OtherCacheMB int `json:"otherCacheMB,omitempty"`
	// Volume is where the volume was left, from 0 to 1.
	Volume float64 `json:"volume"`
	// VolumeStep is how much a notch of the mouse wheel moves the volume,
	// in percent: 10 for the settings kept before it could be chosen.
	VolumeStep int `json:"volumeStep,omitempty"`
	// Normalize evens out the loudness of tracks, by what NetEase
	// measured of each.
	Normalize bool `json:"normalize"`
	// HotComments shows a song's hot comments in its quiet parts, in
	// place of the lyrics (quietComment): the listener turns it on.
	HotComments bool `json:"hotComments"`
	// Fog fills Now Playing's backdrop with fog of the cover's color,
	// rising and swelling with the bass: an experiment the listener turns
	// on.
	Fog bool `json:"fog"`
	// Scrobble reports each song the listener hears to NetEase, so that it
	// counts in their record of what they play (听歌排行): an experiment the
	// listener turns on.
	Scrobble bool `json:"scrobble,omitempty"`
	// MultiInstance lets another copy of the app run, with its own window
	// and player, rather than bringing the running one forward: an
	// experiment the listener turns on. Off, a second launch shows the
	// window of the first.
	MultiInstance bool `json:"multiInstance,omitempty"`
	// ThumbBar is the buttons under the taskbar's preview (Windows):
	// thumbBarHidden for none, thumbBarMinimal for the transport's three,
	// or thumbBarFull for all five.
	ThumbBar string `json:"thumbBar,omitempty"`
	// Cover is how covers show: empty for the plain artwork, or "vinyl"
	// for a record with a tonearm.
	Cover string `json:"cover,omitempty"`
	// VinylHiss, VinylRumble, VinylCrackle and VinylHum are the ratios of
	// the record's surface noise layers, 1 the factory balance; and
	// VinylCrackleProb how often the crackle's grains fall, 1 factory.
	VinylHiss        float64 `json:"vinylHiss,omitempty"`
	VinylRumble      float64 `json:"vinylRumble,omitempty"`
	VinylCrackle     float64 `json:"vinylCrackle,omitempty"`
	VinylHum         float64 `json:"vinylHum,omitempty"`
	VinylCrackleProb float64 `json:"vinylCrackleProb"`
	// VinylOn mixes the record's surface noise under the music: off by
	// default, turned on as the cover takes the record's form, and off
	// again by the listener any time.
	VinylOn bool `json:"vinylOn,omitempty"`
	// EffectsEnabled runs the audio effect chain: an experiment the
	// listener turns on.
	EffectsEnabled bool `json:"effectsEnabled,omitempty"`
	// Effects are the chain's ten bands and the effects after them.
	Effects effectSettings `json:"effects,omitempty"`
	// EffectSlots are the two custom curves the effects window keeps.
	EffectSlots []effectSettings `json:"effectSlots,omitempty"`
	// AppIcon is where the app's icon shows on macOS (appIcons); elsewhere
	// it is always in the notification area.
	AppIcon string `json:"appIcon"`
	// CacheMB is how many megabytes the songs kept on disk may take; 0
	// keeps none.
	CacheMB int `json:"cacheMB"`
	// CacheDir is where the songs are kept, instead of under the app's
	// cache directory; empty keeps them there.
	CacheDir string `json:"cacheDir,omitempty"`
	// ListStyle is how songs are listed: the app's own, tinted row by row,
	// or shorter rows without covers.
	ListStyle string `json:"listStyle,omitempty"`
	// SearchHistory keeps submitted keywords, most recent first.
	SearchHistory []string `json:"searchHistory,omitempty"`

	path string // where they were loaded from, and are saved to
}

// How the app lists songs, as settings.ListStyle has it.
const (
	// listPlain lists them one after another, on the page's background.
	listPlain = ""
	// listZebra tints every other row.
	listZebra = "zebra"
	// listCompact tints them as listZebra does, in rows short enough for
	// more songs to a screen, without the covers.
	listCompact = "compact"
)

func defaultSettings() settings {
	return settings{NotchActivity: true, Quality: "exhigh", Appearance: "system", ThumbBar: thumbBarMinimal, Volume: 0.8, VolumeStep: 10, LyricScale: 1, LyricTilt: 0.5, LyricBounce: 0.5, LyricBlur: true, LyricBlurLevel: 0.5, LyricGlow: true, LyricGlowLevel: 0.5, MoreWords: true, Normalize: true, AppIcon: "dock-and-menubar", CacheMB: 2048, OtherCacheMB: 200, Effects: neutralEffectSettings(),
		VinylHiss: 0.10, VinylRumble: 0.35, VinylCrackle: 1, VinylHum: 1, VinylCrackleProb: 0.15}
}

func settingsPath() (string, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "settings.json"), nil
}

// oldName is what the app was called before it took its bundle's name, and
// kept its data under.
const oldName = "网易云音乐"

// moveOldData moves the user data and the song cache kept under oldName to
// the directories of the app's name, unless those hold something already:
// the login, settings and where playback was left go on. It must run before
// anything reads them.
func moveOldData() {
	for _, name := range []mygo.PathName{mygo.PathUserData, mygo.PathCache} {
		dir, err := mygo.App.Path(name)
		if err != nil {
			continue
		}
		moveDir(filepath.Join(filepath.Dir(dir), oldName), dir)
	}
}

// moveDir moves the directory old to dir when dir is empty, as Path made
// it, and old exists.
func moveDir(old, dir string) {
	if old == dir {
		return
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		return
	}
	if _, err := os.Stat(old); err != nil {
		return
	}
	if os.Remove(dir) == nil {
		if err := os.Rename(old, dir); err != nil {
			os.MkdirAll(dir, 0o700)
		}
	}
}

// loadSettings reads the settings, or returns the defaults.
func loadSettings() settings {
	s := defaultSettings()
	if path, err := settingsPath(); err == nil {
		if b, err := os.ReadFile(path); err == nil {
			json.Unmarshal(b, &s)
		}
		s.path = path
	}
	s.VinylHiss = clampFloat(s.VinylHiss, 0, 1.5)
	s.VinylRumble = clampFloat(s.VinylRumble, 0, 1.5)
	s.VinylCrackle = clampFloat(s.VinylCrackle, 0, 1.5)
	s.VinylHum = clampFloat(s.VinylHum, 0, 1.5)
	s.VinylCrackleProb = clampFloat(s.VinylCrackleProb, 0, 1)
	s.Effects = s.Effects.normalized()
	switch s.ThumbBar {
	case thumbBarHidden, thumbBarMinimal, thumbBarFull:
	default:
		s.ThumbBar = thumbBarMinimal
	}
	for i := range s.EffectSlots {
		if s.EffectSlots[i] != (effectSettings{}) {
			s.EffectSlots[i] = s.EffectSlots[i].normalized()
		}
	}
	return s
}

// save keeps the settings where they were loaded from; defaults that were
// never loaded, as in tests, are not saved.
func (s settings) save() error {
	path := s.path
	if path == "" {
		return nil
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o600)
}

// applyAppearance makes the windows light, dark, or follow the system.
func (s settings) applyAppearance() {
	switch s.Appearance {
	case "light":
		mygo.Theme.SetSource(mygo.ThemeLight)
	case "dark":
		mygo.Theme.SetSource(mygo.ThemeDark)
	default:
		mygo.Theme.SetSource(mygo.ThemeSystem)
	}
}

// qualityLevel is the stream level NetEase names a quality by.
var qualityLevels = []struct{ level, label string }{
	{"standard", "标准（128k）"},
	{"higher", "较高（192k）"},
	{"exhigh", "极高（320k）"},
	{"lossless", "无损（FLAC）"},
	{"hires", "Hi-Res"},
}

// cacheLimits are the sizes the song cache may take, in megabytes.
var cacheLimits = []struct {
	mb    int
	label string
}{
	{0, "关闭"},
	{1024, "1 GB"},
	{2048, "2 GB"},
	{5120, "5 GB"},
	{10240, "10 GB"},
}
