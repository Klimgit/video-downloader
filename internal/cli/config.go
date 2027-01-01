package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.yaml.in/yaml/v3"

	"video-downloader/internal/ytdlp"
)

type config map[string]map[string]string

func defaultConfig() config {
	video := ytdlp.DefaultOptions(ytdlp.Video)
	audio := ytdlp.DefaultOptions(ytdlp.Audio)
	return config{
		"common":   {"output": video.Directory},
		"download": {"quality": video.Video.Quality, "format": video.Format},
		"audio":    {"format": audio.Format, "bitrate": audio.Audio.Bitrate},
	}
}

func configPath() (string, error) {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		var err error
		dir, err = os.UserConfigDir()
		if err != nil {
			return "", err
		}
	}
	if !filepath.IsAbs(dir) {
		return "", fmt.Errorf("config directory must be absolute: %q", dir)
	}
	return filepath.Join(dir, "vdl", "config.yaml"), nil
}

func readConfig(path string) (config, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var cfg config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg == nil {
		cfg = config{}
	}
	return cfg, nil
}

func writeConfig(path string, cfg config) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".config-*.yaml")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}

func applyConfig(cmd *cobra.Command, _ []string) error {
	return configureFlags(cmd.Name(), cmd.Flags())
}

func configureFlags(section string, flags *pflag.FlagSet) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	cfg, err := readConfig(path)
	if err != nil {
		return err
	}
	flags.VisitAll(func(f *pflag.Flag) {
		if f.Changed || err != nil || f.Name == "help" {
			return
		}
		key := "VDL_" + strings.ToUpper(strings.ReplaceAll(f.Name, "-", "_"))
		value, ok := os.LookupEnv(key)
		if !ok {
			value, ok = cfg[section][f.Name]
		}
		if !ok {
			value, ok = cfg["common"][f.Name]
		}
		if ok {
			err = flags.Set(f.Name, value)
		}
	})
	return err
}
