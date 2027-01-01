package ui

import (
	"slices"
	"strings"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyweather/forecast"
	"tinyweather/store"
	"tinyweather/wifi"
)

// key is how the settings call an area. The person's own have their place in
// it, because there is more than one Springfield.
func (w *Weather) key(i int) string {
	a := &w.areas[i]
	if i < len(forecast.Areas) {
		return a.Name
	}
	return a.Name + "@" + a.Lat + "," + a.Lon
}

// find is the area with a key, or the tour.
func (w *Weather) find(key string) int {
	for i := range w.areas {
		if w.key(i) == key {
			return i
		}
	}
	return forecast.Find(key)
}

// goTo shows an area on the first page, and keeps it in the settings.
func (w *Weather) goTo(i int) {
	w.choose(i)
	w.scroll.ScrollTo(0)
	w.App().PopTo(w)
	w.save()
	w.Tick()
}

// addCity takes a place that was found into the list, if it isn't there yet,
// and shows it.
func (w *Weather) addCity(a forecast.Area) {
	for i := range w.areas {
		if o := &w.areas[i]; i >= len(forecast.Areas) && o.Lat == a.Lat && o.Lon == a.Lon {
			w.goTo(i)
			return
		}
	}
	if len(w.areas)-len(forecast.Areas) >= store.MaxCities {
		w.App().ShowSnackBar("There is room for 8 cities. Remove one first")
		return
	}
	w.areas = append(w.areas, a)
	w.reports = append(w.reports, report{})
	w.keepCities()
	w.goTo(len(w.areas) - 1)
}

// removeCity takes one of the person's own cities out.
func (w *Weather) removeCity(i int) {
	now := w.key(w.area)
	w.areas = slices.Delete(w.areas, i, i+1)
	w.reports = slices.Delete(w.reports, i, i+1)
	w.keepCities()
	if at := w.find(now); w.key(at) == now {
		w.area = at
	} else { // it was the one on the first page
		w.choose(at)
	}
	w.save()
}

func (w *Weather) keepCities() {
	w.set.Cities = [store.MaxCities]store.City{}
	for i, a := range w.areas[len(forecast.Areas):] {
		w.set.Cities[i] = store.City{Name: a.Name, Region: a.Region, Lat: a.Lat, Lon: a.Lon}
	}
}

// searchPage finds a place by its name.
type searchPage struct {
	tw.Scaffold
	w     *Weather
	field *tw.TextField
	hint  *tw.Value[string]
	busy  *tw.Value[bool]
	found []forecast.Area
	list  tw.ListView
}

func (w *Weather) openSearch() {
	if w.cfg.Wired && w.cfg.Radio.Status().State != wifi.Connected {
		w.App().ShowDialog(&tw.AlertDialog{
			Title: "Not connected", Text: "Finding a city needs the network. " + w.wifiLine() + ".",
			Actions: []tw.Widget{&tw.TextButton{Label: "OK", OnPressed: func() { w.App().Pop() }}},
		})
		return
	}
	if w.cfg.Radio.Status().State != wifi.Connected {
		w.App().ShowDialog(&tw.AlertDialog{
			Title: "Not connected", Text: "Finding a city needs Wi-Fi.",
			Actions: []tw.Widget{
				&tw.TextButton{Label: "Cancel", OnPressed: func() { w.App().Pop() }},
				&tw.TextButton{Label: "Set up Wi-Fi", OnPressed: func() {
					w.App().Pop()
					w.openWifi()
				}},
			},
		})
		return
	}
	p := w.newSearchPage()
	w.App().Push(p)
	p.field.Focus()
}

func (w *Weather) newSearchPage() *searchPage {
	p := &searchPage{w: w, hint: tw.NewValue("Type a name and tap the blue key."), busy: tw.NewValue(false)}
	p.field = &tw.TextField{Label: "City or town", MaxLength: 40, OnSubmitted: func(string) { p.search() }}
	p.list.ItemBuilder = func(i int, old tw.Widget) tw.Widget {
		r, _ := old.(*foundRow)
		if r == nil {
			r = &foundRow{}
			r.Leading = &tw.Icon{Icon: icons.Place}
			r.OnTap = func() { p.w.addCity(r.area) }
		}
		r.area = p.found[i]
		r.Title, r.Subtitle = r.area.Name, r.area.Region
		return r
	}
	p.AppBar = &tw.AppBar{Title: "Add a city"}
	p.Body = &tw.Column{CrossAxisAlignment: tw.CrossAxisStretch, Children: []tw.Widget{
		&tw.Padding{Padding: tw.EdgeInsets{Left: 20, Right: 20, Top: 16, Bottom: 8}, Child: stretched(12,
			p.field,
			&tw.FilledButton{Label: "Search", OnPressed: p.search},
			&tw.SizedBox{Height: 40, Child: &tw.Row{Children: []tw.Widget{
				&tw.Expanded{Child: &tw.Text{Value: p.hint, Style: tw.BodySmall, Color: soft, MaxLines: 2}},
				&tw.Visibility{Visible: p.busy, Child: &tw.CircularProgressIndicator{Diameter: 40}},
			}}},
		)},
		&tw.Divider{},
		&tw.Expanded{Child: &p.list},
	}}
	return p
}

type foundRow struct {
	tw.ListTile
	area forecast.Area
}

func (p *searchPage) search() {
	if p.busy.Get() {
		return
	}
	name := strings.TrimSpace(p.field.Controller.Text())
	if len(name) < 2 {
		p.hint.Set("Type at least two letters.")
		return
	}
	p.w.App().Unfocus()
	p.busy.Set(true)
	p.hint.Set("Searching")
	var found []forecast.Area
	p.w.run(
		func() (err error) {
			found, err = p.w.cfg.Search(name)
			return err
		},
		func(err error) {
			p.busy.Set(false)
			if p.App() == nil { // closed meanwhile
				return
			}
			p.found = found
			switch {
			case err != nil:
				println("searching:", err.Error())
				p.hint.Set("The search service didn't answer. Try again.")
			case len(found) == 0:
				p.hint.Set("Nothing found. Leave out the state or country, and check the spelling.")
			default:
				p.hint.Set("Tap yours to add it.")
			}
			p.list.ItemCount = len(found)
			p.list.Refresh()
		})
}
