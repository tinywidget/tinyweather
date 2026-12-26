package wifi

import "errors"

// ErrNoRadio is what None answers.
var ErrNoRadio = errors.New("no Wi-Fi on this board yet")

// None is for boards whose radio has no driver.
type None struct{}

func (*None) Scan() ([]Network, error)     { return nil, ErrNoRadio }
func (*None) Connect(string, string) error { return ErrNoRadio }
func (*None) Reconnect() error             { return ErrNoRadio }
func (*None) Disconnect() error            { return nil }
func (*None) Status() Status               { return Status{} }
func (*None) OnChange(func())              {}
