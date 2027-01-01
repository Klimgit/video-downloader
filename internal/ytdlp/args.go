package ytdlp

import (
	"errors"
	"strconv"
	"strings"
)

type Output struct {
	JSON         bool
	ProgressJSON bool
	Quiet        bool
}

const extension = ".%(ext)s"

func (o Options) validateOutput() error {
	if !strings.HasSuffix(o.Name, extension) {
		return errors.New("--name must end in " + extension)
	}
	if !o.Playlist.Enabled && o.Playlist.Items != "" {
		return errors.New("--items requires --playlist")
	}
	if o.Retries < 0 {
		return errors.New("retries must be nonnegative")
	}
	return nil
}

func (o Options) outputTemplate() string {
	name := strings.TrimSuffix(o.Name, extension) + " [" + o.Format + "]" + extension
	if o.Playlist.Enabled {
		return "%(playlist_title,playlist|Playlist)s/%(playlist_index)03d - " + name
	}
	return name
}

func (p PlaylistOptions) Args() []string {
	if !p.Enabled {
		return []string{"--no-playlist", "--playlist-items", "1"}
	}
	if p.Items != "" {
		return []string{"--yes-playlist", "--playlist-items", p.Items}
	}
	return []string{"--yes-playlist"}
}

func (o Options) Args(output Output) ([]string, error) {
	if err := o.validateOutput(); err != nil {
		return nil, err
	}
	args, err := o.MediaArgs()
	if err != nil {
		return nil, err
	}
	args = append(args, o.Playlist.Args()...)
	args = append(args, "--retries", strconv.Itoa(o.Retries), "-P", o.Directory, "-o", o.outputTemplate())
	if o.Overwrite {
		args = append(args, "--force-overwrites")
	} else {
		args = append(args, "--no-overwrites")
	}
	if o.Metadata {
		args = append(args, "--embed-metadata")
	}
	if o.Thumbnail {
		args = append(args, "--write-thumbnail")
	}
	if o.Video.Subtitles != "" {
		args = append(args, "--write-subs", "--sub-langs", o.Video.Subtitles)
	}
	if o.Video.EmbedSubs {
		args = append(args, "--embed-subs")
	}
	if o.Limit != "" {
		args = append(args, "--limit-rate", o.Limit)
	}
	if o.Archive != "" {
		args = append(args, "--download-archive", o.Archive)
	}
	if o.Mode == Video && o.Video.Quality != "best" && !output.JSON && !output.ProgressJSON && !output.Quiet {
		args = append(args, "--no-simulate", "--no-quiet", "--print", "before_dl:Selected %(resolution)s (%(format_id)s)")
	}
	if output.JSON || output.ProgressJSON {
		args = append(args, "--no-simulate", "--print", "after_move:%(.{id,title,filepath,extractor})j")
	}
	if output.ProgressJSON {
		args = append(args, "--progress", "--newline", "--no-colors",
			"--print", "before_dl:%(.{title,playlist_index,playlist_count,filesize,filesize_approx,format_id})j",
			"--progress-template", "download:%(progress.{_percent_str,_speed_str,_eta_str,total_bytes,total_bytes_estimate})j")
	}
	return args, nil
}
