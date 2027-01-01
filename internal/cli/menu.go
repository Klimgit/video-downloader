package cli

import (
	"strings"

	"github.com/charmbracelet/huh"

	"video-downloader/internal/ytdlp"
)

func promptSource() (string, ytdlp.MediaType, error) {
	var url string
	var mode ytdlp.MediaType
	err := huh.NewForm(huh.NewGroup(
		huh.NewInput().Title("URL").Value(&url),
		huh.NewSelect[ytdlp.MediaType]().Title("Download").Options(
			huh.NewOption("Video", ytdlp.Video), huh.NewOption("Audio", ytdlp.Audio),
		).Value(&mode),
	)).Run()
	return strings.TrimSpace(url), mode, err
}

func promptOptions(o *ytdlp.Options) error {
	var fields []huh.Field
	if o.Mode == ytdlp.Video {
		qualities := huh.NewOptions("best", "8k", "4k", "1440p", "1080p", "720p", "480p", "360p", "worst")
		fields = append(fields, huh.NewSelect[string]().Title("Quality").Options(qualities...).Value(&o.Video.Quality))
	}
	fields = append(fields,
		huh.NewSelect[string]().Title("Format").Options(huh.NewOptions(formatsFor(o.Mode)...)...).Value(&o.Format),
		huh.NewConfirm().Title("Playlist?").Value(&o.Playlist.Enabled),
	)
	if err := huh.NewForm(huh.NewGroup(fields...)).Run(); err != nil {
		return err
	}
	if !o.Playlist.Enabled {
		o.Playlist.Items = ""
		return nil
	}
	return huh.NewInput().Title("Items (empty for all)").Placeholder("1,3,5-10").Value(&o.Playlist.Items).Run()
}
