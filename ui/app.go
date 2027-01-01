// Package ui is the weather app's screens.
//
// Its parts run on two goroutines. The app's own builds and changes widgets.
// The worker, Weather.Work, does what can take long: Wi-Fi, fetching a forecast, writing to
// flash. It hands results over with App.Post.
package ui

import (
	"slices"
	"time"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyweather/forecast"
	"tinyweather/store"
	"tinyweather/wifi"
)

const (
	refreshEvery = 15 * time.Minute // as often as Open-Meteo has news
	retryEvery   = time.Minute      // after something went wrong
	demoEvery    = 10 * time.Second // a demo's next hour
	freshFor     = 5 * time.Minute  // choosing an area again doesn't fetch it again
)

// Config is what the app runs with.
type Config struct {
	Radio wifi.Radio
	// Wired says that Radio is a network cable. It connects by itself, so there
	// is nothing to set up.
	Wired bool
	Flash store.Flash
	Fetch func(*forecast.Area) (forecast.Forecast, error)
	// Search finds places by name.
	Search func(name string) ([]forecast.Area, error)

	// Width and Height are the screen's. If it is wider than high, the first
	// page has two columns. The default is 480x800.
	Width, Height int

	// Now is time.Now if nil. With Inline, for tests, nobody calls Work, and
	// its jobs are done at once.
	Now    func() time.Time
	Inline bool
}

// report is a forecast and when it came.
type report struct {
	f    forecast.Forecast
	at   time.Time
	have bool
}

// Weather is the app's first page.
type Weather struct {
	tw.Scaffold
	home
	cfg   Config
	store *store.Store
	set   store.Settings
	saved store.Settings // what is in the flash
	warn  string         // to tell once the app is there

	areas    []forecast.Area // forecast.Areas, and then the person's own
	area     int
	reports  []report // for each area
	step     int      // of the demo
	nextDemo time.Time

	jobs      chan func()
	fetching  bool
	nextFetch time.Time
	joining   bool
	nextJoin  time.Time

	page *wifiPage // while it is open
}

// New builds the app.
func New(cfg Config) *Weather {
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	if cfg.Width == 0 {
		cfg.Width, cfg.Height = 480, 800
	}
	w := &Weather{cfg: cfg, jobs: make(chan func(), 16)}
	var err error
	w.store, w.set, err = store.Open(cfg.Flash)
	if err != nil {
		w.warn = "Settings: " + err.Error()
	}
	println("settings: area", w.set.Area, "- network saved:", w.set.SSID != "", "-", w.warn)
	w.saved = w.set
	// Room for all the cities there can be, now: later there may be no free
	// piece of memory on the board that is big enough for the lists to grow.
	most := len(forecast.Areas) + store.MaxCities
	w.areas = append(make([]forecast.Area, 0, most), forecast.Areas...)
	for _, c := range w.set.Cities {
		if c.Name != "" {
			w.areas = append(w.areas, forecast.Area{Name: c.Name, Region: c.Region, Lat: c.Lat, Lon: c.Lon})
		}
	}
	w.reports = make([]report, len(w.areas), most)
	w.area = w.find(w.set.Area)
	w.build()
	return w
}

func (w *Weather) units() units { return units{w.set.Metric, w.set.Clock24} }

// Mount runs when the app takes the first page in.
func (w *Weather) Mount() {
	app := w.App()
	w.cfg.Radio.OnChange(func() { app.Post(w.radioChanged) })
	if w.warn != "" {
		app.Post(func() { app.ShowSnackBar(w.warn) })
	}
	w.choose(w.area)
	w.Tick()
}

// Work is the worker: it does the jobs that can take long, and never returns.
// It needs a goroutine of its own, except with Config.Inline.
func (w *Weather) Work() {
	for job := range w.jobs {
		job()
	}
}

// run gives the worker a job. done gets the job's error on the app's
// goroutine.
func (w *Weather) run(job func() error, done func(error)) {
	if w.cfg.Inline {
		done(job())
		return
	}
	app := w.App()
	w.jobs <- func() {
		err := job()
		app.Post(func() { done(err) })
	}
}

// Tick has to be called about once a second, on the app's goroutine. It
// updates what is due.
func (w *Weather) Tick() {
	now := w.cfg.Now()
	st := w.cfg.Radio.Status()
	if !w.cfg.Wired && !w.joining && !now.Before(w.nextJoin) {
		switch {
		case st.State == wifi.Lost:
			w.rejoin(w.cfg.Radio.Reconnect)
		case st.State == wifi.Disconnected && w.set.SSID != "":
			ssid, password := w.set.SSID, w.set.Password
			w.rejoin(func() error { return w.cfg.Radio.Connect(ssid, password) })
		}
	}
	auto := !w.set.Manual
	if a := &w.areas[w.area]; a.Demo != nil {
		// Demos stand still behind other pages, where nobody sees them.
		if auto && !now.Before(w.nextDemo) && !w.App().CanPop() {
			w.step++
			w.showDemo()
			return
		}
	} else if st.State == wifi.Connected && !w.fetching && !now.Before(w.nextFetch) && (auto || !w.reports[w.area].have) {
		w.fetch(false)
	}
	w.showTime()
}

