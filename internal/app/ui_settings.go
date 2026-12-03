package app

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// openSettings shows the settings window, opening it the first time.
func (a *app) openSettings() {
	if a.settingsWin != nil {
		a.settingsWin.Show()
		a.settingsWin.Focus()
		a.measureCache()
		a.measureOtherCache()
		return
	}
	a.measureCache()
	a.measureOtherCache()
	a.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:           "设置",
		Width:           780,
		Height:          720,
		MinWidth:        620,
		MinHeight:       480,
		StateKey:        "settings",
		DisableMaximize: true,
		DisableMinimize: true,
		// The app's menu has nothing for this window: on Linux and
		// Windows it stays out of sight until Alt shows it.
		AutoHideMenuBar: true,
		BackgroundColor: "light-dark(#f4f4f6, #1c1c1f)",
		Content:         ui.View(a.settingsView),
	})
	a.settingsWin.OnClosed(func() {
		a.settingsWin = nil
		a.syncDock()
	})
	a.syncDock()
}

// changed applies the settings everywhere and keeps them.
func (a *app) changed() {
	a.settings.save()
	a.useMoreWords()
	a.applyOtherCache()
	if a.win != nil {
		a.settings.applyAppearance()
	}
	if a.notch != nil {
		a.notch.setEnabled(a.settings.Notch)
	}
	a.applyEffects()
	a.applyVinylMix()
	if a.effectsWin != nil {
		a.effectsWin.Invalidate()
	}
	a.redraw()
}

// settingsPage is a page of the settings window: its name in the sidebar
// and what it shows.
type settingsPage struct {
	label string
	icon  *ui.SVG // shown before its name in the sidebar
	hint  string  // what the page holds, for the sidebar's search
	group int     // pages of one group stand together, a gap apart from the rest
	draw  func(c *ui.Context, p palette)
}

// settingsPages are the pages the settings window lists, the pages only a
// platform has among them.
func (a *app) settingsPages() []settingsPage {
	pages := []settingsPage{
		{"账号", iconUser, "登录 二维码 登出 网易云", 0, a.settingsAccount},
		{"播放", iconPlay, "音质 音量 滚轮 音量均衡 特效器", 1, a.settingsPlayback},
		{"歌词", iconLyrics, "原文下 意译 音译 排版 透视 倾斜 回弹 模糊 微光 逐字 字号 其他来源", 1, a.settingsLyrics},
		{"外观", iconTheme, "配色 深浅色 列表 封面 黑胶 字体 特效 烟雾", 2, a.settingsAppearance},
		{"侧栏", iconSidebar, "显示 隐藏 排序 全部展开 项目 歌单 专辑", 2, a.settingsSidebar},
		{"缓存", iconCache, "位置 歌曲 缓存 上限 清理 其它缓存", 3, a.settingsCache},
		{"通用", iconSliders, "多开 更新 听歌打卡 任务栏 预览 控件", 3, a.settingsGeneral},
	}
	if a.notch != nil {
		pages = append(pages, settingsPage{"刘海播放器", iconHeadset, "刘海 显示 播放器", 4, a.settingsNotch})
	}
	return pages
}

// settingsGroup is a titled card of rows, one setting each.
func (a *app) settingsGroup(c *ui.Context, p palette, title string, rows func()) {
	if title != "" {
		ui.Text(c, title).FontSize(12.5).FontWeight(600).TextColor(p.muted).Margin(14, 6, 4, 6)
	}
	ui.Column(c).Radius(12).Background(p.bg).Border(1, p.hairline).Dividers(1, p.hairline).Children(rows)
}

// settingsTitle is the page's name at the top of its content, with what the
// page is about.
func (a *app) settingsTitle(c *ui.Context, p palette, title, desc string) {
	ui.Column(c).Gap(4).Margin(0, 0, 12, 0).Children(func() {
		ui.Text(c, title).FontSize(24).FontWeight(700).LetterSpacing(-0.4)
		if desc != "" {
			ui.Text(c, desc).FontSize(12.5).TextColor(p.muted)
		}
	})
}

// settingsRow is a setting: what it is and what it does, and its control.
func (a *app) settingsRow(c *ui.Context, p palette, label, desc string, control func()) {
	ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).MinHeight(48).Children(func() {
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).FontWeight(500)
			if desc != "" {
				ui.Text(c, desc).FontSize(12).TextColor(p.muted).LineHeight(1.4)
			}
		})
		control()
	})
}

