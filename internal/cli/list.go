package cli

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"unicode"

	"github.com/krishnassh/gophertube/internal/services"
	"github.com/krishnassh/gophertube/internal/types"
)

// listItem is one line of a --list file (JSON Lines). Only url is required.
type listItem struct {
	URL       string `json:"url"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Duration  string `json:"duration"`
	Views     string `json:"views"`
	Published string `json:"published"`
	Thumbnail string `json:"thumbnail"`
}

// isWebURL accepts only absolute http(s) addresses. The file may be made from
// a web page, and its values end up as arguments of mpv and yt-dlp, where
// anything else could be taken for an option or a local file.
func isWebURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}

// plainText drops control characters, which could drive the terminal.
func plainText(s string) string {
	return strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s))
}

// readList parses JSON Lines into videos. Empty lines are skipped.
func readList(r io.Reader) ([]types.Video, error) {
	var videos []types.Video
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var it listItem
		if err := json.Unmarshal([]byte(line), &it); err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		if !isWebURL(it.URL) {
			return nil, fmt.Errorf("line %d: url must be an http(s) address: %q", n, it.URL)
		}
		v := types.Video{
			URL:       it.URL,
			Title:     plainText(it.Title),
			Author:    plainText(it.Author),
			Duration:  plainText(it.Duration),
			Views:     plainText(it.Views),
			Published: plainText(it.Published),
		}
		if isWebURL(it.Thumbnail) {
			v.Thumbnail = it.Thumbnail
		}
		videos = append(videos, v)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("line %d: %w", n+1, err)
	}
	if len(videos) == 0 {
		return nil, errors.New("no videos in the list")
	}
	return videos, nil
}

func loadList(path string) ([]types.Video, error) {
	f, err := os.Open(expandPath(path))
	if err != nil {
		return nil, err
	}
	defer f.Close()
	videos, err := readList(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return videos, nil
}

// listScreen shows the videos of a --list file in place of search results.
// Esc leaves the program, as there is no query prompt to go back to.
func (a *app) listScreen(path string) error {
	videos, err := loadList(path)
	if err != nil {
		return err
	}
	func() {
		defer enterScreen()()
		defer quietInput()()
		services.LoadThumbnails(videos, func(done int) {
			printProgress("Loading", done, len(videos))
		})
	}()

	cursor := 0
	for {
		_, idx, err := a.pickVideo("", videos, cursor)
		if errors.Is(err, errBack) || errors.Is(err, errQuit) {
			return nil
		}
		if err != nil {
			return err
		}
		cursor = idx
		if err := a.videoActions(videos[idx]); errors.Is(err, errQuit) {
			return nil
		} else if err != nil && !errors.Is(err, errBack) {
			showError(err)
		}
	}
}
