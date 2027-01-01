package ui

import (
	"strconv"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyweather/forecast"
	"tinyweather/wifi"
)

const (
	heroHeight = 560 // of the big picture
	cardsWidth = 560 // at most, of the column beside it on a wide screen
)

// home has the widgets of the first page that change.
type home struct {
	scene, icon  *tw.Value[*paint.Picture]
	name, region *tw.Value[string]
	have, empty  *tw.Value[bool] // there is a forecast, or not
	busy, still  *tw.Value[bool] // fetching, or not
	temp         bigTemp
	sky, range_  *tw.Value[string]
	status       *tw.Value[string]
	hint         *tw.Value[string]
	hours        [forecast.Hours]hourCell
	strip        *tw.SingleChildScrollView
	scroll       *tw.SingleChildScrollView
	chart        chart
	days         [forecast.Days]dayRow

	humidity     *tw.Value[int]
	humidityText *tw.Value[string]
	uv           scale
	uvText       *tw.Value[string]
	uvWord       *tw.Value[string]
	wind         compass
	windText     *tw.Value[string]
	windUnit     *tw.Value[string]
	windFrom     *tw.Value[string]
	pressure     *tw.Value[string]
	pressureUnit *tw.Value[string]
	sun          sunPath

	areaButton, settingsButton, refreshButton *tw.IconButton
	wifiButton                                *tw.FilledButton
	wifiTile                                  *tw.ListTile
}

func small(s string) *tw.Text {
	return &tw.Text{Data: s, Style: tw.BodySmall, Color: soft, MaxLines: 1}
}

func column(space int, children ...tw.Widget) *tw.Column {
	return &tw.Column{CrossAxisAlignment: tw.CrossAxisStart, MainAxisSize: tw.MainAxisMin, Spacing: space, Children: children}
}

func stretched(space int, children ...tw.Widget) *tw.Column {
	return &tw.Column{CrossAxisAlignment: tw.CrossAxisStretch, MainAxisSize: tw.MainAxisMin, Spacing: space, Children: children}
}

// section is a card with a title.
func section(title string, child tw.Widget) tw.Widget {
	return &tw.Card{Padding: tw.All(16), Child: stretched(10, small(title), child)}
}

// tile is a card of fixed height, for two side by side.
func tile(title string, child tw.Widget) tw.Widget {
	return &tw.Expanded{Child: &tw.SizedBox{Height: 190, Child: &tw.Card{Padding: tw.All(16), Child: &tw.Column{
		CrossAxisAlignment: tw.CrossAxisStretch, Spacing: 8,
		Children: []tw.Widget{small(title), &tw.Expanded{Child: child}},
	}}}}
}