// settingsPageMatches reports whether q, as typed in the sidebar's
// search, leaves pg: its name or what it holds mentions it.
func settingsPageMatches(pg settingsPage, q string) bool {
	q = strings.ToLower(strings.TrimSpace(q))
	return q == "" || strings.Contains(strings.ToLower(pg.label+" "+pg.hint), q)
}

// settingsSearchField is the search atop the settings window's sidebar: it
// narrows the pages to those it matches, and Enter opens the first of them.
func (a *app) settingsSearchField(c *ui.Context, p palette) {
	field := ui.Row(c).Height(30).PaddingX(9).Gap(6).Radius(8).AlignItems(ui.Center).Margin(0, 0, 8, 0)
	if c.Focused(a.settingsSearchBox) {
		field.Background(p.sidebar).Border(1, p.accent.Alpha(0.6))
	} else {
		field.Background(p.hover).Border(1, p.hairline)
	}
	field.Children(func() {
		ui.Icon(c, iconSearch).Size(13, 13).TextColor(p.muted)
		in := ui.TextInputBase(c.Key("settings-filter"), &a.settingsSearch).Bind(&a.settingsSearchBox).
			Grow(1).MinWidth(0).Placeholder("搜索设置").FontSize(12.5).Label("搜索设置")
		if a.settingsSearch != "" && iconButton(c.Key("settings-clear"), iconX, 11, p.muted, "清除搜索").Size(18, 18).Clicked() {
			a.settingsSearch = ""
		}
		if in.Submitted() {
			for i, pg := range a.settingsPages() {
				if settingsPageMatches(pg, a.settingsSearch) {
					a.settingsTab = i
					a.settingsSearch = ""
					break
				}
			}
		}
	})
}

// settingsSlider is a settings row whose control is a 0 to 1 slider, with
// how far it is set beside it.
func (a *app) settingsSlider(c *ui.Context, p palette, key, label, desc string, value *float64) {
	a.settingsRow(c, p, label, desc, func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			sl := a.effectSlider(c, key, value, 0, 1, label, p).Grow(0).Width(180)
			ui.Textf(c, "%d%%", int(*value*100+0.5)).FontSize(12).TextColor(p.muted).Width(40).TextAlign(ui.End)
			if sl.Changed() {
				a.changed()
			}
		})
	})
}

// settingsView is the settings window: the pages in a sidebar, the one
// chosen beside it.
func (a *app) settingsView(c *ui.Context) {
	t := *c.Theme()
	t.Font = themeFont(a.settings.Font)
	p := paletteFor(&t)
	t.Accent, t.AccentText = p.accent, p.onAccent
	c.SetTheme(&t)
	c.Root().Background(p.sidebar)
	c.OnShortcut(ui.Cmd, ui.KeyW, func() { a.settingsWin.Close() })

	pages := a.settingsPages()
	if a.settingsTab < 0 || a.settingsTab >= len(pages) {
		a.settingsTab = 0
	}
	// The page beside the list follows the search: while it does not match,
	// the first that does shows instead.
	if !settingsPageMatches(pages[a.settingsTab], a.settingsSearch) {
		for i, pg := range pages {
			if settingsPageMatches(pg, a.settingsSearch) {
				a.settingsTab = i
				break
			}
		}
	}
	ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
		side := ui.Column(c).Width(188).Padding(12, 8).Gap(2)
		side.Background(p.bg).BorderWidth(0, 0, 0, 1).BorderColor(p.hairline)
		side.Children(func() {
			a.settingsSearchField(c, p)
			shown, lastGroup := 0, -1
			for i, pg := range pages {
				if !settingsPageMatches(pg, a.settingsSearch) {
					continue
				}
				if shown > 0 && pg.group != lastGroup {
					ui.Box(c).Height(10)
				}
				shown, lastGroup = shown+1, pg.group
				height, iconHeight := float32(32), float32(26)
				if pg.group == 0 {
					// 账号 stands alone, taller, over the pages.
					height, iconHeight = 44, 30
				}
				b := ui.ButtonBase(c.Key("settings-tab-" + pg.label)).Height(height).PaddingX(10).Gap(10).Radius(8).
					AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(pg.label)
				switch {
				case a.settingsTab == i:
					b.Background(p.press)
				case b.Hovered():
					b.Background(p.hover)
				}
				color, iconColor, frameColor := p.text, p.muted, p.hairline
				if a.settingsTab == i {
					color, iconColor, frameColor = p.accent, p.accent, p.accent
				}
				b.Children(func() {
					ui.Box(c).Size(26, iconHeight).Radius(8).Border(1, frameColor).Center().Children(func() {
						ui.Icon(c, pg.icon).Size(15, 15).TextColor(iconColor)
					})
					ui.Text(c, pg.label).FontSize(13).FontWeight(500).TextColor(color)
				})
				if b.Clicked() {
					a.settingsTab = i
				}
			}
			if shown == 0 {
				ui.Text(c, "没有匹配的设置").FontSize(12).TextColor(p.faint).Padding(6, 10)
			}
		})
		ui.Box(c).Grow(1).Background(p.sidebar).Children(func() {
			ui.Scroll(c.Key("settings-pane")).Fill().Padding(22, 26, 28, 26).Gap(8).Children(func() {
				pages[a.settingsTab].draw(c, p)
			})
		})
	})
}

