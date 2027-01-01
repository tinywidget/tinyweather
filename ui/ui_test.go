package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/widgettest"

	"tinyweather/forecast"
	"tinyweather/store"
	"tinyweather/wifi"
)

// memory is flash for tests.
type memory [2][]byte

func (m *memory) Read(n int, p []byte) error {
	for i := range p {
		p[i] = 0xFF
	}
	copy(p, m[n])
	return nil
}

func (m *memory) Write(n int, p []byte) error { m[n] = append([]byte(nil), p...); return nil }

// bench is the app on a pretend screen, with time and weather of its own.
type bench struct {
	*widgettest.Screen
	t        *testing.T
	w        *Weather
	app      *tw.App
	radio    *wifi.Fake
	flash    *memory
	now      time.Time
	fetched  []string
	found    []forecast.Area
	searched []string
	err      error
}

func start(t *testing.T, flash *memory) *bench { return startOn(t, flash, 480, 800, false) }

func startOn(t *testing.T, flash *memory, width, height int, wired bool) *bench {
	b := &bench{Screen: widgettest.NewScreen(width, height), t: t, radio: &wifi.Fake{}, flash: flash, now: time.Unix(1e9, 0)}
	b.w = New(Config{
		Radio: b.radio, Wired: wired, Width: width, Height: height, Flash: flash, Inline: true, Now: func() time.Time { return b.now },
		Fetch: func(a *forecast.Area) (forecast.Forecast, error) {
			b.fetched = append(b.fetched, a.Name)
			s := forecast.Scene{Code: 63, Start: 14, High: 151, Low: -32, UV: 42, Wind: 230, Rain: 80}
			f := s.Demo(0)
			f.Demo = false
			return f, b.err
		},
		Search: func(name string) ([]forecast.Area, error) {
			b.searched = append(b.searched, name)
			return b.found, b.err
		},
	})
	b.app = b.Start(b.w)
	b.app.SetTheme(&Theme)
	b.Wait(100 * time.Millisecond)
	return b
}

// pass lets time go by, with a Tick every second.
func (b *bench) pass(d time.Duration) {
	for ; d > 0; d -= time.Second {
		b.now = b.now.Add(time.Second)
		b.w.Tick()
	}
	b.Wait(50 * time.Millisecond)
}

// shot saves the screen as a picture if SHOTS names a folder.
func (b *bench) shot(name string) {
	if dir := os.Getenv("SHOTS"); dir != "" {
		if err := b.SavePNG(filepath.Join(dir, name+".png")); err != nil {
			b.t.Fatal(err)
		}
	}
}

func (b *bench) join() {
	b.radio.Connect("Living room", "password")
	b.Wait(100 * time.Millisecond)
}

func TestStartsWithTheTour(t *testing.T) {
	b := start(t, &memory{})
	if a := b.w.areas[b.w.area]; !a.Demo.Tour {
		t.Error("starts with", a.Name)
	}
	seen := map[any]bool{}
	for range 12 {
		seen[b.w.scene.Get()] = true
		b.pass(demoEvery)
	}
	if len(seen) != 12 {
		t.Errorf("the tour shows %d of 12 scenes", len(seen))
	}
	if len(b.fetched) > 0 {
		t.Error("fetched for a demo:", b.fetched)
	}
}

func TestEveryDemo(t *testing.T) {
	b := start(t, &memory{})
	for i, a := range forecast.Areas {
		if a.Demo != nil {
			b.w.choose(i)
			b.Wait(50 * time.Millisecond)
			b.shot("demo-" + strings.ReplaceAll(a.Name, " ", ""))
		}
	}
	b.w.scroll.ScrollTo(560)
	b.Wait(2 * time.Second)
	b.shot("page2")
	b.w.scroll.ScrollTo(5000)
	b.Wait(2 * time.Second)
	b.shot("page3")
}

func TestLiveUpdates(t *testing.T) {
	b := start(t, &memory{})
	b.w.choose(forecast.Find("Chicago"))
	b.Wait(50 * time.Millisecond)
	b.shot("no-wifi")
	if b.w.have.Get() || len(b.fetched) > 0 {
		t.Fatal("weather without Wi-Fi")
	}
	b.join()
	if !b.w.have.Get() || len(b.fetched) != 1 {
		t.Fatal("no weather after joining:", b.fetched)
	}
	b.shot("live")
	b.pass(refreshEvery - 2*time.Second)
	if len(b.fetched) != 1 {
		t.Error("fetched too early")
	}
	b.pass(4 * time.Second)
	if len(b.fetched) != 2 {
		t.Errorf("fetched %d times after 15 minutes, want 2", len(b.fetched))
	}
	// Failures are tried again after a minute, and the old weather stays.
	b.err = errors.New("no answer")
	b.pass(refreshEvery + 2*retryEvery + 5*time.Second)
	if len(b.fetched) != 5 || !b.w.have.Get() {
		t.Errorf("fetched %d times, want 5", len(b.fetched))
	}
	// Not by itself if that is switched off, but still when asked.
	b.err = nil
	b.w.set.Manual = true
	n := len(b.fetched)
	b.pass(time.Hour)
	if len(b.fetched) != n {
		t.Error("updated although that is off")
	}
	b.Tap(b.w.refreshButton)
	if len(b.fetched) != n+1 {
		t.Error("the button didn't update")
	}
}

