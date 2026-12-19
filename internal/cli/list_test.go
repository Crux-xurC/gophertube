package cli

import (
	"strings"
	"testing"
)

func TestReadList(t *testing.T) {
	got, err := readList(strings.NewReader(`{"url":"https://example.com/a","title":"日本語\u001b[2J\tx","author":"me","duration":"1:02","thumbnail":"file:///etc/passwd","other":1}

{"url":"http://example.com/b"}
`))
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, %v", got, err)
	}
	if got[0].Title != "日本語 [2J x" || got[0].Author != "me" || got[0].Duration != "1:02" {
		t.Errorf("fields: %+v", got[0])
	}
	if got[0].Thumbnail != "" {
		t.Errorf("a thumbnail that is not http(s) was kept: %q", got[0].Thumbnail)
	}
	if got[1].URL != "http://example.com/b" {
		t.Errorf("second: %+v", got[1])
	}
}

func TestReadListRejects(t *testing.T) {
	for _, in := range []string{
		"", "\n\n", "not json", `["a"]`, `{"title":"no url"}`,
		`{"url":"--script=/tmp/x.lua"}`, `{"url":"/etc/passwd"}`, `{"url":"file:///etc/passwd"}`,
		`{"url":"ytdl://x"}`, `{"url":"https://"}`,
	} {
		if got, err := readList(strings.NewReader(in)); err == nil {
			t.Errorf("%q was accepted: %v", in, got)
		}
	}
	_, err := readList(strings.NewReader("{\"url\":\"https://example.com\"}\n{\"url\":\"-x\"}\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("the line is not named: %v", err)
	}
}