// settingsLyrics is what the lyrics say and how large they are.
func (a *app) settingsLyrics(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "歌词", "歌词的内容与字号")
	a.settingsGroup(c, p, "歌词内容", func() {
		a.settingsRow(c, p, "原文下", "歌词原文下方显示什么：意译、音译，或什么都不显示", func() {
			// The setting keeps 意译 at 0, so it stays the default; the
			// control lists 原文 first like the lyrics it is about.
			values := [...]int{2, 0, 1}
			under := 1
			for i, v := range values {
				if v == s.LyricUnder {
					under = i
				}
			}
			if segmented(c.Key("lyric-under"), &under, "原文", "意译", "音译") {
				s.LyricUnder = values[under]
				a.changed()
			}
		})
		a.settingsRow(c, p, "其他来源逐字歌词", "网易云只有逐行或没有歌词时，从 AMLL 歌词库或酷狗找逐字歌词", func() {
			if ui.Switch(c.Key("more-words"), &s.MoreWords).Label("从其他来源取逐字歌词").Changed() {
				a.changed()
				a.useMoreWords()
			}
		})
	})
	a.settingsGroup(c, p, "歌词排版", func() {
		a.settingsRow(c, p, "歌词排版", "滚动，或正在唱的一句居中、上下沿圆弧排开的透视", func() {
			mode := 0
			if s.LyricPerspective {
				mode = 1
			}
			if segmented(c.Key("lyric-layout"), &mode, "滚动", "透视") {
				s.LyricPerspective = mode == 1
				a.changed()
			}
		})
		if s.LyricPerspective {
			a.settingsSlider(c, p, "lyric-tilt", "倾斜度", "0% 为直上直下", &s.LyricTilt)
			a.settingsSlider(c, p, "lyric-bounce", "回弹强度", "0% 为平滑滚动", &s.LyricBounce)
		}
		a.settingsRow(c, p, "模糊其余歌词", "离正在唱的一句越远，其余歌词越模糊", func() {
			sw := ui.Switch(c.Key("lyric-blur"), &s.LyricBlur).Label("模糊其余歌词")
			sw.OnClick(func() { a.changed() })
		})
		a.settingsSlider(c, p, "lyric-blur-level", "模糊强度", "0% 为不模糊，50% 为默认", &s.LyricBlurLevel)
	})
	a.settingsGroup(c, p, "效果", func() {
		a.settingsRow(c, p, "微光", "正在唱的一句，已唱过的部分透出一层柔光", func() {
			sw := ui.Switch(c.Key("lyric-glow"), &s.LyricGlow).Label("微光")
			sw.OnClick(func() { a.changed() })
		})
		if s.LyricGlow {
			a.settingsSlider(c, p, "lyric-glow-level", "微光强度", "0% 为不发光，50% 为默认", &s.LyricGlowLevel)
		}
	})
	a.settingsGroup(c, p, "字号", func() {
		a.settingsRow(c, p, "歌词字号", "播放页歌词的大小", func() {
			scales := []float64{0.8, 0.9, 1, 1.1, 1.2, 1.3}
			labels := make([]string, len(scales))
			chosen := fmt.Sprintf("%d%%", int(a.lyricScale()*100+0.5))
			for i, sc := range scales {
				labels[i] = fmt.Sprintf("%d%%", int(sc*100+0.5))
			}
			if ui.Select(c.Key("lyric-scale"), &chosen, labels).Label("歌词字号").Width(110).Changed() {
				for i, sc := range scales {
					if labels[i] == chosen {
						s.LyricScale = sc
					}
				}
				a.changed()
			}
		})
	})
}

