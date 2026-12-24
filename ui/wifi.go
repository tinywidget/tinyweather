package ui

import (
	"cmp"
	"slices"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"
	"github.com/tinywidget/tinywidget/paint/icons"

	"tinyweather/wifi"
)

// wifiPage shows the networks around and joins one. It follows tinywidget's
// Wi-Fi example.
type wifiPage struct {
	tw.Scaffold
	w        *Weather
	networks []wifi.Network // each name once, the strongest first
	busy     *tw.Value[bool]
	header   tw.ListTile
	forget   *tw.TextButton
	list     tw.ListView
}

func (w *Weather) openWifi() { w.App().Push(w.newWifiPage()) }

func (w *Weather) newWifiPage() *wifiPage {
	p := &wifiPage{w: w, busy: tw.NewValue(false)}
	p.header.Trailing = &tw.Visibility{Visible: p.busy, Child: &tw.CircularProgressIndicator{Diameter: 48}}
	p.header.Title = "Connection"
	p.forget = &tw.TextButton{Label: "Forget this network", OnPressed: p.askForget}
	p.list.ItemBuilder = p.row
	p.AppBar = &tw.AppBar{Title: "Wi-Fi", Actions: []tw.Widget{&tw.IconButton{Icon: icons.Refresh, OnPressed: p.scan}}}
	p.Body = &tw.Column{CrossAxisAlignment: tw.CrossAxisStretch, Children: []tw.Widget{
		&p.header, p.forget, &tw.Divider{}, &tw.Expanded{Child: &p.list},
	}}
	return p
}

func (p *wifiPage) Mount() {
	p.w.page = p
	p.showStatus()
	p.scan()
}

func (p *wifiPage) Unmount() {
	if p.w.page == p {
		p.w.page = nil
	}
}

func (p *wifiPage) showStatus() {
	if line := p.w.wifiLine(); line != p.header.Subtitle {
		p.header.Subtitle = line
		p.header.MarkPaint()
	}
	p.forget.OnPressed = nil // grey
	if p.w.set.SSID != "" || p.w.cfg.Radio.Status().State != wifi.Disconnected {
		p.forget.OnPressed = p.askForget
	}
	p.forget.MarkPaint()
}

func (p *wifiPage) scan() {
	if p.w.joining || p.w.cfg.Radio.Status().State == wifi.Connecting { // a scan would disturb it
		p.w.App().ShowSnackBar("Not while connecting. Tap the arrow to search later")
		return
	}
	if p.busy.Get() {
		return
	}
	p.busy.Set(true)
	var found []wifi.Network
	p.w.run(
		func() (err error) {
			found, err = p.w.cfg.Radio.Scan()
			return err
		},
		func(err error) {
			p.busy.Set(false)
			if p.App() == nil { // closed meanwhile
				return
			}
			if err != nil {
				p.App().ShowSnackBar("The search failed: " + err.Error())
				return
			}
			p.networks = tidy(found)
			p.list.ItemCount = len(p.networks)
			p.list.Refresh()
		})
}

// tidy sorts networks by strength, and drops hidden ones and second access
// points of the same network.
func tidy(found []wifi.Network) []wifi.Network {
	found = slices.Clone(found)
	slices.SortStableFunc(found, func(a, b wifi.Network) int { return cmp.Compare(b.Signal, a.Signal) })
	var list []wifi.Network
	for _, n := range found {
		if n.SSID != "" && !slices.ContainsFunc(list, func(m wifi.Network) bool { return m.SSID == n.SSID }) {
			list = append(list, n)
		}
	}
	return list
}

type networkRow struct {
	tw.ListTile
	network wifi.Network
	bars    tw.Icon
}

func (p *wifiPage) row(i int, old tw.Widget) tw.Widget {
	n := p.networks[i]
	r, ok := old.(*networkRow)
	if !ok || r.network.Secure != n.Secure { // children must stay the same
		r = &networkRow{}
		r.Leading = &r.bars
		if n.Secure {
			r.Trailing = &tw.Icon{Icon: icons.Lock}
		}
		r.OnTap = func() { p.choose(r.network) }
	}
	r.network, r.Title = n, n.SSID
	r.bars.Icon = bars(n.Signal)
	return r
}

