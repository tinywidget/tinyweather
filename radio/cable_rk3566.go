//go:build rk3566

package radio

import (
	"sync"

	"tinygo_rk3566/ethernet"
	"tinygo_rk3566/network"

	"tinyweather/wifi"
)

// Cable is the network socket of the Radxa ZERO 3E as a wifi.Radio. It connects
// by itself whenever the cable is plugged in, so most methods have nothing to do.
type Cable struct {
	wifi.None

	mu      sync.Mutex // guards what follows
	status  wifi.Status
	changed func()
}

// Start starts the socket. It doesn't wait.
func (c *Cable) Start() {
	go func() {
		port, err := ethernet.Open()
		if err == nil {
			_, err = network.New(port, network.Config{Hostname: "tinyweather", OnChange: c.follow})
		}
		if err != nil {
			println("network:", err.Error())
			c.set(wifi.Status{State: wifi.Failed})
		}
	}()
}

// follow runs on one of the network's goroutines, so it must not wait.
func (c *Cable) follow(s network.Status) {
	println("network:", s.State.String(), "- Mbit/s", s.Cable.Mbps)
	var to wifi.Status
	switch s.State {
	case network.NoAddress:
		to.State = wifi.Connecting
		if s.Err != nil { // it goes on asking
			to.State = wifi.Lost
		}
	case network.Connected:
		to.State, to.IP = wifi.Connected, s.Addr.String()
	case network.Failed:
		to.State = wifi.Failed
	}
	c.set(to)
}

func (c *Cable) set(to wifi.Status) {
	c.mu.Lock()
	c.status = to
	changed := c.changed
	c.mu.Unlock()
	if changed != nil {
		changed()
	}
}

func (c *Cable) Status() wifi.Status {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.status
}

func (c *Cable) OnChange(f func()) {
	c.mu.Lock()
	c.changed = f
	c.mu.Unlock()
}