// settingsAppearance is what the app looks like.
func (a *app) settingsAppearance(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "外观", "配色、列表与封面，以及播放页的特效")
	a.settingsGroup(c, p, "", func() {
		a.settingsRow(c, p, "外观", "", func() {
			modes := []string{"system", "light", "dark"}
			i := 0
			for k, m := range modes {
				if m == s.Appearance {
					i = k
				}
			}
			if segmented(c.Key("appearance"), &i, "跟随系统", "浅色", "深色") {
				s.Appearance = modes[i]
				a.changed()
			}
		})
		a.settingsRow(c, p, "列表", "歌曲列表的样式：斑马纹隔行着色，紧凑则行更短、不显示封面，一屏能放下更多歌", func() {
			styles := []string{listPlain, listZebra, listCompact}
			i := 0
			for k, style := range styles {
				if style == s.ListStyle {
					i = k
				}
			}
			if segmented(c.Key("list-style"), &i, "默认", "斑马纹", "紧凑") {
				s.ListStyle = styles[i]
				a.changed()
			}
		})
		a.settingsRow(c, p, "封面", "封面以黑胶唱片的形式出现：播放时转动，唱针随播放与暂停落下与抬起", func() {
			labels := []string{"默认", "黑胶唱片"}
			chosen := labels[0]
			if s.Cover == "vinyl" {
				chosen = labels[1]
			}
			if ui.Select(c.Key("cover-style"), &chosen, labels).Label("封面").Width(190).Changed() {
				if chosen == labels[1] {
					a.setCover("vinyl")
				} else {
					a.setCover("")
				}
			}
		})
		a.settingsRow(c, p, "界面字体", "界面与评论使用的字体；内置的 獅尾四季春加糖 是一款衬线字体", func() {
			labels := []string{"默认", "獅尾四季春加糖 SC"}
			chosen := labels[0]
			if s.Font == fontSweiSpring {
				chosen = labels[1]
			}
			if ui.Select(c.Key("font"), &chosen, labels).Label("界面字体").Width(190).Changed() {
				s.Font = ""
				if chosen == labels[1] {
					s.Font = fontSweiSpring
				}
				a.changed()
			}
		})
		a.settingsRow(c, p, "歌词字体", "播放页歌词使用的字体，默认跟随界面字体", func() {
			labels := []string{"跟随界面字体", "默认", "獅尾四季春加糖 SC"}
			chosen := labels[0]
			switch s.LyricFont {
			case fontDefault:
				chosen = labels[1]
			case fontSweiSpring:
				chosen = labels[2]
			}
			if ui.Select(c.Key("lyric-font"), &chosen, labels).Label("歌词字体").Width(160).Changed() {
				s.LyricFont = ""
				if chosen == labels[1] {
					s.LyricFont = fontDefault
				} else if chosen == labels[2] {
					s.LyricFont = fontSweiSpring
				}
				a.changed()
			}
		})
	})
	a.settingsGroup(c, p, "特效", func() {
		a.settingsRow(c, p, "进度条烟雾特效", "播放时进度条化作拖着烟雾的光点，随音乐起伏；会多用一些电量", func() {
			if ui.Switch(c.Key("smoke"), &s.Smoke).Label("进度条烟雾特效").Changed() {
				a.changed()
			}
		})
		a.settingsRow(c, p, "烟雾背景", "播放页的背景化作封面色调的烟雾，缓缓升起，随低音起伏；仍在打磨，会多用一些电量", func() {
			if ui.Switch(c.Key("fog"), &s.Fog).Label("烟雾背景").Changed() {
				a.changed()
			}
		})
	})
}

