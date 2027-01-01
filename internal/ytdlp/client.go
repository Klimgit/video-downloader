package ytdlp

import (
	"context"
	"os"
	"os/exec"
)

type Client struct {
	Binary, FFmpeg, Browser, Cookies string
	Output
	Verbose bool
}

func (c Client) Command(ctx context.Context, url string, args ...string) *exec.Cmd {
	base := []string{"--ignore-config", "--no-update"}
	for _, p := range [][2]string{{"--ffmpeg-location", c.FFmpeg}, {"--cookies-from-browser", c.Browser}, {"--cookies", c.Cookies}} {
		if p[1] != "" {
			base = append(base, p[0], p[1])
		}
	}
	if c.Verbose {
		base = append(base, "--verbose")
	}
	if c.Quiet {
		base = append(base, "--quiet")
	}
	return exec.CommandContext(ctx, c.Binary, append(append(base, args...), "--", url)...)
}

func (c Client) Run(ctx context.Context, url string, args ...string) error {
	cmd := c.Command(ctx, url, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
