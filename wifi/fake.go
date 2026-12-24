package wifi

import (
	"sync"
	"time"
)

// Fake is a pretend radio for the PC, whose own connection does the work.
// The password is "password".
type Fake struct {
	Delay time.Duration // how long things take
	Away  bool          // the network can't be reached

	mu      sync.Mutex
	status  Status
	changed func()
}

func (f *Fake) set(s Status) {
	f.mu.Lock()
	f.status = s
	changed := f.changed
	f.mu.Unlock()
	if changed != nil {
		changed()
	}
}

func (f *Fake) Status() Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *Fake) OnChange(g func()) {
	f.mu.Lock()
	f.changed = g
	f.mu.Unlock()
}

func (f *Fake) Scan() ([]Network, error) {
	time.Sleep(f.Delay)
	return []Network{
		{"Garden shed", -81, true}, {"Living room", -48, true}, {"Café Größe", -70, false},
		{"Living room", -66, true}, {"", -60, true}, {"Neighbours", -74, true},
	}, nil
}

func (f *Fake) Connect(ssid, password string) error {
	f.set(Status{State: Connecting, SSID: ssid})
	time.Sleep(f.Delay)
	if ssid != "Café Größe" && password != "password" {
		f.set(Status{})
		return ErrPassword
	}
	f.set(Status{State: Connected, SSID: ssid, IP: "192.168.1.23"})
	return nil
}

// Drop loses the network, as when a router restarts.
func (f *Fake) Drop() { f.set(Status{State: Lost, SSID: f.Status().SSID}) }

func (f *Fake) Reconnect() error {
	ssid := f.Status().SSID
	if ssid == "" { // disconnected meanwhile
		return nil
	}
	f.set(Status{State: Connecting, SSID: ssid})
	time.Sleep(f.Delay)
	if f.Away {
		f.set(Status{State: Lost, SSID: ssid})
		return ErrNotFound
	}
	f.set(Status{State: Connected, SSID: ssid, IP: "192.168.1.23"})
	return nil
}

func (f *Fake) Disconnect() error {
	f.set(Status{})
	return nil
}
