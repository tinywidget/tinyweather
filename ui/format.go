package ui

import (
	"strconv"

	"tinyweather/forecast"
)

// units is how the person wants numbers.
type units struct{ metric, clock24 bool }

// round divides by 10 to the nearest whole number.
func round(t forecast.Tenths) int {
	if t < 0 {
		return -int((-t + 5) / 10)
	}
	return int((t + 5) / 10)
}

func (u units) degrees(t forecast.Tenths) int {
	if !u.metric {
		t = t*9/5 + 320
	}
	return round(t)
}

func (u units) temp(t forecast.Tenths) string { return strconv.Itoa(u.degrees(t)) + "°" }

func (u units) speed(t forecast.Tenths) (number, unit string) {
	if u.metric {
		return strconv.Itoa(round(t)), "km/h"
	}
	return strconv.Itoa(round(t * 1000 / 1609)), "mph"
}

func (u units) pressure(t forecast.Tenths) (number, unit string) {
	if u.metric {
		return strconv.Itoa(round(t)), "hPa"
	}
	hundredths := (int(t)*2953 + 5000) / 10000 // inches of mercury
	n := strconv.Itoa(hundredths%100 + 100)
	return strconv.Itoa(hundredths/100) + "." + n[1:], "inHg"
}

func (u units) hour(h int) string {
	if u.clock24 {
		return strconv.Itoa(h) + ":00"
	}
	return strconv.Itoa((h+11)%12+1) + half(h)
}

func half(h int) string {
	if h < 12 {
		return " AM"
	}
	return " PM"
}

// time is minutes after midnight as a time.
func (u units) time(minute int) string {
	if minute < 0 {
		return "–"
	}
	h, m := minute/60%24, strconv.Itoa(minute%60 + 100)[1:]
	if u.clock24 {
		return strconv.Itoa(h) + ":" + m
	}
	return strconv.Itoa((h+11)%12+1) + ":" + m + half(h)
}

var weekdays = [...]string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"}

func percent(n int8) string { return strconv.Itoa(int(n)) + "%" }

func uvName(uv forecast.Tenths) string {
	switch {
	case uv < 30:
		return "Low"
	case uv < 60:
		return "Moderate"
	case uv < 80:
		return "High"
	case uv < 110:
		return "Very high"
	}
	return "Extreme"
}

func compassName(degrees int) string {
	return [...]string{"North", "Northeast", "East", "Southeast", "South", "Southwest", "West", "Northwest"}[(degrees+22)%360/45]
}
