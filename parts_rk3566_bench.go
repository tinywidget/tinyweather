//go:build rk3566 && bench

package main

// The parts for a screen of 800x480: the picture at the left, the cards at the right.
var parts = []part{
	{"idle", 100, none, nil},
	{"scroll down", 200, func(n int) (int, int, bool) { return 610, 440 - n%50*18, n%50 < 20 }, nil},
	{"scroll up", 200, func(n int) (int, int, bool) { return 610, 60 + n%50*18, n%50 < 20 }, nil},
	{"hours", 200, func(n int) (int, int, bool) {
		if n < 100 {
			return 400 - n%50*17, 400, n%50 < 20
		}
		return 40 + n%50*17, 400, n%50 < 20
	}, nil},
	{"open areas", 60, tap(328, 44), nil},
	{"scroll areas", 100, func(n int) (int, int, bool) { return 400, 440 - n%50*18, n%50 < 20 }, nil},
	{"back", 60, tap(36, 40), nil},
	{"open settings", 60, tap(392, 44), nil},
	{"back", 60, tap(36, 40), nil},
}
