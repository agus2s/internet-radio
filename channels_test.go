package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMergeDefaultChannels(t *testing.T) {
	existing := []channel{
		{"ANTENNE BAYERN", base + "antenne"},
		{"top 40", "https://contoh.test/top40"}, // nama sama, URL beda
		{"Kustom", "https://contoh.test/stream.mp3"},
	}

	merged, added := mergeDefaultChannels(existing)

	wantLen := len(existing) + len(defaultChannels) - 2 // ANTENNE BAYERN dan Top 40 sudah ada
	if len(merged) != wantLen {
		t.Fatalf("len(merged) = %d, mau %d", len(merged), wantLen)
	}
	if len(added) != len(defaultChannels)-2 {
		t.Fatalf("len(added) = %d, mau %d", len(added), len(defaultChannels)-2)
	}

	for i, c := range existing {
		if merged[i] != c {
			t.Errorf("merged[%d] = %#v, mau %#v", i, merged[i], c)
		}
	}

	seenURL := make(map[string]struct{}, len(merged))
	seenName := make(map[string]struct{}, len(merged))
	for _, c := range merged {
		u := strings.TrimSpace(c.URL)
		n := strings.ToLower(strings.TrimSpace(c.Name))
		if _, ok := seenURL[u]; ok {
			t.Errorf("URL duplikat: %s", c.URL)
		}
		if _, ok := seenName[n]; ok {
			t.Errorf("nama duplikat: %s", c.Name)
		}
		seenURL[u] = struct{}{}
		seenName[n] = struct{}{}
	}

	for _, want := range []string{"2000er Hits", "2010er Hits"} {
		found := false
		for _, c := range merged {
			if c.Name == want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("channel bawaan %q tidak ikut tergabung", want)
		}
	}
}

func TestMergeDefaultChannelsEmpty(t *testing.T) {
	merged, added := mergeDefaultChannels(nil)
	if len(merged) != len(defaultChannels) || len(added) != len(defaultChannels) {
		t.Fatalf("len(merged)=%d len(added)=%d, mau %d", len(merged), len(added), len(defaultChannels))
	}
}

func TestResolveChannelsMergesAutoDiscoveredFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, channelsFileName)
	const content = "Kustom | https://contoh.test/stream.mp3\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	gotPath, chans, warnings := resolveChannels("")
	if gotPath != path {
		t.Errorf("path = %q, mau %q", gotPath, path)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, mau kosong", warnings)
	}
	if len(chans) != len(defaultChannels)+1 {
		t.Fatalf("len(chans) = %d, mau %d", len(chans), len(defaultChannels)+1)
	}
	if chans[0].Name != "Kustom" {
		t.Errorf("chans[0] = %#v, mau Kustom", chans[0])
	}

	names := make(map[string]bool, len(chans))
	for _, c := range chans {
		names[c.Name] = true
	}
	for _, want := range []string{"2000er Hits", "2010er Hits"} {
		if !names[want] {
			t.Errorf("channel %q tidak ada", want)
		}
	}
}

func TestFilterChannels(t *testing.T) {
	list := []channel{
		{"ANTENNE BAYERN", "https://contoh.test/antenne"},
		{"Rock Antenne", "https://contoh.test/rockantenne"},
		{"iSwara Jakarta", "https://contoh.test/iswara"},
		{"Kustom", "https://radio.example/stream.mp3"},
	}

	tests := []struct {
		query string
		want  []int
	}{
		{"", []int{0, 1, 2, 3}},
		{"antenne", []int{0, 1}},
		{"  ROCK  ", []int{1}},
		{"jakarta", []int{2}},
		{"iswara", []int{2}},
		{"radio.example", []int{3}},
		{"tidak-ada", nil},
	}

	for _, tt := range tests {
		got := filterChannels(list, tt.query)
		if len(got) != len(tt.want) {
			t.Fatalf("filterChannels(%q) = %v, mau %v", tt.query, got, tt.want)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Fatalf("filterChannels(%q) = %v, mau %v", tt.query, got, tt.want)
			}
		}
	}
}

func TestResolveChannelsExplicitFileNotMerged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "custom.txt")
	const content = "Kustom | https://contoh.test/stream.mp3\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	gotPath, chans, warnings := resolveChannels(path)
	if gotPath != path {
		t.Errorf("path = %q, mau %q", gotPath, path)
	}
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, mau kosong", warnings)
	}
	if len(chans) != 1 || chans[0].Name != "Kustom" {
		t.Errorf("chans = %#v, mau hanya Kustom", chans)
	}
}
