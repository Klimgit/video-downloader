package desktop

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"
	"video-downloader/internal/ytdlp"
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

func (a *App) Inspect(id, source, browser string, playlist bool) (Preview, error) {
	ctx, done, err := a.begin(id, source)
	if err != nil {
		return Preview{}, err
	}
	defer done()
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()
	args := []string{"-J", "--flat-playlist", "--no-warnings", "--retries", "1"}
	args = append(args, ytdlp.PlaylistOptions{Enabled: playlist}.Args()...)
	cmd := command(ctx, source, browser, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	data, err := cmd.Output()
	if err != nil {
		return Preview{}, failure(ctx, err, stderr.String())
	}
	return parsePreview(data)
}

func parsePreview(data []byte) (Preview, error) {
	var raw struct {
		Preview
		Formats []struct {
			Width, Height int
			Vcodec        string
		}
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return Preview{}, err
	}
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
}

func (a *App) Download(r Request) (Result, error) {
	ctx, done, err := a.begin(r.ID, r.URL)
	if err != nil {
		return Result{}, err
	}
	defer func() {
		cancelled := ctx.Err() != nil
		done()
		if !cancelled {
			a.Discard(r.ID)
		}
	}()
	args, err := r.options().Args(ytdlp.Output{ProgressJSON: true})
	if err != nil {
		return Result{}, err
	}
	temp, err := a.workspace(r.ID, r.Folder)
	if err != nil {
		return Result{}, err
	}
	cmd := command(ctx, r.URL, r.Browser, append(args, "-P", "temp:"+temp)...)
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
	return result, nil
}
