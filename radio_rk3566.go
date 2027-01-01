//go:build rk3566 && !bench

package main

import "tinyweather/radio"

var wireless radio.Cable

func init() { wireless.Start() }