func TestChooseAreaWithFinger(t *testing.T) {
	flash := &memory{}
	b := start(t, flash)
	b.Tap(b.w.areaButton)
	b.Wait(time.Second)
	b.shot("areas")
	b.TapAt(350, 200) // Demo areas
	b.Wait(2 * time.Second)
	b.shot("areas-demos")
	b.TapAt(240, 760)
	b.Wait(time.Second)
	a := b.w.areas[b.w.area]
	if a.Demo == nil || a.Demo.Tour || b.app.CanPop() {
		t.Errorf("chose %s, page open: %v", a.Name, b.app.CanPop())
	}
	if again := start(t, flash); again.w.areas[again.w.area].Name != a.Name {
		t.Error("after a restart it shows", again.w.areas[again.w.area].Name)
	}
}

func TestSettings(t *testing.T) {
	b := start(t, &memory{})
	b.w.choose(forecast.Find("Sunny Shores"))
	b.Wait(50 * time.Millisecond)
	if !strings.HasPrefix(b.w.range_.Get(), "Feels 7") && !strings.HasPrefix(b.w.range_.Get(), "Feels 8") {
		t.Error("not in Fahrenheit:", b.w.range_.Get())
	}
	b.Tap(b.w.settingsButton)
	b.Wait(time.Second)
	b.shot("settings")
	b.TapAt(420, 80+72+9+40) // Celsius
	b.Wait(500 * time.Millisecond)
	if !b.w.set.Metric || !b.w.saved.Metric {
		t.Error("the switch did nothing")
	}
	if !strings.HasPrefix(b.w.range_.Get(), "Feels 2") {
		t.Error("not in Celsius:", b.w.range_.Get())
	}
}

func TestWifi(t *testing.T) {
	flash := &memory{}
	b := start(t, flash)
	b.w.choose(forecast.Find("Tokyo"))
	b.Wait(50 * time.Millisecond)
	b.Tap(b.w.wifiButton)
	b.Wait(time.Second)
	b.shot("wifi")
	if b.w.page == nil || len(b.w.page.networks) != 4 {
		t.Fatal("no networks")
	}
	b.Tap(b.w.page.list.Item(0)) // Living room
	b.Wait(time.Second)
	b.TapAt(200, 140) // the field
	b.Wait(time.Second)
	b.app.Type("wrong-password")
	b.app.Press(tw.KeyEnter)
	b.Wait(time.Second)
	b.shot("wifi-wrong")
	if b.radio.Status().State != wifi.Disconnected || b.w.set.SSID != "" {
		t.Fatal("joined with a wrong password")
	}
	b.TapAt(200, 140)
	b.Wait(time.Second)
	for range 20 {
		b.app.Press(tw.KeyBackspace)
	}
	b.app.Type("password")
	b.shot("wifi-keyboard")
	b.app.Press(tw.KeyEnter)
	b.Wait(2 * time.Second)
	if b.radio.Status().State != wifi.Connected || b.app.CanPop() {
		t.Fatal("not joined, or not back on the first page")
	}
	if len(b.fetched) == 0 || b.fetched[0] != "Tokyo" {
		t.Error("fetched", b.fetched)
	}

	// After a restart it joins by itself.
	again := start(t, flash)
	if again.radio.Status().SSID != "Living room" || !again.w.have.Get() {
		t.Error("didn't join after a restart")
	}
	// Forgetting takes the password out of the flash.
	again.w.openWifi()
	again.Wait(time.Second)
	again.w.page.askForget()
	again.Wait(time.Second)
	again.shot("wifi-forget")
	again.w.set.SSID, again.w.set.Password = "", ""
	again.w.save()
	if _, set, _ := store.Open(flash); set.Password != "" || strings.Contains(string(flash[0])+string(flash[1]), "password") {
		t.Error("the password is still there")
	}
}

func TestFormat(t *testing.T) {
	us, si := units{}, units{true, true}
	for _, c := range [][2]string{
		{us.temp(0), "32°"}, {us.temp(-400), "-40°"}, {us.temp(-178), "0°"}, {si.temp(-4), "0°"}, {si.temp(-6), "-1°"},
		{us.hour(0), "12 AM"}, {us.hour(13), "1 PM"}, {si.hour(13), "13:00"}, {us.time(725), "12:05 PM"}, {si.time(485), "8:05"},
	} {
		if c[0] != c[1] {
			t.Errorf("got %q, want %q", c[0], c[1])
		}
	}
	if n, u := us.speed(1609); n+u != "100mph" {
		t.Error(n, u)
	}
	if n, u := us.pressure(10132); n+u != "29.92inHg" {
		t.Error(n, u)
	}
	if compassName(350) != "North" || compassName(225) != "Southwest" {
		t.Error("compass")
	}
}

