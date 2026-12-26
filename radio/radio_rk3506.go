// SPDX-License-Identifier: GPL-2.0-only

//go:build rk3506

// Package radio is the Wi-Fi of the Luckfox Lyra Zero W: an AIC8800DC, driven
// by tiny_aic8800. That driver is under the GPL, version 2, so programs for
// this board are too.
package radio

import (
	"errors"
	"sync"

	aic8800 "github.com/tinywidget/tiny_aic8800"
	"github.com/tinywidget/tiny_aic8800/firmware"
	"github.com/tinywidget/tiny_aic8800/wifinet"
	"tinygo_rk3506/usb"

	"tinyweather/wifi"
)

// Radio is a wifi.Radio.
type Radio struct {
	link *wifinet.Link

	mu      sync.Mutex // guards what follows
	status  wifi.Status
	changed func()

	ssid, password string // for Reconnect; only the app's worker uses them
}

// open starts the chip, if it isn't running yet.
func (r *Radio) open() error {
	if r.link != nil {
		return nil
	}
	aic8800.UseAntenna(aic8800.Onboard)
	h, err := usb.Open()
	if err != nil {
		return err
	}
	devices, err := h.Devices()
	if err != nil {
		return err
	}
	c, err := aic8800.Open(devices)
	if err != nil {
		return err
	}
	info, err := c.Start(aic8800.Firmware{
		Patch: firmware.Patch, PatchTable: firmware.PatchTable, Calibration: firmware.Calibration,
	})
	if err != nil {
		return err
	}
	link, err := wifinet.New(c, info.Address, "tinyweather")
	if err != nil {
		return err
	}
	link.OnChange(func() { r.follow(link.Status()) })
	r.link = link
	return nil
}

// follow runs on the link's goroutine, so it must not wait.
func (r *Radio) follow(s wifinet.Status) {
	to := wifi.Status{SSID: s.Network.Name}
	switch s.State {
	case wifinet.Joining:
		to.State = wifi.Connecting
	case wifinet.Joined:
		to.State, to.IP = wifi.Connected, s.Address.String()
	case wifinet.Lost:
		to.State = wifi.Lost
	}
	r.set(to)
}

func (r *Radio) set(to wifi.Status) {
	r.mu.Lock()
	r.status = to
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
	found, err := r.link.Scan()
	if err != nil {
		return nil, err
	}
	list := make([]wifi.Network, len(found))
	for i, n := range found {
		list[i] = wifi.Network{SSID: n.Name, Signal: int(n.Signal), Secure: n.Security != aic8800.NoSecurity}
	}
	return list, nil
}

func (r *Radio) Connect(ssid, password string) error {
	if err := r.open(); err != nil {
		return err
	}
	r.ssid, r.password = ssid, password
	err := r.link.Join(ssid, password)
	switch {
	case errors.Is(err, aic8800.ErrPassword):
		return wifi.ErrPassword
	case errors.Is(err, aic8800.ErrNoNetwork):
		return wifi.ErrNotFound
	case errors.Is(err, wifinet.ErrNoAddress):
		return wifi.ErrNoAddress
	}
	return err
}

func (r *Radio) Reconnect() error {
	if r.ssid == "" { // disconnected meanwhile
		return nil
	}
	err := r.Connect(r.ssid, r.password)
	if err != nil && r.Status().State == wifi.Disconnected {
		r.set(wifi.Status{State: wifi.Lost, SSID: r.ssid})
	}
	return err
}

func (r *Radio) Disconnect() error {
	if r.link == nil {
		return nil
	}
	r.ssid, r.password = "", ""
	return r.link.Leave()
}
