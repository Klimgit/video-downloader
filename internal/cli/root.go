package cli

import (
	"cmp"
	"fmt"
	"os"
	"os/exec"

	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"video-downloader/internal/ytdlp"
)

var Version = "dev"

func bindClientFlags(f *pflag.FlagSet, c *ytdlp.Client) {
	f.StringVar(&c.Binary, "yt-dlp", "yt-dlp", "yt-dlp executable")
	f.StringVar(&c.FFmpeg, "ffmpeg", "", "FFmpeg executable")
	f.StringVar(&c.Browser, "cookies-from-browser", "", "browser profile for authentication")
	f.StringVar(&c.Cookies, "cookies", "", "Netscape cookies file")
	f.BoolVar(&c.JSON, "json", false, "print JSON records")
	f.BoolVar(&c.Quiet, "quiet", false, "suppress progress")
	f.BoolVar(&c.Verbose, "verbose", false, "show diagnostics")
}

func NewRootCommand() *cobra.Command {
	client := &ytdlp.Client{}
	root := &cobra.Command{
		Use:          "vdl",
		Short:        "Download video and audio with yt-dlp",
		Version:      Version,
		SilenceUsage: true,
		Args:         cobra.NoArgs,
	}
	bindClientFlags(root.PersistentFlags(), client)
	root.MarkFlagsMutuallyExclusive("cookies", "cookies-from-browser")
	root.RunE = func(cmd *cobra.Command, _ []string) error { return runInteractive(cmd, client) }
	root.AddCommand(
		newDownloadCommand(client, ytdlp.Video),
		newDownloadCommand(client, ytdlp.Audio),
		newConfigCommand(),
		newInspectCommand(client, "info"),
		newInspectCommand(client, "formats"),
		newDoctorCommand(client),
		&cobra.Command{Use: "version", Short: "Print version", Run: func(*cobra.Command, []string) { fmt.Println(Version) }},
	)
	return root
}

func runInteractive(cmd *cobra.Command, client *ytdlp.Client) error {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		return cmd.Help()
	}
	url, mode, err := promptSource()
	if err != nil {
		return err
	}
	flags := pflag.NewFlagSet(string(mode), pflag.ContinueOnError)
	req := bindDownloadFlags(flags, mode)
	flags.AddFlagSet(cmd.PersistentFlags())
	if err := configureFlags(string(mode), flags); err != nil {
		return err
	}
	if err := cmd.ValidateFlagGroups(); err != nil {
		return err
	}
	req.URLs = []string{url}
	if err := promptOptions(&req.Options); err != nil {
		return err
	}
	return runDownloads(cmd.Context(), client, *req)
}

func newInspectCommand(c *ytdlp.Client, name string) *cobra.Command {
	cmd := &cobra.Command{
		Use:     name + " URL",
		Short:   "Show media " + name,
		Args:    cobra.ExactArgs(1),
		PreRunE: applyConfig,
	}
	var playlist bool
	cmd.Flags().BoolVarP(&playlist, "playlist", "p", false, "list playlist entries")
	cmd.RunE = func(cmd *cobra.Command, a []string) error {
		args := []string{"--no-playlist", "--playlist-items", "1"}
		if playlist {
			args = []string{"--yes-playlist"}
			if name == "info" {
				args = append(args, "--flat-playlist")
			}
		}
		switch {
		case c.JSON:
			args = append(args, "-J")
		case name == "formats":
			args = append(args, "-F")
		default:
			args = append(args, "--print", "%(playlist_index&{} - |)s%(title)s | %(uploader,channel)s | %(duration_string)s | %(extractor)s")
		}
		return c.Run(cmd.Context(), a[0], args...)
	}
	return cmd
}

func newDoctorCommand(c *ytdlp.Client) *cobra.Command {
	cmd := &cobra.Command{Use: "doctor", PreRunE: applyConfig, Short: "Locate external dependencies"}
	cmd.RunE = func(*cobra.Command, []string) error {
		var missing bool
		for _, bin := range []string{c.Binary, cmp.Or(c.FFmpeg, "ffmpeg"), "ffprobe", "deno"} {
			path, err := exec.LookPath(bin)
			if err != nil {
				missing = true
				fmt.Println(bin, "missing")
			} else {
				fmt.Println(path)
			}
		}
		if missing {
			return fmt.Errorf("missing dependencies")
		}
		return nil
	}
	return cmd
}
