//go:build !tinygo

package main

import (
	"log"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/desktop"

	"tinyweather/forecast"
	"tinyweather/store"
	"tinyweather/ui"
	"tinyweather/wifi"
)

func main() {
	win := desktop.Open("TinyWeather", 480, 800)
	root := ui.New(ui.Config{
		Radio: &wifi.Fake{Delay: time.Second}, Flash: store.Default(), Fetch: forecast.Fetch, Search: forecast.Search,
	})
	go root.Work()
	app := tw.NewApp(win, win, root)
	app.SetTheme(&ui.Theme)
	go func() {
		for range time.Tick(time.Second) {
			app.Post(root.Tick)
		}
	}()
	if err := win.Run(app); err != nil {
		log.Fatal(err)
	}
}