func (w *Weather) build() {
	str := func() *tw.Value[string] { return tw.NewValue("") }
	w.scene, w.icon = picture(nil), picture(nil)
	w.name, w.region, w.sky, w.range_, w.status, w.hint = str(), str(), str(), str(), str(), str()
	w.have, w.empty = tw.NewValue(false), tw.NewValue(true)
	w.busy = tw.NewValue(false)
	w.still = tw.Map(w.busy, func(b bool) bool { return !b })
	w.humidity, w.humidityText = tw.NewValue(0), str()
	w.uvText, w.uvWord, w.windText, w.windUnit, w.windFrom, w.pressure, w.pressureUnit = str(), str(), str(), str(), str(), str(), str()

	w.refreshButton = &tw.IconButton{Icon: icons.Refresh, Color: white, OnPressed: w.refresh}
	w.areaButton = &tw.IconButton{Icon: icons.Place, Color: white, OnPressed: func() { w.App().Push(w.areaPage()) }}
	w.settingsButton = &tw.IconButton{Icon: icons.Settings, Color: white, OnPressed: func() { w.App().Push(w.settingsPage()) }}
	w.wifiButton = &tw.FilledButton{Label: "Set up Wi-Fi", OnPressed: w.openWifi}

	bar := &tw.Row{CrossAxisAlignment: tw.CrossAxisStart, Children: []tw.Widget{
		&tw.Expanded{Child: &tw.Padding{Padding: tw.EdgeInsets{Left: 20, Top: 8}, Child: column(0,
			&tw.Text{Value: w.name, Style: tw.TitleLarge, Color: white, MaxLines: 1},
			&tw.Text{Value: w.region, Style: tw.BodySmall, Color: white, MaxLines: 1},
		)}},
		&tw.SizedBox{Width: 64, Height: 64, Child: &tw.Stack{Children: []tw.Widget{
			&tw.Visibility{Visible: w.still, Child: w.refreshButton},
			&tw.Visibility{Visible: w.busy, Child: &tw.Center{Child: &tw.CircularProgressIndicator{Diameter: 40}}},
		}}},
		w.areaButton, w.settingsButton,
	}}
	now := &tw.Visibility{Visible: w.have, Child: &tw.Padding{Padding: tw.Symmetric(20, 0), Child: stretched(2,
		&tw.Row{MainAxisAlignment: tw.MainAxisSpaceBetween, Children: []tw.Widget{&w.temp, &tw.Image{Value: w.icon}}},
		&tw.SizedBox{Height: 4},
		&tw.Row{Children: []tw.Widget{&tw.Container{
			Color: night.WithOpacity(45), BorderRadius: 18, Padding: tw.Symmetric(16, 8),
			Child: column(2,
				&tw.Text{Value: w.sky, Style: tw.TitleLarge, Color: white, MaxLines: 1},
				&tw.Text{Value: w.range_, Color: white, MaxLines: 1}),
		}}},
	)}}
	setUp := tw.Widget(w.wifiButton)
	if w.cfg.Wired {
		setUp = &tw.SizedBox{}
	}
	nothing := &tw.Visibility{Visible: w.empty, Child: &tw.Padding{Padding: tw.All(20), Child: &tw.Card{
		Color: night.WithOpacity(65), Padding: tw.All(24), Child: stretched(20,
			&tw.Text{Value: w.hint, Color: white}, setUp),
	}}}

	cells := make([]tw.Widget, len(w.hours))
	for i := range w.hours {
		cells[i] = &w.hours[i]
	}
	w.strip = &tw.SingleChildScrollView{ScrollDirection: tw.Horizontal, Child: &tw.Row{MainAxisSize: tw.MainAxisMin, Children: cells}}
	hours := &tw.Visibility{Visible: w.have, Child: &tw.Padding{Padding: tw.EdgeInsets{Left: 12, Right: 12, Bottom: 6}, Child: &tw.Container{
		Color: night.WithOpacity(55), BorderRadius: 20, Padding: tw.Symmetric(8, 4), Child: w.strip,
	}}}

	// On a wide screen, the picture fills a column of its own, which stands still.
	wide := w.cfg.Width > w.cfg.Height
	width, height, fit := 480, heroHeight, tw.BoxFitNone
	if wide {
		width, height, fit = w.cfg.Width-min(w.cfg.Width*47/100, cardsWidth), w.cfg.Height, tw.BoxFitCover
	}
	hero := &tw.SizedBox{Width: width, Height: height, Child: &tw.Stack{Children: []tw.Widget{
		&tw.Image{Value: w.scene, Fit: fit},
		&tw.SizedBox{Width: width, Height: height, Child: &tw.Column{
			CrossAxisAlignment: tw.CrossAxisStretch,
			Children:           []tw.Widget{&tw.SizedBox{Height: 12}, bar, &tw.SizedBox{Height: 4}, now, nothing, &tw.Spacer{}, hours},
		}},
	}}}

	week := make([]tw.Widget, len(w.days))
	for i := range w.days {
		week[i] = &w.days[i]
	}
	number := func(v, unit *tw.Value[string]) tw.Widget {
		return &tw.Row{MainAxisSize: tw.MainAxisMin, CrossAxisAlignment: tw.CrossAxisEnd, Spacing: 6, Children: []tw.Widget{
			&tw.Text{Value: v, Style: tw.TitleLarge, Color: white}, &tw.Text{Value: unit, Style: tw.BodySmall, Color: soft},
		}}
	}
	more := &tw.Visibility{Visible: w.have, Child: &tw.Padding{Padding: tw.Symmetric(12, 0), Child: stretched(12,
		section("Next 24 hours", &w.chart),
		section("7 days", stretched(0, week...)),
		&tw.Row{Spacing: 12, Children: []tw.Widget{
			tile("Humidity", stretched(16,
				&tw.Text{Value: w.humidityText, Style: tw.DisplayLarge, Color: white},
				&tw.LinearProgressIndicator{Value: w.humidity})),
			tile("UV index", stretched(6,
				&tw.Text{Value: w.uvText, Style: tw.DisplayLarge, Color: white},
				&w.uv, &tw.Text{Value: w.uvWord, Style: tw.BodySmall, Color: soft})),
		}},
		section("Wind", &tw.Row{Children: []tw.Widget{
			&tw.Expanded{Child: column(4, number(w.windText, w.windUnit), &tw.Text{Value: w.windFrom, Style: tw.BodySmall, Color: soft})},
			&w.wind,
		}}),
		section("Sun", &w.sun),
		section("Air pressure at sea level", &tw.Align{Alignment: tw.CenterLeft, Child: number(w.pressure, w.pressureUnit)}),
	)}}

	credits := &tw.Padding{Padding: tw.EdgeInsets{Left: 20, Right: 20, Top: 4, Bottom: 24}, Child: stretched(4,
		&tw.Text{Value: w.status, Style: tw.BodySmall, Color: soft, TextAlign: tw.AlignCenter},
		&tw.Text{Data: "Weather data by Open-Meteo.com (CC BY 4.0)", Style: tw.BodySmall, Color: soft, TextAlign: tw.AlignCenter},
	)}
	if wide {
		w.scroll = &tw.SingleChildScrollView{Child: stretched(12, &tw.SizedBox{}, more, credits)}
		w.Body = &tw.Row{CrossAxisAlignment: tw.CrossAxisStretch, Children: []tw.Widget{hero, &tw.Expanded{Child: w.scroll}}}
		return
	}
	w.scroll = &tw.SingleChildScrollView{Child: stretched(12, hero, more, credits)}
	w.Body = w.scroll
}

