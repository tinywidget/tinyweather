//go:build tinygo

package main

import (
	"runtime"
	"time"

	tw "github.com/tinywidget/tinywidget"

	"tinyweather/forecast"
)

// attach, if set, gives the app more ways of input before it starts.
var attach func(*tw.App)

func fail(err error) {
	for {
		println("FAIL", err.Error())
		time.Sleep(time.Second)
	}
}

// fetch and search also tell on the serial port how it went, and how much memory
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
	if runtime.GOARCH == "arm64" { // counting its 774 MB would stop the app for 83 ms
		println(what, "- ok:", err == nil, "- ms", int(took.Milliseconds()))
		return
	}
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	println(what, "- ok:", err == nil, "- ms", int(took.Milliseconds()), "- heap", m.HeapInuse, "of", m.HeapSys)
}
