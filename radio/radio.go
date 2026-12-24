//go:build esp32p4

// Package radio is the Wi-Fi of the Guition JC4880P443C: an ESP32-C6 that runs
// Espressif's ESP-Hosted. It is a shorter version of the radio in tinywidget's
// Wi-Fi example.
package radio

import (
	"errors"
	"sync"

	hosted "github.com/tinywidget/tiny_esp_hosted"
	"github.com/tinywidget/tiny_esp_hosted/jc4880"
	"github.com/tinywidget/tiny_esp_hosted/netlink"

	"tinyweather/wifi"
)

// Radio is a wifi.Radio.
type Radio struct {
	host *hosted.Host
	link *netlink.Link

	mu      sync.Mutex // guards what follows
	status  wifi.Status
	changed func()
	lost    bool // since the last Connect or Reconnect

	ssid, password string // for Reconnect; only the app's worker uses them
}

// open starts the C6, if it isn't running yet.
func (r *Radio) open() error {
	if r.link != nil {
		return nil
	}
	h, err := jc4880.Open()
	if err != nil {
		return err
	}
	// The app has one connection at a time. The second is there because one
	// that was just closed still counts for a while.
	link, err := netlink.New(h, netlink.Config{
		Hostname: "tinyweather", TCPConns: 2, TCPSendBuf: 1024, TCPRecvBuf: 4096, UDPConns: 1, OnChange: r.follow,
	})
	if err != nil {
		h.Close()
		return err
	}
	// When the network gets lost, link would start a goroutine to get it back.
	// By then the free memory may be in pieces too small for its stack, and the
	// program would stop. So link doesn't hear of it, and the app calls
	// Reconnect, on a goroutine that it has anyway.
	tell := h.OnEvent
	h.OnEvent = func(ev hosted.Event) {
		if s := link.Status(); ev.Kind == hosted.EventDisconnected && s.State == netlink.Connected {
			r.set(wifi.Status{State: wifi.Lost, SSID: s.SSID}, true)
			return
		}
		tell(ev)
	}
	r.host, r.link = h, link
	return nil
}

// follow runs on one of the link's goroutines, so it must not wait.
func (r *Radio) follow(s netlink.Status) {
	to := wifi.Status{SSID: s.SSID}
	switch s.State {
	case netlink.Connecting:
		to.State = wifi.Connecting
	case netlink.Connected:
		to.State = wifi.Connected
	case netlink.Failed:
		to.State = wifi.Failed
	}
	if s.Addr.IsValid() {
		to.IP = s.Addr.String()
	}
	r.set(to, false)
}

// set changes the status. What link says of a connection that got lost a moment
// ago comes too late.
func (r *Radio) set(to wifi.Status, lost bool) {
	r.mu.Lock()
	if r.lost && to.State == wifi.Connected {
		r.mu.Unlock()
		return
	}
	r.status, r.lost = to, lost
	changed := r.changed
	r.mu.Unlock()
	if changed != nil {
		changed()
	}
}

func (r *Radio) Status() wifi.Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

func (r *Radio) OnChange(f func()) {
	r.mu.Lock()
	r.changed = f
	r.mu.Unlock()
}

func (r *Radio) Scan() ([]wifi.Network, error) {
	if err := r.open(); err != nil {
		return nil, err
	}
	aps, err := r.host.Scan(30)
	if err != nil {
		return nil, err
	}
	list := make([]wifi.Network, len(aps))
	for i, ap := range aps {
		list[i] = wifi.Network{SSID: ap.SSID, Signal: int(ap.RSSI), Secure: ap.Auth != 0}
	}
	return list, nil
}

func (r *Radio) Connect(ssid, password string) error {
	if err := r.open(); err != nil {
		return err
	}
	r.ssid, r.password = ssid, password
	r.mu.Lock()
	r.lost = false
	r.mu.Unlock()
	err := r.link.Connect(ssid, password)
	var refused *hosted.ConnectError
	switch {
	case errors.Is(err, netlink.ErrNoAddress):
		return wifi.ErrNoAddress
	case errors.As(err, &refused):
		// ESP-IDF's wifi_err_reason_t
		switch refused.Reason {
		case 201, 210, 211, 212: // no such network, or none that fits
			return wifi.ErrNotFound
		case 2, 14, 15, 202, 204: // the handshake with the password failed
			if password != "" {
				return wifi.ErrPassword
			}
		}
	}
	return err
}

func (r *Radio) Reconnect() error {
	if r.ssid == "" { // disconnected meanwhile
		return nil
	}
	err := r.Connect(r.ssid, r.password)
	if err != nil && r.Status().State == wifi.Disconnected {
		r.set(wifi.Status{State: wifi.Lost, SSID: r.ssid}, true)
	}
	return err
}

func (r *Radio) Disconnect() error {
	if r.link == nil {
		return nil
	}
	r.ssid, r.password = "", ""
	return r.link.Disconnect()
}