// choose shows another area.
func (w *Weather) choose(i int) {
	w.area, w.set.Area = i, w.key(i)
	w.step = 0
	w.nextFetch = time.Time{}
	if r := &w.reports[i]; r.have && w.cfg.Now().Sub(r.at) < freshFor {
		w.nextFetch = r.at.Add(refreshEvery)
	}
	if w.areas[i].Demo != nil {
		w.showDemo()
	} else {
		w.show()
	}
}

func (w *Weather) showDemo() {
	now := w.cfg.Now()
	w.nextDemo = now.Add(demoEvery)
	w.reports[w.area] = report{f: w.areas[w.area].Demo.Demo(w.step), at: now, have: true}
	w.show()
}

// refresh is a tap on the button.
func (w *Weather) refresh() {
	switch {
	case w.areas[w.area].Demo != nil:
		w.step++
		w.showDemo()
	case w.cfg.Radio.Status().State != wifi.Connected:
		if w.cfg.Wired {
			w.App().ShowSnackBar(w.wifiLine())
			return
		}
		w.App().ShowSnackBar("Not connected to Wi-Fi")
	case !w.fetching:
		w.fetch(true)
	}
}

// fetch gets the weather of the present area. asked says whether someone waits
// for it, and wants to know if it fails.
func (w *Weather) fetch(asked bool) {
	a := w.areas[w.area]
	w.fetching = true
	w.busy.Set(true)
	var f forecast.Forecast
	w.run(
		func() (err error) {
			f, err = w.cfg.Fetch(&a)
			return err
		},
		func(err error) {
			w.fetching = false
			w.busy.Set(false)
			now := w.cfg.Now()
			i := slices.Index(w.areas, a) // -1 if it was removed meanwhile
			if err == nil && i >= 0 {
				w.reports[i] = report{f: f, at: now, have: true}
			}
			if err != nil {
				println("fetching:", err.Error())
			}
			if i != w.area { // someone chose another meanwhile
				w.Tick()
				return
			}
			if err != nil {
				w.nextFetch = now.Add(retryEvery)
				if asked || !w.reports[i].have {
					w.App().ShowSnackBar("No answer from the weather service")
				}
				w.showTime()
				return
			}
			w.nextFetch = now.Add(refreshEvery)
			w.show()
		})
}

// save writes the settings to the flash, if they changed.
func (w *Weather) save() {
	if w.set == w.saved {
		return
	}
	set := w.set
	w.saved = set
	w.run(
		func() error { return w.store.Save(set) },
		func(err error) {
			if err != nil {
				w.App().ShowSnackBar("Not saved: " + err.Error())
			}
		})
}

// rejoin gets back on the network, after a restart or when it got lost.
func (w *Weather) rejoin(join func() error) {
	w.joining = true
	w.run(
		join,
		func(err error) {
			w.joining = false
			if err != nil {
				println("joining:", err.Error())
				w.nextJoin = w.cfg.Now().Add(retryEvery)
			}
			w.radioChanged()
		})
}

func (w *Weather) radioChanged() {
	if w.App() == nil {
		return
	}
	w.showTime()
	if w.page != nil {
		w.page.showStatus()
	}
	if w.wifiTile != nil {
		w.wifiTile.Subtitle = w.wifiLine()
		w.wifiTile.MarkPaint()
	}
	w.Tick()
}

// wifiLine says how the connection is.
func (w *Weather) wifiLine() string {
	st := w.cfg.Radio.Status()
	if w.cfg.Wired {
		switch st.State {
		case wifi.Connecting:
			return "Plugged in, connecting"
		case wifi.Connected:
			return "Connected, " + st.IP
		case wifi.Lost:
			return "Plugged in, but the network gives no address"
		case wifi.Failed:
			return "The network port doesn't work"
		}
		return "The network cable is not plugged in"
	}
	switch st.State {
	case wifi.Connecting:
		return "Connecting to " + st.SSID
	case wifi.Connected:
		return st.SSID + ", " + st.IP
	case wifi.Lost:
		return st.SSID + " got lost, trying again"
	case wifi.Failed:
		return "The radio stopped. Switch the device off and on"
	}
	if w.set.SSID != "" {
		return w.set.SSID + " is out of reach, trying again"
	}
	return "Not connected"
}

var _ tw.Mounter = (*Weather)(nil)

func picture(p *paint.Picture) *tw.Value[*paint.Picture] { return tw.NewValue(p) }
