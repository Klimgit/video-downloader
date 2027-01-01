package desktop

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync/atomic"
	"testing"
)

func TestPreview(t *testing.T) {
	p, err := parsePreview(t.Context(), []byte(`{"title":"test","entries":[{"title":"A"},null,{"title":"B"}],"formats":[
 {"width":1920,"height":1080},{"width":1080,"height":1920},{"width":720,"height":1280},{"vcodec":"none","width":320,"height":240}]}`))
	if err != nil || p.Title != "test" || !slices.Equal(p.Qualities, []string{"1080p", "720p"}) || p.Entries[2].Index != 3 {
		t.Fatalf("%+v: %v", p, err)
	}
}

func TestCancel(t *testing.T) {
	app := New()
	app.ctx = t.Context()
	if _, _, err := app.begin("a", "file:///tmp/example"); err == nil {
		t.Fatal("accepted local file URL")
	}
	ctx, done, err := app.begin("a", "https://example.org")
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	app.Cancel("a")
	if !errors.Is(ctx.Err(), context.Canceled) {
		t.Fatal("job still active")
	}
}

func TestLocalDownload(t *testing.T) {
	if testing.Short() {
		t.Skip("integration")
	}
	for _, bin := range []string{"yt-dlp", "ffmpeg", "ffprobe"} {
		if _, err := exec.LookPath(bin); err != nil {
			t.Skip(err)
		}
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "sample.mp4")
	if output, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "color=size=160x90", "-f", "lavfi", "-i", "sine", "-t", "1", "-c:v", "mpeg4", "-c:a", "aac", src).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/list.html" {
			w.Write([]byte(`<html><head><title>Demo</title></head><body><video src="a.mp4"></video><video src="b.mp4"></video></body></html>`))
			return
		}
		if r.URL.Path == "/b.mp4" && attempts.Add(1) == 2 {
			http.Error(w, "temporary", http.StatusInternalServerError)
			return
		}
		http.ServeFile(w, r, src)
	}))
	defer server.Close()
	app := New()
	app.ctx = t.Context()
	url := server.URL + "/list.html"
	preview, err := app.Inspect("preview", url, "", true, "", "")
	if err != nil || len(preview.Entries) != 2 {
		t.Fatalf("%+v: %v", preview, err)
	}
	for _, format := range []string{"mp4", "mp3"} {
		r := Request{URL: url, Folder: dir, Playlist: true, Items: "2", Format: format, Audio: format == "mp3", Quality: "best", Bitrate: "192k"}
		args, err := r.downloadArgs()
		if err != nil {
			t.Fatal(err)
		}
		temp, err := app.workspace(format, dir)
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, "-P", "temp:"+temp)
		var progress, filename string
		var total float64
		result, err := stream(t.Context(), command(t.Context(), url, "", args...), func(e map[string]any) {
			if v, ok := e["_percent_str"].(string); ok {
				progress = v
				total, _ = e["total_bytes"].(float64)
			}
			if v, ok := e["filepath"].(string); ok {
				filename = v
			}
		})
		app.Discard(format)
		if info, statErr := os.Stat(filename); statErr != nil {
			t.Errorf("missing output: %v", statErr)
		} else if result.Bytes != info.Size() || total <= 0 {
			t.Errorf("size: progress %v, result %d, file %d", total, result.Bytes, info.Size())
		}
		if err != nil || result.Count != 1 || progress == "" || filepath.Ext(filename) != "."+format || !filepath.IsAbs(result.Folder) {
			t.Fatalf("%+v %q %q: %v", result, progress, filename, err)
		}
	}
}

func TestShutdownWaits(t *testing.T) {
	app := New()
	app.ctx = t.Context()
	ctx, done, err := app.begin("one", "https://example.org")
	if err != nil {
		t.Fatal(err)
	}
	stopped := make(chan struct{})
	go func() { Shutdown(app); close(stopped) }()
	<-ctx.Done()
	select {
	case <-stopped:
		t.Fatal("shutdown returned before job finished")
	default:
	}
	done()
	<-stopped
	if _, _, err := app.begin("two", "https://example.org"); !errors.Is(err, context.Canceled) {
		t.Fatal("accepted job after shutdown")
	}
}

