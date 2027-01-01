package desktop

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"video-downloader/internal/ytdlp"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
)

type Entry struct {
	Title    string  `json:"title"`
	Index    int     `json:"playlist_index"`
	Duration float64 `json:"duration"`
}

type Preview struct {
	Title     string   `json:"title"`
	Author    string   `json:"uploader"`
	Thumbnail string   `json:"thumbnail"`
	Duration  float64  `json:"duration"`
	Entries   []*Entry `json:"entries"`
	Qualities []string `json:"qualities"`
	Bytes     int64    `json:"bytes"`
	Estimated bool     `json:"estimated"`
}

func command(ctx context.Context, source, browser string, args ...string) *exec.Cmd {
	client := ytdlp.Client{Binary: "yt-dlp", Browser: browser}
	cmd := client.Command(ctx, source, args...)
	cmd.WaitDelay = 2 * time.Second
	processGroup(cmd)
	return cmd
}

func failure(ctx context.Context, err error, stderr string) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err == nil {
		return nil
	}
	lines := strings.Split(strings.TrimSpace(stderr), "\n")
	for _, line := range slices.Backward(lines) {
		if strings.Contains(line, "ERROR:") {
			return errors.New(strings.TrimSpace(strings.TrimPrefix(line, "ERROR:")))
		}
	}
	return err
}

func (a *App) Inspect(id, source, browser string, playlist bool, format, quality string) (Preview, error) {
	ctx, done, err := a.begin(id, source)
	if err != nil {
		return Preview{}, err
	}
	defer done()
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	args := []string{"-J", "--flat-playlist", "--no-warnings", "--retries", "1"}
	args = append(args, ytdlp.PlaylistOptions{Enabled: playlist}.Args()...)
	if !playlist {
		opts := ytdlp.DefaultOptions(ytdlp.Video)
		opts.Format, opts.Video.Quality = format, quality
		if format == "audio" {
			opts = ytdlp.DefaultOptions(ytdlp.Audio)
		}
		media, err := opts.MediaArgs()
		if err != nil {
			return Preview{}, err
		}
		args = append(args, "--ignore-no-formats-error")
		args = append(args, media...)
	}
	cmd := command(ctx, source, browser, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return Preview{}, failure(ctx, err, stderr.String())
	}
	return parsePreview(ctx, data)
}

type previewStream struct {
	URL      string            `json:"url"`
	Protocol string            `json:"protocol"`
	Headers  map[string]string `json:"http_headers"`
	Size     int64             `json:"filesize"`
	Approx   float64           `json:"filesize_approx"`
	Bitrate  float64           `json:"tbr"`
	Streams  []previewStream   `json:"requested_formats"`
}

// Only probe direct media streams. A manifest's Content-Length is not the media size.
func (s previewStream) remoteSize(ctx context.Context) int64 {
	if s.Protocol != "https" && s.Protocol != "http" {
		return 0
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, s.URL, nil)
	if err != nil {
		return 0
	}
	for _, key := range []string{"User-Agent", "Referer", "Origin"} {
		if value := s.Headers[key]; value != "" {
			req.Header.Set(key, value)
		}
	}
	req.Header.Set("Range", "bytes=0-0")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0
	}
	defer resp.Body.Close()
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/") {
		return 0
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return resp.ContentLength
	case http.StatusPartialContent:
		if total, ok := strings.CutPrefix(resp.Header.Get("Content-Range"), "bytes 0-0/"); ok {
			n, _ := strconv.ParseInt(total, 10, 64)
			return n
		}
	}
	return 0
}

func (s previewStream) size(ctx context.Context, duration float64) (int64, bool) {
	if s.Size > 0 {
		return s.Size, false
	}
	if len(s.Streams) > 0 {
		var total int64
		for _, stream := range s.Streams {
			size, _ := stream.size(ctx, duration)
			if size == 0 {
				return 0, false
			}
			total += size
		}
		return total, true
	}
	if n := s.remoteSize(ctx); n > 0 {
		return n, false
	}
	if s.Approx > 0 {
		return int64(s.Approx), true
	}
	return int64(s.Bitrate * duration * 1000 / 8), true
}

