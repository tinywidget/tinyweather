//go:build esp32p4

package main

import (
	"time"
	"unsafe"

	"github.com/tinywidget/tinywidget/backend/jc4880"

	"tinyweather/radio"
	"tinyweather/ui"
)

var wireless radio.Radio

// screen is the board that run gets.
type screen = jc4880.Board

// turning is for boards that spend time on turning the picture, and wait for
// other hardware in a part of it.
func turning(*screen) (all, waiting time.Duration) { return 0, 0 }

func memoryEnds() (start, end uintptr) {
	return uintptr(unsafe.Pointer(&heapStart)), uintptr(unsafe.Pointer(&heapTop))
}

func main() {
	slowCPU()
	growHeap()
	time.Sleep(2 * time.Second) // let the USB serial port come back
	println("tinyweather: start")
	board, err := jc4880.Open()
	if err != nil {
		fail(err)
	}
	root := ui.New(ui.Config{
		Radio: &wireless, Flash: flash(), Fetch: fetch, Search: search,
	})
	goBig(func() { fail(run(board, root)) })
	root.Work() // this goroutine has nothing else to do, and saves another one
}