func TestWorkspaces(t *testing.T) {
	app := New()
	defer Shutdown(app)
	dir := t.TempDir()
	first, err := app.workspace("a", dir)
	if err != nil {
		t.Fatal(err)
	}
	second, err := app.workspace("b", dir)
	if err != nil || first == second {
		t.Fatal("shared workspace", err)
	}
	resumed, err := app.workspace("a", dir)
	if err != nil || first != resumed {
		t.Fatal("resume lost partial files", err)
	}
	app.Discard("a")
	if _, err := os.Stat(first); !os.IsNotExist(err) {
		t.Fatal("workspace was not removed")
	}
}

func TestFailedDownloadKeepsPartialUntilDiscard(t *testing.T) {
	app := New()
	app.ctx = t.Context()
	defer Shutdown(app)
	r := Request{ID: "retry", Folder: t.TempDir(), URL: "https://example.org/clip", Format: "mp4", Quality: "best"}
	dir, err := app.workspace(r.ID, r.Folder)
	if err != nil {
		t.Fatal(err)
	}
	part := filepath.Join(dir, "clip.mp4.part")
	if err := os.WriteFile(part, []byte("partial"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := app.Download(r); err == nil {
		t.Fatal("expected missing yt-dlp")
	}
	if resumed, err := app.workspace(r.ID, r.Folder); err != nil || resumed != dir {
		t.Fatal("lost workspace after error", err)
	}
	if _, err := os.Stat(part); err != nil {
		t.Fatal(err)
	}
	app.Discard(r.ID)
	if _, err := os.Stat(part); !os.IsNotExist(err) {
		t.Fatal("left partial data after discard")
	}
}

func TestPreviewSize(t *testing.T) {
	for _, test := range []struct {
		json     string
		bytes    int64
		estimate bool
	}{
		{`{"filesize":12345}`, 12345, false},
		{`{"requested_downloads":[{"requested_formats":[{"filesize":100},{"filesize_approx":20.5}]}]}`, 120, true},
		{`{"duration":10,"tbr":800}`, 1000000, true},
		{`{"requested_formats":[{"filesize":100},{}]}`, 0, false},
	} {
		p, err := parsePreview(t.Context(), []byte(test.json))
		if err != nil || p.Bytes != test.bytes || p.Estimated != test.estimate {
			t.Errorf("%s: %+v %v", test.json, p, err)
		}
	}
}

func TestPreviewStreamHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead || r.Header.Get("Range") != "bytes=0-0" {
			t.Error("expected a metadata-only request")
		}
		switch r.URL.Path {
		case "/video":
			w.Header().Set("Content-Range", "bytes 0-0/1458381209")
			w.Header().Set("Content-Length", "1")
			w.WriteHeader(http.StatusPartialContent)
		case "/audio":
			w.Header().Set("Content-Length", "241150131")
		case "/missing":
			w.WriteHeader(http.StatusForbidden)
		default:
			t.Errorf("unexpected request for %s", r.URL.Path)
		}
	}))
	defer server.Close()

	stream := previewStream{Streams: []previewStream{
		{Protocol: "http", URL: server.URL + "/video", Bitrate: 4628},
		{Protocol: "http", URL: server.URL + "/audio", Bitrate: 265},
	}}
	if size, estimated := stream.size(t.Context(), 7265); size != 1699531340 || !estimated {
		t.Fatalf("merged size %d, estimated %v", size, estimated)
	}
	for _, s := range []previewStream{
		{Protocol: "http", URL: server.URL + "/missing", Approx: 1200},
		{Protocol: "m3u8_native", URL: server.URL + "/manifest", Approx: 1200},
	} {
		if n, estimated := s.size(t.Context(), 10); n != 1200 || !estimated {
			t.Fatalf("fallback size %d, estimated %v", n, estimated)
		}
	}
}
