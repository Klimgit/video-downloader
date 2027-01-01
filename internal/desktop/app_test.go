package desktop

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestBundledToolsTakePriority(t *testing.T) {
	root := t.TempDir()
	app, tools, system := root, filepath.Join(root, "tools"), filepath.Join(root, "system")
	ext := ""
	if runtime.GOOS == "darwin" {
		app = filepath.Join(root, "VDL.app", "Contents", "MacOS")
		tools = filepath.Join(root, "VDL.app", "Contents", "Helpers")
	} else if runtime.GOOS == "windows" {
		ext = ".exe"
	}
	for _, dir := range []string{tools, system} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		for _, tool := range []string{"yt-dlp", "ffmpeg", "ffprobe", "deno"} {
			if err := os.WriteFile(filepath.Join(dir, tool+ext), nil, 0755); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("PATH", system)
	configurePath(filepath.Join(app, "VDL"+ext))
	for _, tool := range []string{"yt-dlp", "ffmpeg", "ffprobe", "deno"} {
		path, err := exec.LookPath(tool)
		if err != nil || path != filepath.Join(tools, tool+ext) {
			t.Fatalf("%s: got %q: %v", tool, path, err)
		}
	}
}