// settingsPlayback is how songs play.
func (a *app) settingsPlayback(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "播放", "音质、音量与音效")
	a.settingsGroup(c, p, "", func() {
		a.settingsRow(c, p, "音质", "无损与 Hi-Res 需要黑胶 VIP，没有时播放所能播放的最高音质；下一首歌曲开始生效", func() {
			labels := make([]string, len(qualityLevels))
			chosen := qualityLevels[2].label
			for i, q := range qualityLevels {
				labels[i] = q.label
				if q.level == s.Quality {
					chosen = q.label
				}
			}
			if ui.Select(c.Key("quality"), &chosen, labels).Label("音质").Width(150).Changed() {
				for _, q := range qualityLevels {
					if q.label == chosen {
						s.Quality = q.level
					}
				}
				a.changed()
			}
		})
		a.settingsRow(c, p, "滚轮音量", "鼠标滚轮每一格调节的音量，默认 10%", func() {
			steps := []int{1, 2, 3, 5, 8, 10, 15, 20, 25, 30}
			labels := make([]string, len(steps))
			want := s.VolumeStep
			if want <= 0 {
				want = 10
			}
			chosen := fmt.Sprintf("%d%%", want)
			for i, v := range steps {
				labels[i] = fmt.Sprintf("%d%%", v)
			}
			if ui.Select(c.Key("volume-step"), &chosen, labels).Label("滚轮音量").Width(110).Changed() {
				for _, v := range steps {
					if fmt.Sprintf("%d%%", v) == chosen {
						s.VolumeStep = v
					}
				}
				a.changed()
			}
		})
		a.settingsRow(c, p, "间奏时显示热评", "前奏、间奏与尾奏时，歌词处换成这首歌的热门评论", func() {
			if ui.Switch(c.Key("hot-comments"), &s.HotComments).Label("间奏时显示热评").Changed() {
				a.changed()
			}
		})
		a.settingsRow(c, p, "音量均衡", "按网易云音乐测得的响度调整每首歌的音量，让歌曲听起来一样响", func() {
			if ui.Switch(c.Key("normalize"), &s.Normalize).Label("音量均衡").Changed() {
				a.pl.SetVolume(a.volume)
				a.changed()
			}
		})
	})
	a.settingsGroup(c, p, "音效", func() {
		a.settingsRow(c, p, "音频效果器", "十段均衡与效果链：低切高切、驱动、位深破碎、抖动、噪声、立体声宽度、空间与冲击；会多一些 CPU 占用", func() {
			if ui.Switch(c.Key("effects-enabled"), &s.EffectsEnabled).Label("音频效果器").Changed() {
				a.changed()
			}
		})
		if s.EffectsEnabled {
			a.settingsRow(c, p, "打开音频效果器", "在单独的窗口里调整均衡器和效果链", func() {
				if ui.Button(c.Key("open-effects"), "打开面板").Clicked() {
					a.openEffects()
				}
			})
		}
		a.settingsRow(c, p, "配比", "黑胶底噪：嘶声、转盘隆隆、爆裂、交流声与爆裂概率；封面切换到黑胶唱片时默认开启，可在此关掉", func() {
			if ui.Switch(c.Key("vinyl-on"), &s.VinylOn).Label("配比").Changed() {
				a.changed()
			}
		})
	})
}

// settingsSidebar is what the sidebar shows, and in what order.
func (a *app) settingsSidebar(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "侧栏", "侧边栏显示的内容与顺序")
	a.settingsGroup(c, p, "", func() {
		a.settingsRow(c, p, "全部展开", "侧边栏的歌单与专辑一次列出全部，不只显示前 8 个", func() {
			if ui.Switch(c.Key("side-expand-all"), &s.SideExpandAll).Label("全部展开").Changed() {
				a.changed()
			}
		})
	})
	a.settingsGroup(c, p, "", func() {
		order := a.settings.sideOrder()
		for i, id := range order {
			it, ok := sideItemOf(id)
			if !ok {
				continue
			}
			ui.Row(c).Padding(12, 16).Gap(10).AlignItems(ui.Center).MinHeight(48).Children(func() {
				ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(2).Children(func() {
					ui.Text(c, it.label).FontSize(13.5).FontWeight(500)
					if it.fixed {
						ui.Text(c, "始终显示").FontSize(12).TextColor(p.muted)
					}
				})
				if it.fixed {
					return
				}
				up := ui.Button(c.Key("up-"+id), "上移").Disabled(i == 0)
				if up.Clicked() {
					a.moveSide(id, true)
				}
				down := ui.Button(c.Key("down-"+id), "下移").Disabled(i == len(order)-1)
				if down.Clicked() {
					a.moveSide(id, false)
				}
				on := a.settings.sideOn(id)
				sw := ui.Switch(c.Key("show-"+id), &on).Label("显示" + it.label)
				sw.OnClick(func() { a.setSideShown(id, on) })
			})
		}
	})
}

