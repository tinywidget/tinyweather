//go:build rk3506

package main

import (
	"time"
	"unsafe"

	"github.com/tinywidget/tinywidget/backend/lyra"

	"tinyweather/ui"
)

// The Luckfox Lyra Zero W, without an operating system. See README.md.

type screen = lyra.Board

func main() {
	println("tinyweather: start")
	board, err := lyra.Open()
	if err != nil {
		fail(err)
	}
	root := ui.New(ui.Config{
		Radio: &wireless, Flash: flash(), Fetch: fetch, Search: search,
	})
	go root.Work()
	fail(run(board, root))
}

func turning(b *screen) (all, waiting time.Duration) { return b.Turning, b.Waiting }

//go:extern _heap_start
var heapStart [0]byte

//go:extern _heap_end
var heapEnd [0]byte

func memoryEnds() (start, end uintptr) {
	return uintptr(unsafe.Pointer(&heapStart)), uintptr(unsafe.Pointer(&heapEnd))
}
