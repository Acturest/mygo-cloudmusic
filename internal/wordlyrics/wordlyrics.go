package wordlyrics

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"netease-music-mygo/internal/lyrics"
)

// AMLL TTML database: word-timed lyrics keyed by NetEase's song ids, used
// where NetEase times a song only by line.

// amllBases are where the AMLL TTML database's NetEase lyrics are read.
var amllBases = []string{
	"https://raw.githubusercontent.com/amll-dev/amll-ttml-db/main/ncm-lyrics/",
	"https://gh-proxy.com/https://raw.githubusercontent.com/amll-dev/amll-ttml-db/main/ncm-lyrics/",
	"https://ghfast.top/https://raw.githubusercontent.com/amll-dev/amll-ttml-db/main/ncm-lyrics/",
}

var client = &http.Client{Timeout: 8 * time.Second}

// Find returns word-timed lyrics of the song id from the AMLL TTML database,
// and nil if it keeps none of it.
func Find(id int64) []lyrics.Line {
	if id <= 0 {
		return nil
	}
	for _, base := range amllBases {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s%d.ttml", base, id), nil)
		if err != nil {
			cancel()
			continue
		}
		res, err := client.Do(req)
		if err != nil {
			cancel()
			continue
		}
		b, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
		res.Body.Close()
		cancel()
		if err != nil || res.StatusCode != http.StatusOK {
			continue
		}
		if lines := lyrics.ParseTTML(b); len(lines) > 0 {
			return lines
		}
	}
	return nil
}
