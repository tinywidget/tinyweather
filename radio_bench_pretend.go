//go:build (rk3506 || rk3566) && bench

package main

import (
	"time"

	"tinyweather/wifi"
)

// pretend is a radio for the bench, which wants to lose the network too.
type pretend struct{ wifi.Fake }

func (p *pretend) Drop() error { p.Fake.Drop(); return nil }

var wireless = pretend{wifi.Fake{Delay: time.Second}}
