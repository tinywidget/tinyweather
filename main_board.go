//go:build tinygo

package main

import (
	"runtime"
	"time"

	"github.com/tinywidget/tinywidget/backend/jc4880"

	"tinyweather/forecast"
	"tinyweather/radio"
	"tinyweather/ui"
)

var wireless radio.Radio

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

func fail(err error) {
	for {
		println("FAIL", err.Error())
		time.Sleep(time.Second)
	}
}

// fetch and search also tell on USB serial how it went, and how much memory
// is left.
func fetch(a *forecast.Area) (forecast.Forecast, error) {
	start := time.Now()
	f, err := forecast.Fetch(a)
	report("fetched "+a.Name, err, start)
	return f, err
}

func search(name string) ([]forecast.Area, error) {
	start := time.Now()
	found, err := forecast.Search(name)
	report("searched", err, start)
	return found, err
}

func report(what string, err error, start time.Time) {
	took := time.Since(start)
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	println(what, "- ok:", err == nil, "- ms", int(took.Milliseconds()), "- heap", m.HeapInuse, "of", m.HeapSys)
}
