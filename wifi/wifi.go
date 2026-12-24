// Package wifi is Wi-Fi as the app needs it. It follows the Wi-Fi example of
// tinywidget.
package wifi

import "errors"

// Network is a network that a scan found.
type Network struct {
	SSID   string // empty if it hides its name
	Signal int    // dBm: -30 is very strong, -90 very weak
	Secure bool   // needs a password
}

// State is what a Radio is doing.
type State uint8

const (
	Disconnected State = iota
	Connecting
	Connected
	Lost   // the network went away; the app has to call Reconnect
	Failed // the radio stopped working
)

// Status is what a Radio tells about its connection.
type Status struct {
	State State
	SSID  string
	IP    string // while Connected
}

// Radio is the board's Wi-Fi. Scan, Connect and Disconnect may take many
// seconds. The app calls them on one goroutine, never while it draws.
type Radio interface {
	// Scan looks for networks. The first call starts the radio.
	Scan() ([]Network, error)
	// Connect joins a network and gets an IP address. The password is empty
	// if there is none.
	Connect(ssid, password string) error
	// Reconnect joins the network that got lost once more. While that fails,
	// the state is Lost. After Disconnect it does nothing.
	Reconnect() error
	Disconnect() error
	// Status doesn't wait for anything. Any goroutine may call it.
	Status() Status
	// OnChange sets the function to call after Status changed. It may be
	// called on any goroutine and must not wait or call the Radio.
	OnChange(func())
}

// Errors that Connect returns when it knows the reason.
var (
	ErrPassword  = errors.New("wrong password")
	ErrNotFound  = errors.New("network not found")
	ErrNoAddress = errors.New("no IP address")
)

// Explain says what went wrong in words for the person at the screen.
func Explain(err error) string {
	switch {
	case errors.Is(err, ErrPassword):
		return "That didn't work. Is the password right?"
	case errors.Is(err, ErrNotFound):
		return "The network is out of reach."
	case errors.Is(err, ErrNoAddress):
		return "The network gave out no IP address."
	}
	return "Something went wrong: " + err.Error()
}