func springfields(n int) (list []forecast.Area) {
	for i := range n {
		list = append(list, forecast.Area{Name: "Springfield", Region: "State " + string(rune('A'+i)), Lat: "40." + string(rune('0'+i)), Lon: "-90.000"})
	}
	return list
}

func TestAddCityWithFinger(t *testing.T) {
	flash := &memory{}
	b := start(t, flash)
	b.Tap(b.w.areaButton)
	b.Wait(time.Second)
	b.TapAt(240, 124) // Add your own city
	b.Wait(time.Second)
	b.shot("add-offline")
	b.app.Pop()
	b.Wait(time.Second)
	b.join()
	b.TapAt(240, 124)
	b.Wait(time.Second)
	b.shot("add-keyboard")
	b.app.Type("zzz")
	b.app.Press(tw.KeyEnter)
	b.Wait(time.Second)
	b.shot("add-nothing")
	b.TapAt(200, 130) // the field
	b.Wait(time.Second)
	for range 3 {
		b.app.Press(tw.KeyBackspace)
	}
	b.app.Type(" Springfield ")
	b.found = springfields(8)
	b.app.Press(tw.KeyEnter)
	b.Wait(time.Second)
	b.shot("add-found")
	if len(b.searched) != 2 || b.searched[1] != "Springfield" {
		t.Fatalf("searched %q", b.searched)
	}
	b.TapAt(240, 80+16+76+12+64+12+40+8+72+36) // the second
	b.Wait(time.Second)
	b.shot("added")
	a := b.w.areas[b.w.area]
	if a.Region != "State B" || b.app.CanPop() || !b.w.have.Get() {
		t.Fatalf("shows %+v, page open: %v, weather: %v", a, b.app.CanPop(), b.w.have.Get())
	}

	// It is still there after a restart, and can be removed.
	again := start(t, flash)
	if got := again.w.areas[again.w.area]; got.Region != "State B" {
		t.Fatalf("after a restart it shows %+v", got)
	}
	again.Tap(again.w.areaButton)
	again.Wait(time.Second)
	again.shot("areas-own")
	again.TapAt(450, 80+88+64+40) // the cross
	again.Wait(time.Second)
	again.shot("remove")
	if !again.app.CanPop() || len(again.w.areas) != len(forecast.Areas)+1 {
		t.Fatal("no question before removing")
	}
	again.app.Pop()
	again.w.removeCity(len(forecast.Areas))
	if a := again.w.areas[again.w.area]; a.Demo == nil || again.w.set.Cities[0].Name != "" {
		t.Errorf("after removing it shows %+v", a)
	}
}

func TestManyCities(t *testing.T) {
	b := start(t, &memory{})
	areas, reports := cap(b.w.areas), cap(b.w.reports)
	defer func() {
		if cap(b.w.areas) != areas || cap(b.w.reports) != reports {
			t.Error("a list grew, and the board may have no room for that")
		}
	}()
	list := springfields(9)
	for _, a := range list {
		b.w.addCity(a)
	}
	b.w.addCity(list[2]) // again
	n := len(forecast.Areas)
	if len(b.w.areas) != n+8 || b.w.area != n+2 {
		t.Fatalf("%d cities, shows %d", len(b.w.areas)-n, b.w.area-n)
	}
	// Removing one before it doesn't change which one is shown.
	b.w.removeCity(n)
	if a := b.w.areas[b.w.area]; a != list[2] {
		t.Errorf("shows %+v", a)
	}
	b.w.addCity(list[8])
	if a := b.w.areas[b.w.area]; a != list[8] {
		t.Errorf("shows %+v", a)
	}
	if _, set, err := store.Open(b.flash); err != nil || set != b.w.set {
		t.Error("the flash has something else", err)
	}
}

// A lost network comes back by itself, also if it was not to be remembered,
// and the forecasts go on.
func TestLostNetwork(t *testing.T) {
	for _, saved := range []bool{true, false} {
		b := start(t, &memory{})
		b.join()
		if saved {
			b.w.set.SSID, b.w.set.Password = "Living room", "password"
		}
		b.w.choose(forecast.Find("Denver"))
		b.pass(time.Second)

		b.radio.Away = true
		b.radio.Drop()
		b.pass(3 * time.Minute)
		if st := b.radio.Status(); st.State != wifi.Lost || st.SSID != "Living room" {
			t.Fatalf("saved %v: while the network is away: %+v", saved, st)
		}
		b.radio.Away = false
		b.pass(retryEvery + 2*time.Second)
		if st := b.radio.Status(); st.State != wifi.Connected {
			t.Fatalf("saved %v: after it came back: %+v", saved, st)
		}
		before := b.w.reports[b.w.area].at
		b.pass(refreshEvery + time.Minute)
		if !b.w.reports[b.w.area].at.After(before) {
			t.Errorf("saved %v: no new forecast after the network came back", saved)
		}

		// "Forget" ends it for good.
		b.radio.Disconnect()
		b.radio.Reconnect() // that was already waiting its turn
		b.w.set.SSID = ""
		b.pass(3 * time.Minute)
		if st := b.radio.Status(); st.State != wifi.Disconnected {
			t.Errorf("saved %v: after leaving: %+v", saved, st)
		}
	}
}
