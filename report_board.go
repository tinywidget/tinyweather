//go:build tinygo

package main

import (
	"runtime"
	"time"

	"tinyweather/forecast"
)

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
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	println(what, "- ok:", err == nil, "- ms", int(took.Milliseconds()), "- heap", m.HeapInuse, "of", m.HeapSys)
}