// settingsCache is what the app keeps of the songs heard.
func (a *app) settingsCache(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "缓存", "听过的歌保存在本机")
	a.settingsGroup(c, p, "", func() {
		a.settingsRow(c, p, "歌曲缓存", "听过的歌曲保存在本机，再次播放无需等待，也不耗流量；"+a.cacheUsage(), func() {
			labels := make([]string, len(cacheLimits))
			chosen := cacheLimits[2].label
			for i, l := range cacheLimits {
				labels[i] = l.label
				if l.mb == s.CacheMB {
					chosen = l.label
				}
			}
			if ui.Select(c.Key("cache"), &chosen, labels).Label("歌曲缓存").Width(150).Changed() {
				for _, l := range cacheLimits {
					if l.label == chosen {
						s.CacheMB = l.mb
					}
				}
				a.changed()
				a.applyCacheLimit()
			}
		})
		a.settingsRow(c, p, "其它缓存上限", "封面等临时缓存可占用的空间，最多 1 GB；文件与歌曲缓存放在同一位置", func() {
			limits := []int{100, 200, 500, 1024}
			labels := make([]string, len(limits))
			want := s.OtherCacheMB
			if want <= 0 {
				want = 200
			}
			chosen := fmt.Sprintf("%d MB", want)
			for i, mb := range limits {
				labels[i] = fmt.Sprintf("%d MB", mb)
			}
			if ui.Select(c.Key("other-cache-limit"), &chosen, labels).Label("其它缓存上限").Width(120).Changed() {
				for _, mb := range limits {
					if fmt.Sprintf("%d MB", mb) == chosen {
						s.OtherCacheMB = mb
					}
				}
				a.changed()
			}
		})
		// The path is no sentence: on one line it ends in an ellipsis
		// rather than wrapping under the buttons.
		ui.Row(c).Padding(12, 16).Gap(16).AlignItems(ui.Center).MinHeight(48).Children(func() {
			ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(3).Children(func() {
				ui.Text(c, "缓存位置").FontSize(13.5).FontWeight(500)
				ui.Text(c, a.cacheDirLabel()).FontSize(12).TextColor(p.muted).SingleLine()
			})
			if ui.Button(c.Key("cache-dir"), "更改…").Clicked() {
				go a.chooseCacheDir(a.songCacheDir(), a.settingsWin)
			}
		})
		if s.CacheDir != "" {
			a.settingsRow(c, p, "恢复默认位置", "缓存回到应用自己的目录，旧目录里的歌曲不会动", func() {
				if ui.Button(c.Key("cache-dir-default"), "恢复默认").Clicked() {
					a.setCacheDir("")
				}
			})
		}
		a.settingsRow(c, p, "清除缓存", "删除保存在本机的全部歌曲", func() {
			if ui.Button(c.Key("clear-cache"), "清除").Disabled(a.cacheUsed <= 0).Clicked() {
				a.clearCache()
			}
		})
		a.settingsRow(c, p, "其它缓存", "封面与其它临时文件的缓存；"+a.otherCacheUsage(), func() {
			if ui.Button(c.Key("clear-other-cache"), "清除").Disabled(a.otherCacheUsed <= 0).Clicked() {
				a.clearOtherCache()
			}
		})
	})
}

