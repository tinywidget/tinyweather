//go:build tinygo && !bench

package main

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/jc4880"

	"tinyweather/store"
	"tinyweather/ui"
)

func flash() store.Flash { return store.Default() }

// run is App.Run with a Tick every second. A goroutine for that would need
// 16 KB for its stack, which Wi-Fi has better use for.
func run(board *jc4880.Board, root *ui.Weather) error {
	app := tw.NewApp(board, board, root)
	app.SetTheme(&ui.Theme)
	last := time.Now()
	for {
		drawn, err := app.Step()
		if err != nil {
			return err
		}
		if time.Since(last) >= time.Second {
			last = time.Now()
			root.Tick()
		}
		if !drawn {
			time.Sleep(5 * time.Millisecond) // nothing to do: just watch for touch
		}
	}
}
