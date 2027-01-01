//go:build !tinygo

package main

import (
	"flag"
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
	w := flag.Int("w", 480, "width of the screen")
	h := flag.Int("h", 800, "height of the screen; less than the width gives two columns")
	flag.Parse()
	win := desktop.Open("TinyWeather", *w, *h)
	root := ui.New(ui.Config{
		Width: *w, Height: *h,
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
