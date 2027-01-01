package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyweather/forecast"
)

// areaRow is a row of the list of areas: a small picture of the weather there,
// or a pin while it isn't known.
type areaRow struct {
	tw.Node
	area    int
	name    string
	line    string
	temp    string
	picture *paint.Picture
	chosen  bool
	pressed bool
	own     bool // the person added it, so there is a cross to remove it
	tap     func(area int)
	remove  func(area int)
}

const crossWidth = 64

const areaHeight = 84

func (r *areaRow) Layout(c tw.Constraints) tw.Size {
	return c.Constrain(tw.Size{W: c.MaxW, H: areaHeight})
}

func (r *areaRow) Pointer(e tw.PointerEvent) {
	was := r.pressed
	r.pressed = e.Kind == tw.PointerDown || was && e.Kind == tw.PointerMove
	if was != r.pressed {
		r.MarkPaint()
	}
	if s := r.Size(); e.Kind == tw.PointerUp && was && e.X >= 0 && e.X < s.W && e.Y >= 0 && e.Y < s.H {
		if r.own && e.X >= s.W-crossWidth {
			r.remove(r.area)
		} else {
			r.tap(r.area)
		}
	}
}

func (r *areaRow) Paint(c *paint.Canvas) {
	th, s := r.Theme(), r.Size()
	if r.pressed {
		c.Fill(paint.XYWH(0, 0, s.W, s.H), th.Colors.SurfacePressed)
	} else if r.chosen {
		c.Fill(paint.XYWH(0, 0, s.W, s.H), card)
	}
	box := paint.XYWH(16, 12, 96, 60)
	if r.picture != nil {
		c.PictureIn(box, r.picture, 12)
	} else {
		c.RRect(box, 12, track)
		c.Icon(icons.Place, 16+32, 12+14, soft)
	}
	x := s.W - 20
	if r.own {
		c.Icon(icons.Close, s.W-crossWidth+16, (areaHeight-32)/2, soft)
		x = s.W - crossWidth
	}
	big, body, small := th.Fonts[tw.TitleLarge], th.Fonts[tw.BodyMedium], th.Fonts[tw.BodySmall]
	right(c, big, x, 24, r.temp, white)
	// Names from the search can be long.
	room := x - 128 - 8 - big.Width(r.temp)
	c.Text(body, 128, 16, fit(body, r.name, room), white)
	c.Text(small, 128, 45, fit(small, r.line, room), soft)
}

func fit(f *paint.Font, s string, width int) string {
	if f.Width(s) <= width {
		return s
	}
	return f.Fit(s, width-f.Width("…")) + "…"
}

// areaPage lists the areas: the person's own, the other cities, the demos.
// Buttons jump to the cities and the demos, or go on to the search.
func (w *Weather) areaPage() tw.Widget {
	builtin := len(forecast.Areas)
	list := &tw.ListView{ItemExtent: areaHeight, Separated: true}
	var order []int
	arrange := func() {
		order = order[:0]
		for i := range w.areas {
			order = append(order, (i+builtin)%len(w.areas))
		}
		list.ItemCount = len(order)
	}
	arrange()
	choose := func(i int) { w.goTo(i) }
	remove := func(i int) {
		w.App().ShowDialog(&tw.AlertDialog{
			Title: "Remove " + w.areas[i].Name + "?",
			Text:  "You can add it again at any time.",
			Actions: []tw.Widget{
				&tw.TextButton{Label: "Cancel", OnPressed: func() { w.App().Pop() }},
				&tw.TextButton{Label: "Remove", OnPressed: func() {
					w.App().Pop()
					w.removeCity(i)
					arrange()
					list.Refresh()
				}},
			},
		})
	}
	list.ItemBuilder = func(n int, old tw.Widget) tw.Widget {
		r, _ := old.(*areaRow)
		if r == nil {
			r = &areaRow{tap: choose, remove: remove}
		}
		i := order[n]
		a, rep := &w.areas[i], &w.reports[i]
		r.area, r.name, r.line, r.chosen, r.pressed, r.own = i, a.Name, a.Region, i == w.area, false, i >= builtin
		r.temp, r.picture = "", nil
		switch {
		case a.Demo != nil:
			f := a.Demo.Demo(0)
			r.picture, r.temp = thumb(f.Code.Kind(), f.Night), w.units().temp(f.Temp)
		case rep.have:
			r.picture, r.temp = thumb(rep.f.Code.Kind(), rep.f.Night), w.units().temp(rep.f.Temp)
		}
		return r
	}
	toDemos := func() {
		for n, i := range order {
			if w.areas[i].Demo != nil {
				list.ScrollTo(n * areaHeight)
				return
			}
		}
	}
	return &tw.Scaffold{
		AppBar: &tw.AppBar{Title: "Choose an area"},
		Body: &tw.Column{CrossAxisAlignment: tw.CrossAxisStretch, Children: []tw.Widget{
			&tw.Padding{Padding: tw.All(12), Child: &tw.FilledButton{Label: "Add your own city", OnPressed: w.openSearch}},
			&tw.Row{Children: []tw.Widget{
				&tw.Expanded{Child: &tw.TextButton{Label: "Live cities", OnPressed: func() { list.ScrollTo(0) }}},
				&tw.Expanded{Child: &tw.TextButton{Label: "Demo areas", OnPressed: toDemos}},
			}},
			&tw.Divider{},
			&tw.Expanded{Child: list},
		}},
	}
}

// settings is the page with the switches.
type settings struct {
	tw.Scaffold
	w *Weather
}

func (s *settings) Unmount() { s.w.wifiTile = nil }

func (w *Weather) settingsPage() tw.Widget {
	toggle := func(title, line string, on bool, set func(bool)) tw.Widget {
		return &tw.ListTile{Title: title, Subtitle: line, Trailing: &tw.Switch{Value: tw.NewValue(on), OnChanged: func(on bool) {
			set(on)
			w.show()
			w.save()
		}}}
	}
	w.wifiTile = &tw.ListTile{
		Title: "Wi-Fi", Subtitle: w.wifiLine(), OnTap: w.openWifi,
		Leading: &tw.Icon{Icon: icons.Wifi4, Color: w.App().Theme().Colors.Primary},
	}
	if w.cfg.Wired {
		w.wifiTile.Title, w.wifiTile.OnTap, w.wifiTile.Leading = "Network", nil, nil
	}
	about := &tw.ListTile{Title: "About", Subtitle: "Where the weather and pictures come from", OnTap: func() {
		w.App().ShowDialog(&tw.AlertDialog{
			Title:   "TinyWeather",
			Text:    "Live weather comes from Open-Meteo.com (CC BY 4.0). Google's Gemini painted the pictures. The screens are made with TinyWidget and TinyGo.",
			Actions: []tw.Widget{&tw.TextButton{Label: "Close", OnPressed: func() { w.App().Pop() }}},
		})
	}}
	s := &settings{w: w}
	s.AppBar = &tw.AppBar{Title: "Settings"}
	s.Body = &tw.SingleChildScrollView{Child: stretched(4,
		w.wifiTile,
		&tw.Divider{Height: 9},
		toggle("Celsius", "Off for Fahrenheit, mph and inHg", w.set.Metric, func(on bool) { w.set.Metric = on }),
		toggle("24-hour clock", "", w.set.Clock24, func(on bool) { w.set.Clock24 = on }),
		toggle("Update by itself", "Live every 15 minutes, demos every 10 s", !w.set.Manual, func(on bool) { w.set.Manual = !on }),
		&tw.Divider{Height: 9},
		about,
	)}
	return s
}