// settingsAccount is who is signed in.
func (a *app) settingsAccount(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "账号", "登录状态与听歌记录")
	a.settingsGroup(c, p, "", func() {
		if a.profile == nil {
			a.settingsRow(c, p, "未登录", "登录后，每日推荐与歌单将根据你的口味生成", func() {
				if ui.PrimaryButton(c.Key("login"), "扫码登录").Clicked() {
					a.showMain()
					a.openLogin()
					a.win.Invalidate()
				}
			})
			return
		}
		prof := a.profile
		ui.Row(c).Padding(12, 16).Gap(12).AlignItems(ui.Center).Children(func() {
			a.avatar(c, prof.AvatarURL, 36, p.press)
			ui.Column(c).Grow(1).Gap(2).Children(func() {
				ui.Text(c, prof.Nickname).FontSize(13.5).FontWeight(600)
				ui.Text(c, "已登录网易云音乐").FontSize(12).TextColor(p.muted)
			})
			if ui.Button(c.Key("logout"), "退出登录").Clicked() {
				a.signOut()
			}
		})
	})
	a.settingsGroup(c, p, "听歌记录", func() {
		a.settingsRow(c, p, "听歌打卡", "歌曲听完或听过一半后，把这次播放记进网易云音乐的听歌排行；需登录", func() {
			if ui.Switch(c.Key("scrobble"), &s.Scrobble).Label("听歌打卡").Changed() {
				a.changed()
			}
		})
	})
}

// settingsNotch is the notch player, on macOS.
func (a *app) settingsNotch(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "刘海播放器", "屏幕顶部的迷你播放器，悬停即展开")
	a.settingsGroup(c, p, "", func() {
		a.settingsRow(c, p, "显示刘海播放器", "在屏幕顶部的刘海处显示迷你播放器，鼠标悬停即可展开", func() {
			if ui.Switch(c.Key("notch"), &s.Notch).Label("显示刘海播放器").Changed() {
				a.changed()
			}
		})
		a.settingsRow(c, p, "播放时显示实时活动", "在刘海两侧显示封面与音频波形，可能遮挡刘海旁的菜单栏图标", func() {
			if ui.Switch(c.Key("activity"), &s.NotchActivity).Label("播放时显示实时活动").Disabled(!s.Notch).Changed() {
				a.changed()
			}
		})
		a.settingsRow(c, p, "在无刘海的屏幕上常驻显示", "关闭时，将鼠标移至屏幕顶部中央即可唤出，不会遮挡菜单栏", func() {
			if ui.Switch(c.Key("virtual"), &s.NotchVirtual).Label("在无刘海的屏幕上常驻显示").Disabled(!s.Notch).Changed() {
				a.changed()
			}
		})
	})
}

// settingsGeneral is how the app is as a whole: its windows and icon.
func (a *app) settingsGeneral(c *ui.Context, p palette) {
	s := &a.settings
	a.settingsTitle(c, p, "通用", "应用与窗口的行为")
	a.settingsGroup(c, p, "", func() {
		a.settingsRow(c, p, "允许多开应用", "同时运行多个窗口与播放器；关闭时，再次启动只会唤起已运行的窗口。下次启动生效", func() {
			if ui.Switch(c.Key("multi-instance"), &s.MultiInstance).Label("允许多开应用").Changed() {
				a.changed()
			}
		})
		if runtime.GOOS == "windows" {
			a.settingsRow(c, p, "底部预览窗控件", "任务栏预览下方的按钮：隐藏，极简（上一首、播放、下一首），或完整的五个", func() {
				modes := [...]string{thumbBarHidden, thumbBarMinimal, thumbBarFull}
				at := 1
				for i, m := range modes {
					if m == s.ThumbBar {
						at = i
					}
				}
				if segmented(c.Key("thumb-bar"), &at, "隐藏", "极简", "完整") {
					s.ThumbBar = modes[at]
					a.changed()
					a.syncThumbBar()
				}
			})
		}
		if runtime.GOOS != "darwin" {
			return
		}
		a.settingsRow(c, p, "应用图标", "显示在菜单栏时，关闭窗口后可从菜单栏图标打开", func() {
			labels := make([]string, len(appIcons))
			chosen := appIcons[0].label
			for i, ic := range appIcons {
				labels[i] = ic.label
				if ic.id == s.AppIcon {
					chosen = ic.label
				}
			}
			if ui.Select(c.Key("app-icon"), &chosen, labels).Label("应用图标").Width(150).Changed() {
				for _, ic := range appIcons {
					if ic.label == chosen {
						s.AppIcon = ic.id
					}
				}
				a.changed()
				a.changeAppIcon()
			}
		})
	})
}
