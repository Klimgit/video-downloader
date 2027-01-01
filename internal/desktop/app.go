package desktop

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	wr "github.com/wailsapp/wails/v2/pkg/runtime"

	"video-downloader/internal/ytdlp"
)

type App struct {
	ctx     context.Context
	mu      sync.Mutex
	jobs    map[string]context.CancelFunc
	work    map[string]string
	closing bool
	running sync.WaitGroup
}

func New() *App {
	return &App{jobs: make(map[string]context.CancelFunc), work: make(map[string]string)}
}

func Start(app *App, ctx context.Context) {
	app.ctx = ctx
	executable, err := os.Executable()
	if err == nil {
		configurePath(executable)
	}
}

func configurePath(executable string) {
	dir := filepath.Dir(executable)
	paths := []string{filepath.Join(dir, "tools")}
	if runtime.GOOS == "darwin" {
		paths[0] = filepath.Join(dir, "..", "Helpers")
		// Finder does not inherit the shell's Homebrew paths.
		paths = append(paths, "/opt/homebrew/bin", "/usr/local/bin")
		if home, err := os.UserHomeDir(); err == nil {
			paths = append(paths, filepath.Join(home, ".local/bin"))
		}
	}
	paths = append(paths, filepath.SplitList(os.Getenv("PATH"))...)
	os.Setenv("PATH", strings.Join(paths, string(os.PathListSeparator)))
}

type Defaults struct {
	Folder                                     string
	VideoFormats, AudioFormats, Missing        []string
	VideoFormat, AudioFormat, Quality, Bitrate string
	BitrateFormats                             []string
}

func (a *App) Defaults() Defaults {
	home, _ := os.UserHomeDir()
	video, audio := ytdlp.DefaultOptions(ytdlp.Video), ytdlp.DefaultOptions(ytdlp.Audio)
	d := Defaults{
		Folder: filepath.Join(home, "Downloads"), Missing: []string{},
		VideoFormats: ytdlp.VideoFormats, AudioFormats: ytdlp.AudioFormats,
		VideoFormat: video.Format, AudioFormat: audio.Format,
		Quality: video.Video.Quality, Bitrate: audio.Audio.Bitrate,
	}
	for _, format := range d.AudioFormats {
		if ytdlp.UsesBitrate(format) {
			d.BitrateFormats = append(d.BitrateFormats, format)
		}
	}
	for _, tool := range []string{"yt-dlp", "ffmpeg", "ffprobe", "deno"} {
		if _, err := exec.LookPath(tool); err != nil {
			d.Missing = append(d.Missing, tool)
		}
	}
	return d
}

func (a *App) ChooseFolder(folder string) (string, error) {
	if _, err := os.Stat(folder); err != nil {
		folder = ""
	}
	return wr.OpenDirectoryDialog(a.ctx, wr.OpenDialogOptions{Title: "Выберите папку для загрузок", DefaultDirectory: folder, CanCreateDirectories: true})
}

func (a *App) ShowFolder(folder string) error {
	info, err := os.Stat(folder)
	if err != nil || !info.IsDir() || !filepath.IsAbs(folder) {
		return errors.New("Папка недоступна")
	}
	tool := map[string]string{"darwin": "open", "windows": "explorer"}[runtime.GOOS]
	if tool == "" {
		tool = "xdg-open"
	}
	return exec.Command(tool, folder).Run()
}

func (a *App) begin(id, source string) (context.Context, func(), error) {
	link, err := url.Parse(source)
	if err != nil || link.Hostname() == "" || (link.Scheme != "https" && link.Scheme != "http") {
		return nil, nil, errors.New("Нужна ссылка HTTP или HTTPS")
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.closing {
		return nil, nil, context.Canceled
	}
	if _, exists := a.jobs[id]; exists {
		return nil, nil, fmt.Errorf("Задача уже запущена")
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.running.Add(1)
	a.jobs[id] = cancel
	return ctx, func() {
		cancel()
		a.mu.Lock()
		delete(a.jobs, id)
		a.mu.Unlock()
		a.running.Done()
	}, nil
}

func (a *App) Cancel(id string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if cancel := a.jobs[id]; cancel != nil {
		cancel()
	}
}

func (a *App) workspace(id, folder string) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if path := a.work[id]; path != "" {
		return path, nil
	}
	path, err := ytdlp.TempDir(folder)
	if err == nil {
		a.work[id] = path
	}
	return path, err
}

func (a *App) Discard(id string) {
	a.mu.Lock()
	path := a.work[id]
	if a.jobs[id] != nil || path == "" {
		a.mu.Unlock()
		return
	}
	delete(a.work, id)
	a.mu.Unlock()
	os.RemoveAll(path)
}

func Shutdown(a *App) {
	a.mu.Lock()
	a.closing = true
	for _, cancel := range a.jobs {
		cancel()
	}
	a.mu.Unlock()
	a.running.Wait()
	a.mu.Lock()
	defer a.mu.Unlock()
	for id, path := range a.work {
		os.RemoveAll(path)
		delete(a.work, id)
	}
}
