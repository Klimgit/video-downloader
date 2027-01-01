package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"video-downloader/internal/ytdlp"
)

func TestProgressIndex(t *testing.T) {
	var out bytes.Buffer
	if err := writeProgress(&out, strings.NewReader("{\"title\":\"A\"}\n{\"_percent_str\":\"90%\"}\n{\"filepath\":\"a\"}\n"), 2); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatal(lines)
	}
	for _, line := range lines {
		var event struct {
			Index int `json:"input_index"`
		}
		if err := json.Unmarshal([]byte(line), &event); err != nil || event.Index != 2 {
			t.Fatal(line)
		}
	}
}

func TestParallelSameOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("integration")
	}
	if _, err := exec.LookPath("yt-dlp"); err != nil {
		t.Skip(err)
	}
	dir := t.TempDir()
	data := bytes.Repeat([]byte("vdl"), 128*1024)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "video/mp4")
		w.Write(data)
	}))
	defer server.Close()
	opts := ytdlp.DefaultOptions(ytdlp.Video)
	t.Chdir(dir)
	opts.Directory, opts.Format = "out", "auto"
	dir = filepath.Join(dir, "out")
	req := DownloadRequest{Concurrency: 2, Options: opts, URLs: []string{server.URL + "/sample.mp4?a", server.URL + "/sample.mp4?b"}}
	client := ytdlp.Client{Binary: "yt-dlp", Output: ytdlp.Output{ProgressJSON: true}}
	if err := runDownloads(t.Context(), &client, req); err != nil {
		t.Fatal(err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("outputs: %v %v", files, err)
	}
	got, err := os.ReadFile(filepath.Join(dir, files[0].Name()))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("output: %v, %d bytes", err, len(got))
	}
}
