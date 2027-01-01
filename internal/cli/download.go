package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"golang.org/x/sync/errgroup"

	"video-downloader/internal/ytdlp"
)

type DownloadRequest struct {
	URLs        []string
	Options     ytdlp.Options
	Concurrency int
	Batch       string
}

func formatsFor(mode ytdlp.MediaType) []string {
	if mode == ytdlp.Audio {
		return ytdlp.AudioFormats
	}
	return ytdlp.VideoFormats
}

func newDownloadCommand(client *ytdlp.Client, mode ytdlp.MediaType) *cobra.Command {
	name := string(mode)
	cmd := &cobra.Command{
		Use:     name + " [URL ...]",
		Aliases: []string{name[:1]},
		PreRunE: applyConfig,
		Short:   "Download media as " + strings.Join(formatsFor(mode), ", "),
	}
	req := bindDownloadFlags(cmd.Flags(), mode)
	cmd.Flags().BoolVar(&client.ProgressJSON, "progress-json", false, "emit JSON lines for progress and results")
	cmd.RunE = func(cmd *cobra.Command, urls []string) error {
		req.URLs = urls
		return runDownloads(cmd.Context(), client, *req)
	}
	return cmd
}

func bindDownloadFlags(f *pflag.FlagSet, mode ytdlp.MediaType) *DownloadRequest {
	req := &DownloadRequest{Options: ytdlp.DefaultOptions(mode)}
	o := &req.Options
	f.StringVarP(&o.Directory, "output", "o", o.Directory, "output directory")
	f.StringVar(&o.Name, "name", o.Name, "yt-dlp filename template")
	f.StringVarP(&o.Format, "format", "f", o.Format, strings.Join(formatsFor(o.Mode), ", "))
	f.BoolVarP(&o.Playlist.Enabled, "playlist", "p", false, "download the playlist")
	f.StringVar(&o.Playlist.Items, "items", "", "playlist indices, e.g. 1,3,5-10")
	f.StringVar(&req.Batch, "batch", "", "read URLs from file")
	f.IntVar(&req.Concurrency, "concurrency", 1, "parallel input URLs")
	f.BoolVar(&o.Metadata, "metadata", false, "embed metadata")
	f.BoolVar(&o.Thumbnail, "thumbnail", false, "save thumbnail")
	f.BoolVar(&o.Overwrite, "overwrite", false, "replace existing files")
	f.StringVar(&o.Archive, "archive", "", "yt-dlp download history file")
	f.StringVar(&o.Limit, "limit-rate", "", "rate per process, e.g. 2M")
	f.IntVar(&o.Retries, "retries", o.Retries, "HTTP retries")
	if o.Mode == ytdlp.Audio {
		f.StringVarP(&o.Audio.Bitrate, "bitrate", "b", o.Audio.Bitrate, "audio bitrate")
	} else {
		f.StringVarP(&o.Video.Quality, "quality", "q", o.Video.Quality, "best, worst, 720p, 1080p, 4k, 8k")
		f.BoolVar(&o.Video.Strict, "strict-quality", false, "require exact resolution")
		f.BoolVar(&o.Video.Recode, "recode", false, "convert instead of remuxing")
		f.StringVar(&o.Video.Codec, "codec", "", "source codec: "+strings.Join(ytdlp.Codecs(), ", "))
		f.StringVar(&o.Video.Subtitles, "subtitles", "", "subtitle languages, e.g. ru,en")
		f.BoolVar(&o.Video.EmbedSubs, "embed-subs", false, "embed subtitles")
	}
	return req
}

func readBatch(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var urls []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			urls = append(urls, line)
		}
	}
	return urls, scanner.Err()
}

func (req DownloadRequest) args(output ytdlp.Output) ([]string, error) {
	if req.Concurrency < 1 {
		return nil, errors.New("--concurrency must be positive")
	}
	return req.Options.Args(output)
}

func runDownloads(ctx context.Context, client *ytdlp.Client, req DownloadRequest) error {
	urls := req.URLs
	if req.Batch != "" {
		batch, err := readBatch(req.Batch)
		if err != nil {
			return err
		}
		urls = append(urls, batch...)
	}
	if len(urls) == 0 {
		return errors.New("provide a URL or --batch file")
	}
	args, err := req.args(client.Output)
	if err != nil {
		return err
	}
	var group errgroup.Group
	if !filepath.IsLocal(req.Options.Name) || strings.HasPrefix(req.Options.Name, "~") {
		req.Concurrency = 1
	}
	group.SetLimit(req.Concurrency)
	var failedCount atomic.Int64
	for i, url := range urls {
		if ctx.Err() != nil {
			break
		}
		group.Go(func() error {
			err := req.download(ctx, client, i+1, url, args)
			if err != nil {
				failedCount.Add(1)
				return fmt.Errorf("input %d: %w", i+1, err)
			}
			return nil
		})
	}
	err = group.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if len(urls) > 1 && !client.Quiet {
		fmt.Fprintf(os.Stderr, "%d inputs, %d failed\n", len(urls), failedCount.Load())
	}
	return err
}

func (req DownloadRequest) download(ctx context.Context, client *ytdlp.Client, index int, url string, args []string) error {
	if req.Concurrency > 1 {
		dir, err := ytdlp.TempDir(req.Options.Directory)
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		args = append(slices.Clip(args), "-P", "temp:"+dir)
	}
	if !client.ProgressJSON {
		return client.Run(ctx, url, args...)
	}
	cmd := client.Command(ctx, url, args...)
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	err = writeProgress(os.Stdout, stdout, index)
	if err != nil {
		stdout.Close()
		cmd.Process.Kill()
	}
	return errors.Join(err, cmd.Wait())
}

func writeProgress(dst io.Writer, src io.Reader, index int) error {
	decoder, encoder := json.NewDecoder(src), json.NewEncoder(dst)
	for {
		event := make(map[string]any)
		if err := decoder.Decode(&event); err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		if event == nil {
			return errors.New("expected a JSON progress object")
		}
		event["input_index"] = index
		if err := encoder.Encode(event); err != nil {
			return err
		}
	}
}