func bars(dBm int) *paint.Icon {
	switch {
	case dBm >= -55:
		return icons.Wifi4
	case dBm >= -67:
		return icons.Wifi3
	case dBm >= -78:
		return icons.Wifi2
	}
	return icons.Wifi1
}

func (p *wifiPage) choose(n wifi.Network) {
	switch st := p.w.cfg.Radio.Status(); {
	case p.busy.Get() || p.w.joining:
		p.w.App().ShowSnackBar("One moment, still busy")
	case st.State == wifi.Connected && st.SSID == n.SSID:
		p.w.App().ShowSnackBar("Already connected")
	case n.Secure:
		p.w.App().Push(p.passwordPage(n.SSID))
	default:
		p.connect(n.SSID, "", true, func(problem string) {
			p.w.App().ShowDialog(&tw.AlertDialog{
				Title: "Not connected", Text: problem,
				Actions: []tw.Widget{&tw.TextButton{Label: "OK", OnPressed: func() { p.w.App().Pop() }}},
			})
		})
	}
}

func (p *wifiPage) passwordPage(ssid string) tw.Widget {
	problem, keep := tw.NewValue(""), tw.NewValue(true)
	field := &tw.TextField{Label: "Password", ObscureText: true, MaxLength: 63, Error: problem}
	send := func() {
		password := field.Controller.Text()
		if len(password) < 8 {
			problem.Set("Wi-Fi passwords have at least 8 characters")
			return
		}
		p.w.App().Unfocus()
		p.connect(ssid, password, keep.Get(), problem.Set)
	}
	field.OnChanged = func(string) { problem.Set("") }
	field.OnSubmitted = func(string) { send() }
	return &tw.Scaffold{
		AppBar: &tw.AppBar{Title: ssid},
		Body: &tw.SingleChildScrollView{Child: &tw.Padding{Padding: tw.All(24), Child: stretched(16,
			field,
			&tw.Row{Children: []tw.Widget{
				&tw.Checkbox{Value: keep},
				&tw.Expanded{Child: &tw.Text{Data: "Remember it on this device, without encryption", Style: tw.BodySmall}},
			}},
			&tw.FilledButton{Label: "Connect", OnPressed: send},
		)}},
	}
}

// connect joins a network while a dialog shows that this takes time. If it
// doesn't work, failed gets the reason.
func (p *wifiPage) connect(ssid, password string, keep bool, failed func(problem string)) {
	w := p.w
	if w.joining {
		return
	}
	w.joining = true
	app := w.App()
	wait := &tw.AlertDialog{
		Title: "Connecting", Persistent: true,
		Content: &tw.Row{Spacing: 24, Children: []tw.Widget{
			&tw.CircularProgressIndicator{},
			&tw.Expanded{Child: &tw.Text{Data: "This can take up to a minute.", Style: tw.BodySmall}},
		}},
	}
	app.ShowDialog(wait)
	w.run(
		func() error { return w.cfg.Radio.Connect(ssid, password) },
		func(err error) {
			w.joining = false
			if wait.App() != nil { // still there; Escape on a PC closes it
				app.Pop()
			}
			if err != nil {
				w.nextJoin = w.cfg.Now().Add(retryEvery)
				failed(wifi.Explain(err))
				return
			}
			w.set.SSID, w.set.Password = "", ""
			if keep {
				w.set.SSID, w.set.Password = ssid, password
			}
			w.save()
			app.PopTo(w)
			app.ShowSnackBar("Connected to " + ssid)
			w.nextFetch = w.cfg.Now()
			w.Tick()
		})
}

func (p *wifiPage) askForget() {
	w := p.w
	w.App().ShowDialog(&tw.AlertDialog{
		Title: "Forget this network?",
		Text:  "This disconnects, and erases its password from the device.",
		Actions: []tw.Widget{
			&tw.TextButton{Label: "Cancel", OnPressed: func() { w.App().Pop() }},
			&tw.TextButton{Label: "Forget", OnPressed: func() {
				w.App().Pop()
				w.set.SSID, w.set.Password = "", ""
				w.save()
				w.run(w.cfg.Radio.Disconnect, func(error) { w.radioChanged() })
			}},
		},
	})
}
