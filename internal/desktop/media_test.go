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
	"testing"

	"video-downloader/internal/ytdlp"
)

func TestPreview(t *testing.T) {
	p, err := parsePreview([]byte(`{"title":"test","entries":[{"title":"A"},null,{"title":"B"}],"formats":[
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
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/list.html" {
			w.Write([]byte(`<html><head><title>Demo</title></head><body><video src="a.mp4"></video><video src="b.mp4"></video></body></html>`))
			return
		}
		http.ServeFile(w, r, src)
	}))
	defer server.Close()
	app := New()
	app.ctx = t.Context()
	url := server.URL + "/list.html"
	preview, err := app.Inspect("preview", url, "", true)
	if err != nil || len(preview.Entries) != 2 {
		t.Fatalf("%+v: %v", preview, err)
	}
	for _, format := range []string{"mp4", "mp3"} {
		r := Request{URL: url, Folder: dir, Playlist: true, Items: "2", Format: format, Audio: format == "mp3", Quality: "best", Bitrate: "192k"}
		args, err := r.options().Args(ytdlp.Output{ProgressJSON: true})
		if err != nil {
			t.Fatal(err)
		}
		temp, err := app.workspace(format, dir)
		if err != nil {
			t.Fatal(err)
		}
		args = append(args, "-P", "temp:"+temp)
		var progress, filename string
		result, err := stream(t.Context(), command(t.Context(), url, "", args...), func(e map[string]any) {
			if v, ok := e["_percent_str"].(string); ok {
				progress = v
			}
			if v, ok := e["filepath"].(string); ok {
				filename = v
			}
		})
		app.Discard(format)
		if _, statErr := os.Stat(filename); statErr != nil {
			t.Errorf("missing output: %v", statErr)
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
