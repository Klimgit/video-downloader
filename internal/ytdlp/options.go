package ytdlp

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var (
	VideoFormats = []string{"mp4", "mkv", "webm", "auto"}
	AudioFormats = []string{"mp3", "m4a", "opus", "aac", "wav", "flac", "original"}
)

type MediaType string

const (
	Video MediaType = "download"
	Audio MediaType = "audio"
)

type VideoOptions struct {
	Quality   string
	Codec     string
	Strict    bool
	Recode    bool
	Subtitles string
	EmbedSubs bool
}

type AudioOptions struct {
	Bitrate string
}

type PlaylistOptions struct {
	Enabled bool
	Items   string
}

type Options struct {
	Mode     MediaType
	Format   string
	Video    VideoOptions
	Audio    AudioOptions
	Playlist PlaylistOptions

	Directory string
	Name      string
	Overwrite bool
	Metadata  bool
	Thumbnail bool

	Archive string
	Limit   string
	Retries int
}

func DefaultOptions(mode MediaType) Options {
	o := Options{
		Mode:      mode,
		Directory: ".",
		Name:      "%(title)s [%(id)s].%(ext)s",
		Retries:   3,
	}
	if mode == Audio {
		o.Format = "mp3"
		o.Audio.Bitrate = "192k"
	} else {
		o.Format = "mp4"
		o.Video.Quality = "best"
	}
	return o
}

var codecPrefixes = map[string]string{
	"h264": "avc",
	"h265": "hev",
	"av1":  "av01",
	"vp9":  "vp9",
}

func codecFilter(codec string) (string, error) {
	if codec == "" {
		return "", nil
	}
	prefix, ok := codecPrefixes[codec]
	if !ok {
		return "", fmt.Errorf("unsupported codec %q", codec)
	}
	return "[vcodec^=" + prefix + "]", nil
}

func Codecs() []string { return slices.Sorted(maps.Keys(codecPrefixes)) }

var bitratePattern = regexp.MustCompile(`^[1-9][0-9]{0,3}k$`)

func UsesBitrate(format string) bool {
	return format != "original" && format != "wav" && format != "flac"
}

func (o Options) audioArgs() ([]string, error) {
	if !slices.Contains(AudioFormats, o.Format) {
		return nil, fmt.Errorf("unsupported audio format %q", o.Format)
	}
	args := []string{"-f", "ba/b", "-x"}
	if o.Format == "original" {
		return args, nil
	}
	args = append(args, "--audio-format", o.Format)
	if !UsesBitrate(o.Format) {
		return args, nil
	}
	if !bitratePattern.MatchString(o.Audio.Bitrate) {
		return nil, fmt.Errorf("expected bitrate like 192k")
	}
	return append(args, "--audio-quality", o.Audio.Bitrate), nil
}

func (o Options) MediaArgs() ([]string, error) {
	switch o.Mode {
	case Audio:
		if o.Video != (VideoOptions{}) {
			return nil, fmt.Errorf("video options require video mode")
		}
		return o.audioArgs()
	case Video:
		if o.Audio != (AudioOptions{}) {
			return nil, fmt.Errorf("audio options require audio mode")
		}
	default:
		return nil, fmt.Errorf("unknown media type %q", o.Mode)
	}
	filter, err := codecFilter(o.Video.Codec)
	if err != nil {
		return nil, err
	}
	var formatSort string
	if !slices.Contains(VideoFormats, o.Format) {
		return nil, fmt.Errorf("unsupported video format %q", o.Format)
	}
	switch o.Format {
	case "mp4":
		formatSort = "vcodec:h264,acodec:aac"
	case "webm":
		formatSort = "vcodec:vp9,acodec:opus"
	}
	selector, err := videoSelector(o.Video.Quality, filter, o.Video.Strict)
	if err != nil {
		return nil, err
	}
	args := []string{"-f", selector}
	if formatSort != "" {
		args = append(args, "-S", "res,fps,"+formatSort)
	}
	if o.Format != "auto" {
		mode := "--remux-video"
		if o.Video.Recode {
			mode = "--recode-video"
		} else {
			args = append(args, "--merge-output-format", o.Format)
		}
		args = append(args, mode, o.Format)
	}
	return args, nil
}

func videoSelector(quality, codec string, strict bool) (string, error) {
	streams := func(filter string) string {
		return "bv" + codec + filter + "+ba/b" + codec + filter + "/bv" + codec + filter
	}
	switch quality {
	case "best", "worst":
		if strict {
			return "", fmt.Errorf("--strict-quality requires a resolution")
		}
		if quality == "worst" {
			return "w" + codec + "/wv" + codec + "+wa/wv" + codec, nil
		}
		return streams(""), nil
	case "4k":
		quality = "2160"
	case "8k":
		quality = "4320"
	}
	n, err := strconv.Atoi(strings.TrimSuffix(quality, "p"))
	if err != nil || n <= 0 {
		return "", fmt.Errorf("invalid quality %q", quality)
	}

	if strict {
		return streams(fmt.Sprintf("[height=%d][width>=%d]", n, n)) + "/" + streams(fmt.Sprintf("[width=%d][height>=%d]", n, n)), nil
	}

	return strings.Join([]string{
		streams(fmt.Sprintf("[aspect_ratio<1][width<=%d]", n)),
		streams(fmt.Sprintf("[height<=%d]", n)),
		streams(fmt.Sprintf("[width<=%d]", n)),
		streams("[height<=?0][width<=?0]"),
	}, "/"), nil
}
