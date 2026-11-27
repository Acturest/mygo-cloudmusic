package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
)

// sideItem is an entry the sidebar can show: a page, or a group of
// playlists or albums under a title that folds it.
type sideItem struct {
	id, label string
	icon      *ui.SVG // the pages'; groups show no icon
	group     bool    // a group, under a title that folds it
	fixed     bool    // always shown, and not moved or hidden
}

// sideItems are what the sidebar can list, in the order it lists them
// until the listener chooses another.
var sideItems = []sideItem{
	{id: "home", label: "为你推荐", icon: iconHome, fixed: true},
	{id: "fm", label: "私人 FM", icon: iconRadio},
	{id: "charts", label: "排行榜", icon: iconCharts},
	{id: "podcasts", label: "播客", icon: iconPodcast},
	{id: "cloud", label: "音乐云盘", icon: iconCloud},
	{id: "recent", label: "最近播放", icon: iconHistory},
	{id: "mine", label: "我的歌单", group: true},
	{id: "saved", label: "收藏的歌单", group: true},
	{id: "albums", label: "我的专辑", group: true},
}

// sideItemOf returns the item of id.
func sideItemOf(id string) (sideItem, bool) {
	for _, it := range sideItems {
		if it.id == id {
			return it, true
		}
	}
	return sideItem{}, false
}

// sideOrder returns the ids of the sidebar's items in the order chosen,
// those it never knew of (added since) where they come by default, after
// the one before them.
func (s settings) sideOrder() []string {
	var out []string
	for _, id := range s.SideOrder {
		if _, ok := sideItemOf(id); ok && !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	for i, it := range sideItems {
		if slices.Contains(out, it.id) {
			continue
		}
		at := 0
		if i > 0 {
			at = slices.Index(out, sideItems[i-1].id) + 1
		}
		out = slices.Insert(out, at, it.id)
	}
	return out
}

// sideOn reports whether the sidebar shows id.
func (s settings) sideOn(id string) bool {
	if it, ok := sideItemOf(id); ok && it.fixed {
		return true
	}
	return !slices.Contains(s.SideHidden, id)
}

// setSideShown shows id in the sidebar, or hides it; the pages it always
// shows stay.
func (a *app) setSideShown(id string, on bool) {
	s := &a.settings
	it, ok := sideItemOf(id)
	if !ok || it.fixed {
		return
	}
	s.SideHidden = slices.DeleteFunc(slices.Clone(s.SideHidden), func(x string) bool { return x == id })
	if !on {
		s.SideHidden = append(s.SideHidden, id)
	}
	a.changed()
}

// moveSide moves id one place up or down among the sidebar's items.
func (a *app) moveSide(id string, up bool) {
	s := &a.settings
	it, ok := sideItemOf(id)
	if !ok || it.fixed {
		return
	}
	order := s.sideOrder()
	i := slices.Index(order, id)
	if i < 0 {
		return
	}
	j := i + 1
	if up {
		j = i - 1
	}
	if j < 0 || j >= len(order) {
		return
	}
	order[i], order[j] = order[j], order[i]
	s.SideOrder = order
	a.changed()
}
