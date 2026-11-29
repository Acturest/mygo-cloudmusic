package app

import (
	"context"
	"sync/atomic"
	"time"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
	"netease-music-mygo/internal/wordlyrics"
)

// moreWordsOn is settings.MoreWords where the player's goroutine reads it:
// the settings are read and written on the main thread.
var moreWordsOn atomic.Bool

// findMoreWords is wordlyrics.Find; tests replace it.
var findMoreWords = wordlyrics.Find

// lyricScale is how large the lyrics are, 1 for their usual size.
func (a *app) lyricScale() float32 {
	s := float32(a.settings.LyricScale)
	if s <= 0 {
		s = 1
	}
	return s
}

// useMoreWords has the player look for word-timed lyrics elsewhere, for the
// songs NetEase times only by line.
func (a *app) useMoreWords() {
	moreWordsOn.Store(a.settings.MoreWords)
	player.MoreWords = func(t netease.Track) []lyrics.Line {
		if !moreWordsOn.Load() {
			return nil
		}
		artists := make([]string, len(t.Artists))
		for i, ar := range t.Artists {
			artists[i] = ar.Name
		}
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		lines, _ := findMoreWords(ctx, wordlyrics.Song{ID: t.ID, Name: t.Name, Artists: artists, Length: time.Duration(t.Duration) * time.Millisecond})
		return lines
	}
}
