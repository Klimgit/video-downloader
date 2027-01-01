package main

import (
	"context"
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"video-downloader/internal/desktop"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := desktop.New()
	err := wails.Run(&options.App{
		Title: "VDL", Width: 740, Height: 460, MinWidth: 620, MinHeight: 420,
		AssetServer: &assetserver.Options{Assets: assets},
		Mac:         &mac.Options{TitleBar: mac.TitleBarHiddenInset(), WebviewIsTransparent: true, WindowIsTranslucent: true},
		OnStartup:   func(ctx context.Context) { desktop.Start(app, ctx) },
		OnShutdown:  func(context.Context) { desktop.Shutdown(app) },
		Bind:        []interface{}{app},
	})
	if err != nil {
		log.Fatal(err)
	}
}
