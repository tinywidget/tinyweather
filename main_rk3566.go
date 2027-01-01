//go:build rk3566

package main

import (
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/radxa"
	"github.com/tinywidget/tinywidget/backend/radxa/usbinput"
	"github.com/tinywidget/tinywidget/input"

	"tinygo_rk3566/usb"

	"tinyweather/ui"
)

// The Radxa ZERO 3E, without an operating system: a monitor at the HDMI port, a
// mouse or keyboard at the USB port, and the network cable. See README.md.

type screen = radxa.Board

func main() {
	println("tinyweather: start")
	board, err := radxa.Open()
	for ; err != nil; board, err = radxa.Open() { // until there is a monitor
		println("tinyweather:", err.Error())
		time.Sleep(2 * time.Second)
	}
	w, h := board.Size()
	println("tinyweather: monitor", w, "x", h)
	attach = devices
	root := ui.New(ui.Config{
		Radio: &wireless, Wired: true, Width: w, Height: h, Flash: flash(), Fetch: fetch, Search: search,
	})
	go root.Work()
	fail(run(board, root))
}

// devices passes on what mice, keyboards and controllers do.
func devices(app *tw.App) {
	in := input.New()
	in.OnChange = func() {
		for _, d := range in.List() {
			println("tinyweather: input from", d.Name)
		}
	}
	app.AddInput(in)
	go func() {
		h, err := usb.Open()
		if err == nil {
			err = usbinput.Run(h, in, nil)
		}
		println("tinyweather: USB:", err.Error())
	}()
}

// turning is for the bench. This board copies pictures instead.
func turning(b *screen) (all, waiting time.Duration) { return b.Copying, 0 }

// memoryEnds has no answer: looking through all the memory would take too long.
func memoryEnds() (start, end uintptr) { return 0, 0 }
