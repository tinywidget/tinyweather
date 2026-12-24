// Package forecast has the weather of an area: what it is made of, how to get
// it from Open-Meteo, and made-up weather for demos.
package forecast

// Kind is a kind of weather, as the app has pictures for it.
type Kind uint8

const (
	Clear Kind = iota
	Partly
	Cloudy
	Fog
	Rain
	Snow
	Storm
)

// Code is a WMO weather code, as Open-Meteo uses them.
type Code uint8

// Kind sorts the code into one of the kinds.
func (c Code) Kind() Kind {
	switch {
	case c <= 1:
		return Clear
	case c == 2:
		return Partly
	case c == 3:
		return Cloudy
	case c == 45 || c == 48:
		return Fog
	case c >= 71 && c <= 77 || c == 85 || c == 86:
		return Snow
	case c >= 95:
		return Storm
	}
	return Rain
}

// Name is the code in words. night only changes the words for a clear sky.
func (c Code) Name(night bool) string {
	switch c {
	case 0:
		if night {
			return "Clear night"
		}
		return "Sunny"
	case 1:
		if night {
			return "Mostly clear"
		}
		return "Mostly sunny"
	case 2:
		return "Partly cloudy"
	case 3:
		return "Overcast"
	case 45:
		return "Fog"
	case 48:
		return "Freezing fog"
	case 51, 53, 55:
		return "Drizzle"
	case 56, 57:
		return "Freezing drizzle"
	case 61:
		return "Light rain"
	case 63:
		return "Rain"
	case 65:
		return "Heavy rain"
	case 66, 67:
		return "Freezing rain"
	case 71:
		return "Light snow"
	case 73:
		return "Snow"
	case 75:
		return "Heavy snow"
	case 77:
		return "Snow grains"
	case 80, 81:
		return "Rain showers"
	case 82:
		return "Violent showers"
	case 85, 86:
		return "Snow showers"
	case 95:
		return "Thunderstorm"
	case 96, 99:
		return "Thunderstorm, hail"
	}
	return "Unknown"
}

// Tenths is a number with one decimal: 123 is 12.3. Temperatures are in
// degrees Celsius and speeds in km/h, whatever the screen shows.
type Tenths int32

// Hours and Days are how far a forecast reaches.
const (
	Hours = 24
	Days  = 7
)

// Hour is the weather of one hour.
type Hour struct {
	Hour  int8 // 0 to 23, local time
	Temp  Tenths
	Code  Code
	Rain  int8 // chance of rain or snow, percent
	Night bool
}

// Day is the weather of one day.
type Day struct {
	Weekday         int8 // 0 is Sunday
	Code            Code
	High, Low       Tenths
	Sunrise, Sunset int16 // minutes after midnight, local time; -1 if there is none
	UV              Tenths
	Rain            int8 // highest chance, percent
}

// Forecast is the weather now and what comes next.
type Forecast struct {
	Demo bool // made up

	Minute   int16 // local time now, minutes after midnight
	Temp     Tenths
	Feels    Tenths
	Humidity int8
	Night    bool
	Code     Code
	Wind     Tenths // km/h
	WindFrom int16  // degrees, 0 is north
	Pressure Tenths // hPa

	Hours [Hours]Hour
	Days  [Days]Day
}
