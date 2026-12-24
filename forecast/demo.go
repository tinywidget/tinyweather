package forecast

// Scene describes the weather of a demo area.
type Scene struct {
	Code      Code
	Start     int // the hour it begins at
	High, Low Tenths
	UV, Wind  Tenths
	Rain      int8
	Tour      bool // another kind of weather with every step
}

// tour is what the tour shows, day and night by turns.
var tour = []struct {
	code Code
	hour int
	temp Tenths // how much warmer or colder than usual
}{
	{0, 12, 60}, {2, 14, 30}, {3, 13, 0}, {63, 15, -20}, {95, 18, 40}, {45, 8, -60}, {73, 11, -190},
	{0, 22, 0}, {2, 21, 0}, {3, 23, -10}, {65, 20, -20}, {75, 22, -200},
}

// Demo makes up the weather of a scene. step counts up while the demo is on
// the screen, and each step is an hour later, or the tour's next stop.
func (s *Scene) Demo(step int) Forecast {
	code, start, shift := s.Code, s.Start+step, Tenths(0)
	rain := s.Rain
	if s.Tour {
		stop := tour[step%len(tour)]
		code, start, shift = stop.code, stop.hour, stop.temp
		if k := code.Kind(); k == Rain || k == Snow || k == Storm {
			rain = 90
		}
	}
	high, low := s.High+shift, s.Low+shift
	f := Forecast{
		Demo: true, Minute: int16(start % 24 * 60), Code: code, Night: dark(start),
		Temp: warmth(high, low, start), Wind: s.Wind, WindFrom: int16((225 + 9*step) % 360),
		Humidity: int8(45 + int(rain)/2), Pressure: 10180 - 2*Tenths(rain) - Tenths(step%5),
	}
	f.Feels = f.Temp - s.Wind/20
	for i := range f.Hours {
		h := &f.Hours[i]
		at := start + i
		*h = Hour{Hour: int8(at % 24), Temp: warmth(high, low, at), Code: code, Night: dark(at)}
		if i%7 == 5 || i%7 == 6 { // it isn't the same all day
			h.Code = calmer(code)
		}
		if rain > 0 {
			h.Rain = int8(max(int(rain)-i*7%30, 0))
		}
	}
	for i := range f.Days {
		d := &f.Days[i]
		wave := Tenths([...]int{0, 14, -9, 22, 5, -17, 11}[i])
		*d = Day{
			Weekday: int8((3 + start/24 + i) % 7), Code: code, High: high + wave, Low: low + wave/2,
			Sunrise: 6*60 + 12 + int16(i), Sunset: 19*60 + 41 - int16(i), UV: s.UV, Rain: int8(max(int(rain)-i*9, 0)),
		}
		if i%3 == 2 {
			d.Code = calmer(code)
		}
	}
	return f
}

func dark(hour int) bool { return hour%24 < 6 || hour%24 >= 20 }

// calmer is the weather when it lets up for a while.
func calmer(c Code) Code {
	switch c.Kind() {
	case Clear:
		return 2
	case Partly:
		return 0
	case Storm:
		return 63
	case Fog, Cloudy:
		return 2
	}
	return 3
}

// warmth goes from the low at 4 to the high at 15 and back.
func warmth(high, low Tenths, hour int) Tenths {
	h := (hour%24 + 20) % 24 // hours after 4
	up := Tenths(h) * 100 / 11
	if h > 11 {
		up = Tenths(24-h) * 100 / 13
	}
	// 3t² - 2t³, with t in percent
	s := up * up * (300 - 2*up) / 10000
	return low + (high-low)*s/100
}
