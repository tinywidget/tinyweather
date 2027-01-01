//go:build tinygo && bench && !rk3566

package main

import (
	tw "github.com/tinywidget/tinywidget"
)

// The parts for a screen of 480x800.
var parts = []part{
	{"idle", 100, none, nil},
	{"scroll down", 150, func(n int) (int, int, bool) { return 240, 700 - n%50*25, n%50 < 20 }, nil},
	{"scroll up", 200, func(n int) (int, int, bool) { return 240, 150 + n%50*25, n%50 < 20 }, nil},
	{"hours", 200, func(n int) (int, int, bool) {
		if n < 100 {
			return 440 - n%50*18, 480, n%50 < 20
		}
		return 60 + n%50*18, 480, n%50 < 20
	}, nil},
	{"open areas", 60, tap(384, 44), nil},
	{"scroll areas", 100, func(n int) (int, int, bool) { return 240, 700 - n%50*25, n%50 < 20 }, nil},
	{"to the cities", 90, tap(120, 200), nil},
	{"choose a city", 150, tap(200, 400), nil}, // the third
	{"refresh", 150, tap(320, 44), nil},
	{"open areas", 60, tap(384, 44), nil},
	{"add a city", 60, tap(240, 124), nil},
	{"search", 150, none, func(app *tw.App) {
		app.Type(towns[town%len(towns)])
		town++
		app.Press(tw.KeyEnter)
	}},
	{"add the first", 250, tap(240, 344), nil}, // it fetches the weather there
	{"lose Wi-Fi", 700, none, func(*tw.App) {
		println("dropping: ok", wireless.Drop() == nil)
	}},
	{"refresh", 200, tap(320, 44), nil},
	{"open areas", 60, tap(384, 44), nil},
	{"cross", 60, func(n int) (int, int, bool) { return 450, 272, n < 5 && town%3 == 0 }, nil}, // removes the first
	{"remove", 90, func(n int) (int, int, bool) { return 344, 451, n < 5 && town%3 == 0 }, nil},
	{"back", 60, tap(36, 40), nil},
	{"open settings", 60, tap(448, 44), nil},
	{"about", 60, tap(200, 412), nil},
	{"close it", 60, none, func(app *tw.App) { app.Pop() }},
	{"open Wi-Fi", 250, tap(200, 116), nil}, // it scans, but taps no network
	{"back", 60, tap(36, 40), nil},
	{"back", 60, tap(36, 40), nil},
}
