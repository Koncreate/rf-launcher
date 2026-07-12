package main

import (
	"log"

	"github.com/wailsapp/wails/v3/pkg/application"
	"rf-launcher/internal/templates"
)

func main() {
	app := NewApp()

	wailsApp := application.New(application.Options{
		Name:        "RhodesianFrontLauncher",
		Description: "Game Launcher for Rhodesian Front",
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
		Services: []application.Service{
			application.NewService(app),
		},
		Assets: application.AssetOptions{
			Handler: templates.Handler(),
		},
	})

	wailsApp.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Rhodesian Front Launcher",
		Width:  1024,
		Height: 768,
		URL: "/",
	})

	err := wailsApp.Run()
	if err != nil {
		log.Fatal(err)
	}
}