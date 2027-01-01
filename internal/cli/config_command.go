package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.yaml.in/yaml/v3"

	"video-downloader/internal/ytdlp"
)

func newConfigCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "config", Short: "Manage YAML settings"}
	cmd.AddCommand(
		&cobra.Command{Use: "path", Short: "Print the config path", Args: cobra.NoArgs, RunE: showPath},
		&cobra.Command{Use: "init", Short: "Create a default config", Args: cobra.NoArgs, RunE: initConfig},
		&cobra.Command{Use: "show", Short: "Print saved settings", Args: cobra.NoArgs, RunE: showConfig},
		&cobra.Command{Use: "set SECTION.FLAG VALUE", Short: "Save one setting", Args: cobra.ExactArgs(2), RunE: setConfig},
	)
	return cmd
}

func showPath(cmd *cobra.Command, _ []string) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), path)
	return nil
}

func initConfig(_ *cobra.Command, _ []string) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	if _, err := os.Lstat(path); err == nil {
		return fmt.Errorf("%s already exists", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return writeConfig(path, defaultConfig())
}

func showConfig(cmd *cobra.Command, _ []string) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := readConfig(path)
	if err != nil {
		return err
	}
	return yaml.NewEncoder(cmd.OutOrStdout()).Encode(cfg)
}

func setConfig(_ *cobra.Command, args []string) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := readConfig(path)
	if err != nil {
		return err
	}
	section, key, _ := strings.Cut(args[0], ".")
	if cfg[section] == nil {
		cfg[section] = map[string]string{}
	}
	cfg[section][key] = args[1]
	if err := cfg.validateSetting(section, key); err != nil {
		return fmt.Errorf("%s: %w", args[0], err)
	}
	return writeConfig(path, cfg)
}

func (cfg config) validateSetting(section, key string) error {
	switch section {
	case "common":
		if key == "format" {
			return errors.New("use download.format or audio.format")
		}
		if err := cfg.validateDownload(ytdlp.Video, key); err != nil {
			return err
		}
		return cfg.validateDownload(ytdlp.Audio, key)
	case "download", "audio":
		return cfg.validateDownload(ytdlp.MediaType(section), key)
	case "info", "formats", "doctor":
		flags := pflag.NewFlagSet(section, pflag.ContinueOnError)
		bindClientFlags(flags, &ytdlp.Client{})
		if section != "doctor" {
			flags.Bool("playlist", false, "")
		}
		return flags.Set(key, cfg[section][key])
	default:
		return fmt.Errorf("unknown section %q", section)
	}
}

func (cfg config) validateDownload(mode ytdlp.MediaType, key string) error {
	flags := pflag.NewFlagSet(string(mode), pflag.ContinueOnError)
	bindClientFlags(flags, &ytdlp.Client{})
	req := bindDownloadFlags(flags, mode)
	if flags.Lookup(key) == nil {
		return fmt.Errorf("unknown %s setting %q", mode, key)
	}
	for _, section := range []string{"common", string(mode)} {
		for name, value := range cfg[section] {
			if err := flags.Set(name, value); err != nil {
				return err
			}
		}
	}
	_, err := req.args(ytdlp.Output{})
	return err
}