func parsePreview(ctx context.Context, data []byte) (Preview, error) {
	var raw struct {
		Preview
		previewStream
		Downloads []previewStream `json:"requested_downloads"`
		Formats   []struct {
			Width, Height int
			Vcodec        string
		}
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Preview{}, err
	}
	selected := raw.previewStream
	if len(raw.Downloads) == 1 {
		selected = raw.Downloads[0]
	}
	probe, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	raw.Bytes, raw.Estimated = selected.size(probe, raw.Duration)
	var sizes []int
	for _, f := range raw.Formats {
		n := min(f.Width, f.Height)
		if n > 0 && f.Vcodec != "none" && !slices.Contains(sizes, n) {
			sizes = append(sizes, n)
		}
	}
	slices.Sort(sizes)
	for _, n := range slices.Backward(sizes) {
		raw.Qualities = append(raw.Qualities, strconv.Itoa(n)+"p")
	}
	for i, entry := range raw.Entries {
		if entry != nil && entry.Index == 0 {
			entry.Index = i + 1
		}
	}
	return raw.Preview, nil
}

type Request struct {
	ID, URL, Folder, Browser                     string
	Audio, Playlist, Metadata, Thumbnail, Recode bool
	Format, Quality, Bitrate, Items, Subtitles   string
}

func (r Request) options() ytdlp.Options {
	mode := ytdlp.Video
	if r.Audio {
		mode = ytdlp.Audio
	}
	o := ytdlp.DefaultOptions(mode)
	o.Retries = 10
	o.Directory, o.Format = r.Folder, r.Format
	o.Metadata, o.Thumbnail = r.Metadata, r.Thumbnail
	o.Playlist = ytdlp.PlaylistOptions{Enabled: r.Playlist, Items: r.Items}
	if r.Audio {
		o.Audio.Bitrate = r.Bitrate
	} else {
		o.Video.Quality, o.Video.Subtitles, o.Video.Recode = r.Quality, r.Subtitles, r.Recode
	}
	return o
}

type Result struct {
	Folder string
	Count  int
	Bytes  int64
}

func preventIdleSleep(ctx context.Context) func() {
	if runtime.GOOS != "darwin" {
		return func() {}
	}
	guard := exec.CommandContext(ctx, "/usr/bin/caffeinate", "-i", "-w", strconv.Itoa(os.Getpid()))
	if guard.Start() != nil {
		return func() {}
	}
	return func() {
		guard.Process.Kill()
		guard.Wait()
	}
}

func (r Request) downloadArgs() ([]string, error) {
	args, err := r.options().Args(ytdlp.Output{ProgressJSON: true})
	if err != nil {
		return nil, err
	}
	return append(args, "--retry-sleep", "http:exp=1:30", "--retry-sleep", "fragment:exp=1:30"), nil
}

func (a *App) Download(r Request) (result Result, err error) {
	ctx, done, err := a.begin(r.ID, r.URL)
	if err != nil {
		return Result{}, err
	}
	defer func() {
		done()
		if err == nil {
			a.Discard(r.ID)
		}
	}()
	args, err := r.downloadArgs()
	if err != nil {
		return Result{}, err
	}
	temp, err := a.workspace(r.ID, r.Folder)
	if err != nil {
		return Result{}, err
	}
	cmd := command(ctx, r.URL, r.Browser, append(args, "-P", "temp:"+temp)...)
	defer preventIdleSleep(ctx)()
	return stream(ctx, cmd, func(event map[string]any) { wr.EventsEmit(a.ctx, "progress:"+r.ID, event) })
}

func stream(ctx context.Context, cmd *exec.Cmd, emit func(map[string]any)) (Result, error) {
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return Result{}, err
	}
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}
	var result Result
	knownSize := true
	lines := bufio.NewScanner(stdout)
	lines.Buffer(nil, 1024*1024)
	for lines.Scan() {
		var event map[string]any
		if json.Unmarshal(lines.Bytes(), &event) != nil {
			continue
		}
		if path, ok := event["filepath"].(string); ok {
			result.Folder = filepath.Dir(path)
			result.Count++
			if info, err := os.Stat(path); err == nil {
				result.Bytes += info.Size()
			} else {
				knownSize = false
			}
		}
		emit(event)
	}
	if lines.Err() != nil {
		stdout.Close()
	}
	if err := cmd.Wait(); err != nil {
		return result, failure(ctx, err, stderr.String())
	}
	if err := lines.Err(); err != nil {
		return result, err
	}
	if result.Count == 0 {
		return result, errors.New("Нет доступных файлов. Проверьте ссылку и выбор элементов.")
	}
	if !knownSize {
		result.Bytes = 0
	}
	return result, nil
}
