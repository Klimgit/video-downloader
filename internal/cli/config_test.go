package cli

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func execute(t *testing.T, args ...string) error {
	t.Helper()
	cmd := NewRootCommand()
	cmd.SetArgs(args)
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	return cmd.ExecuteContext(t.Context())
}

func TestConfigPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "relative")
	if _, err := configPath(); err == nil {
		t.Fatal("accepted relative config path")
	}
	if runtime.GOOS == "windows" {
		return
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "")
	if _, err := configPath(); err == nil {
		t.Fatal("expected missing home error")
	}
}

func TestConfigCommands(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := execute(t, "config", "init"); err != nil {
		t.Fatal(err)
	}
	path, err := configPath()
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"init"}, {"show", "extra"}, {"path", "extra"}, {"set", "audio.format"},
		{"set", "d.quality", "720p"}, {"set", "a.bitrate", "128k"},
		{"set", "common.format", "mp4"}, {"set", "download.quality", "banana"},
		{"set", "download.codec", "unknown"}, {"set", "audio.format", "mp4"},
		{"set", "common.concurrency", "0"}, {"set", "common.retries", "-1"},
	} {
		if err := execute(t, append([]string{"config"}, args...)...); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("invalid command changed config: %v", err)
	}
	if err := execute(t, "config", "set", "download.quality", "720p"); err != nil {
		t.Fatal(err)
	}
	cfg, err := readConfig(path)
	if err != nil || cfg["download"]["quality"] != "720p" {
		t.Fatalf("saved config: %v %v", cfg, err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected config files: %v %v", entries, err)
	}
}

func TestConfigPriority(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("VDL_FORMAT", "mkv")
	t.Setenv("VDL_OUTPUT", "env")
	if err := execute(t, "config", "set", "download.quality", "720p"); err != nil {
		t.Fatal(err)
	}
	cmd, _, err := NewRootCommand().Find([]string{"d"})
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.ParseFlags([]string{"-o", "cli"}); err != nil {
		t.Fatal(err)
	}
	if err := applyConfig(cmd, nil); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"output": "cli", "format": "mkv", "quality": "720p"} {
		if got := cmd.Flag(key).Value.String(); got != want {
			t.Errorf("%s: got %q, want %q", key, got, want)
		}
	}
}
