package ytdlp

import (
	"slices"
	"strings"
	"testing"
)

func TestAudioBitrate(t *testing.T) {
	opts := DefaultOptions(Audio)
	opts.Audio.Bitrate = "invalid"
	for _, format := range []string{"wav", "flac", "original"} {
		opts.Format = format
		args, err := opts.Args(Output{})
		if err != nil || slices.Contains(args, "--audio-quality") {
			t.Errorf("%s: %v %v", format, args, err)
		}
	}
	opts.Format = "mp3"
	if _, err := opts.Args(Output{}); err == nil {
		t.Fatal("accepted invalid MP3 bitrate")
	}
	opts.Audio.Bitrate = "320k"
	args, err := opts.Args(Output{})
	if err != nil || !strings.Contains(strings.Join(args, " "), "--audio-quality 320k") {
		t.Fatalf("%v %v", args, err)
	}
}

func TestVideoArgs(t *testing.T) {
	opts := DefaultOptions(Video)
	opts.Video.Quality = "1080p"
	opts.Video.Codec = "h264"
	opts.Playlist.Items = "2-4"
	if _, err := opts.Args(Output{}); err == nil {
		t.Fatal("accepted items outside playlist")
	}
	opts.Playlist.Enabled = true
	args, err := opts.Args(Output{JSON: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"[vcodec^=avc]", "[width<=1080]", "[height<=1080]", "--yes-playlist --playlist-items 2-4", "after_move:"} {
		if !strings.Contains(strings.Join(args, " "), part) {
			t.Errorf("missing %s", part)
		}
	}
	opts.Audio.Bitrate = "192k"
	if _, err := opts.Args(Output{}); err == nil {
		t.Fatal("accepted mixed media options")
	}
}