// minute is the local time of the present area.
func (w *Weather) minute() int {
	r := &w.reports[w.area]
	m := int(r.f.Minute)
	if !r.f.Demo {
		m += int(w.cfg.Now().Sub(r.at).Minutes())
	}
	return m % (24 * 60)
}

// showTime brings what changes by itself up to date: the line about how old
// the forecast is, and the sun.
func (w *Weather) showTime() {
	r, a := &w.reports[w.area], &w.areas[w.area]
	st := w.cfg.Radio.Status().State
	if !r.have {
		w.wifiButton.OnPressed = w.openWifi
		switch {
		case st == wifi.Connected:
			w.hint.Set("Getting the weather for " + a.Name + ".")
		case st == wifi.Connecting || w.joining:
			w.hint.Set("Connecting to Wi-Fi.")
			if w.cfg.Wired {
				w.hint.Set("Connecting to the network.")
			}
		case w.cfg.Wired:
			w.hint.Set(w.wifiLine() + ". The demo areas work without it.")
		default:
			w.hint.Set("Live weather needs Wi-Fi. The demo areas work without it.")
		}
		w.region.Set(a.Region)
		w.status.Set("")
		return
	}
	u := w.units()
	switch {
	case r.f.Demo:
		w.region.Set("Demo · " + u.time(int(r.f.Minute)))
		w.status.Set("Made-up weather, for showing the app")
	default:
		line := "Updated " + u.time(int(r.f.Minute))
		if st != wifi.Connected {
			line = "Offline, from " + u.time(int(r.f.Minute))
		}
		if w.cfg.Now().Sub(r.at).Hours() >= 24 {
			line = "Offline for more than a day"
		}
		w.region.Set(line)
		w.status.Set(a.Region + ", local time " + u.time(w.minute()))
	}
	today := &r.f.Days[0]
	w.sun.show(int(today.Sunrise), int(today.Sunset), w.minute(), u)
}

// show brings the whole page up to date.
func (w *Weather) show() {
	r, a, u := &w.reports[w.area], &w.areas[w.area], w.units()
	w.name.Set(a.Name)
	w.have.Set(r.have)
	w.empty.Set(!r.have)
	defer w.showTime()
	if !r.have {
		w.scene.Set(scene(forecast.Partly, false))
		return
	}
	f := &r.f
	kind := f.Code.Kind()
	w.scene.Set(scene(kind, f.Night))
	w.icon.Set(largeIcon(kind, f.Night))
	w.temp.set(u.temp(f.Temp))
	w.sky.Set(f.Code.Name(f.Night))
	w.range_.Set("Feels " + u.temp(f.Feels) + "   High " + u.temp(f.Days[0].High) + "   Low " + u.temp(f.Days[0].Low))

	for i := range w.hours {
		h, c := &f.Hours[i], &w.hours[i]
		c.time, c.temp, c.rain = u.hour(int(h.Hour)), u.temp(h.Temp), ""
		if i == 0 {
			c.time = "Now"
		}
		if h.Rain >= 5 {
			c.rain = percent(h.Rain)
		}
		c.icon = icon(h.Code.Kind(), h.Night)
		c.MarkPaint()
	}
	w.chart.set(f.Hours, u)

	low, top := f.Days[0].Low, f.Days[0].High
	for i := range f.Days {
		low, top = min(low, f.Days[i].Low), max(top, f.Days[i].High)
	}
	for i := range w.days {
		d, row := &f.Days[i], &w.days[i]
		row.name = weekdays[d.Weekday]
		if i == 0 {
			row.name = "Today"
		}
		row.icon, row.rain = icon(d.Code.Kind(), false), ""
		if d.Rain >= 5 {
			row.rain = percent(d.Rain)
		}
		row.low, row.high = u.temp(d.Low), u.temp(d.High)
		row.from, row.to, row.weekLow, row.weekTop = d.Low, d.High, low, top
		row.MarkPaint()
	}

	set := func(v, unit *tw.Value[string], number, name string) { v.Set(number); unit.Set(name) }
	w.humidity.Set(int(f.Humidity))
	w.humidityText.Set(percent(f.Humidity))
	uv := f.Days[0].UV
	set(w.uvText, w.uvWord, strconv.Itoa(round(uv)), uvName(uv)+" today")
	w.uv.uv = uv
	w.uv.MarkPaint()
	n, name := u.speed(f.Wind)
	set(w.windText, w.windUnit, n, name)
	w.windFrom.Set("From the " + compassName(int(f.WindFrom)))
	w.wind.set(int(f.WindFrom))
	n, name = u.pressure(f.Pressure)
	set(w.pressure, w.pressureUnit, n, name)
}
