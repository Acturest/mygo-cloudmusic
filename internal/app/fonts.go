package app

import (
	_ "embed"
	"runtime"
	"sync"

	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/ui"
)

// The app's own font, which the listener may set in the settings: 獅尾四季春
// 加糖SC (Swei Spring Sugar CJK SC), a serif after Noto Serif CJK, under the
// SIL Open Font License (fonts/OFL.txt). The file here is a subset of it
// made for this app — the characters of GB 2312 and JIS X 0208, kana, Latin
// and punctuation, without hinting, a quarter of its size (fonts/README.md).
// Whatever it lacks falls back to the system's fonts.
//
//go:embed fonts/SweiSpringSugarCJKsc-Regular.ttf
var sweiSpring []byte

// fontSweiSpring is the settings' name for that font, and fontDefault
// the default one, where the lyrics' font is set apart from the interface's.
const (
	fontSweiSpring = "swei-spring"
	fontDefault    = "default"
)

// appLanguage is the language the app is written in. Text is in it, and
// Windows picks the fonts for Han characters by it: in English, as MyGo
// takes an app without catalogs to be, they came from Japanese fonts, which
// lack many simplified characters.
const appLanguage = "zh-Hans"

// sweiSpringFamily is the family the font is registered under.
const sweiSpringFamily = "Swei Spring Sugar CJK SC"

var (
	registerSweiOnce sync.Once
	registerSweiErr  error
)

// defaultFontFamily is the family of the default font. Elsewhere the
// system's reads Chinese well; on Windows Segoe UI has no Han characters.
// Noto Sans SC has Medium and Black as well, where Microsoft YaHei has
// Light, Regular and Bold alone.
func defaultFontFamily() string {
	if runtime.GOOS == "windows" {
		return "Noto Sans SC, Microsoft YaHei UI"
	}
	return ""
}

// lyricFontFamily is the family the lyrics are set in: their own font, or
// the interface's while they follow it.
func (a *app) lyricFontFamily() string {
	id := a.settings.LyricFont
	if id == "" {
		id = a.settings.Font
	}
	return themeFont(id)
}

// themeFont is the family text is set in: the default font's, or the app's
// own, registered the first time it is asked for.
func themeFont(s string) string {
	if s != fontSweiSpring {
		return defaultFontFamily()
	}
	registerSweiOnce.Do(func() { registerSweiErr = ui.RegisterFont(sweiSpring, sweiSpringFamily) })
	if registerSweiErr != nil {
		return ""
	}
	return sweiSpringFamily
}
