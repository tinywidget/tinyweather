package ui

import (
	"testing"
	"time"

	"tinyweather/forecast"
	"tinyweather/wifi"
)

// TestWide uses the app on a monitor, with a network cable.
func TestWide(t *testing.T) {
	b := startOn(t, &memory{}, 800, 480, true)
	for i, a := range forecast.Areas {
		if a.Demo != nil {
			b.w.choose(i)
			b.Wait(50 * time.Millisecond)
			b.shot("wide-" + a.Name)
		}
	}
	b.w.choose(b.w.find("Chicago"))
	b.Wait(50 * time.Millisecond)
	b.shot("wide-nocable")
	b.radio.Connect("", "password")
	b.pass(2 * time.Second)
	b.shot("wide-live")
	if len(b.fetched) != 1 {
		t.Error("fetched", b.fetched)
	}

	b.w.scroll.ScrollTo(250)
	b.Wait(600 * time.Millisecond)
	b.shot("wide-week")

	b.radio.Disconnect() // the cable is out
	b.pass(5 * time.Second)
	if got := b.radio.Status().State; got != wifi.Disconnected {
		t.Error("the app tried to connect a cable:", got)
	}
	b.w.openSearch()
	b.Wait(400 * time.Millisecond)
	b.shot("wide-search-nocable")
	b.app.Pop()
	b.radio.Connect("", "password")

	for name, open := range map[string]func(){
		"settings": func() { b.app.Push(b.w.settingsPage()) },
		"areas":    func() { b.app.Push(b.w.areaPage()) },
		"search":   b.w.openSearch,
	} {
		open()
		b.Wait(600 * time.Millisecond)
		b.shot("wide-" + name)
		b.app.PopTo(b.w)
		b.Wait(600 * time.Millisecond)
	}
}

// TestBigMonitor only looks whether it can be drawn.
func TestBigMonitor(t *testing.T) {
	b := startOn(t, &memory{}, 1920, 1080, true)
	b.shot("wide-1080")
}
