package forecast

import (
	"os"
	"strings"
	"testing"
)

func answer(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("testdata/chicago.http")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func parseHTTP(s string) (Forecast, error) {
	body, head, err := split(s)
	if err != nil {
		return Forecast{}, err
	}
	return read(head, body)
}

func TestParse(t *testing.T) {
	f, err := parseHTTP(answer(t))
	if err != nil {
		t.Fatal(err)
	}
	for i, h := range f.Hours {
		if next := f.Hours[(i+1)%Hours].Hour; i+1 < Hours && next != (h.Hour+1)%24 {
			t.Errorf("hour %d is followed by %d", h.Hour, next)
		}
	}
	if got := int(f.Minute) / 60; got != int(f.Hours[0].Hour) {
		t.Errorf("now is %d o'clock, but the hours start at %d", got, f.Hours[0].Hour)
	}
	for i, d := range f.Days {
		if d.Low > d.High || d.Sunrise <= 0 || d.Sunset <= d.Sunrise {
			t.Errorf("day %d is %+v", i, d)
		}
		if i > 0 && d.Weekday != (f.Days[i-1].Weekday+1)%7 {
			t.Errorf("day %d is weekday %d", i, d.Weekday)
		}
	}
	if f.Pressure < 9000 || f.Pressure > 11000 || f.Humidity <= 0 || f.Humidity > 100 {
		t.Errorf("pressure %d, humidity %d", f.Pressure, f.Humidity)
	}
}

// Cut off anywhere, or with nonsense in it, an answer is an error or a
// forecast, but never a panic.
func TestParseBroken(t *testing.T) {
	s := answer(t)
	last := strings.LastIndex(strings.TrimSpace(s), "\n")
	for i := range last {
		if _, err := parseHTTP(s[:i]); err == nil {
			t.Fatalf("no error for the first %d bytes of %d", i, len(s))
		}
	}
	for _, bad := range []string{"", "x", "HTTP/1.0 500 Oops\r\n\r\n", strings.ReplaceAll(s, "2026", "????"), strings.ReplaceAll(s, ",", ";")} {
		if _, err := parseHTTP(bad); err == nil {
			t.Errorf("no error for %.40q", bad)
		}
	}
}

func TestNegative(t *testing.T) {
	r := reader{line: "-3.4,-0.1,NaN,,7"}
	for i, want := range []Tenths{-34, -1, 0, 0, 70} {
		if got := r.tenths(i); got != want {
			t.Errorf("field %d is %d, want %d", i, got, want)
		}
	}
	if r.bad {
		t.Error("missing numbers count as bad")
	}
}

func TestDemos(t *testing.T) {
	seen := map[Kind]int{}
	for _, a := range Areas {
		if a.Demo == nil {
			if a.Lat == "" || a.Lon == "" {
				t.Errorf("%s has no place", a.Name)
			}
			continue
		}
		for step := range 48 {
			f := a.Demo.Demo(step)
			seen[f.Code.Kind()]++
			for _, h := range f.Hours {
				if h.Rain < 0 || h.Rain > 100 || h.Code.Name(false) == "Unknown" {
					t.Errorf("%s has the hour %+v", a.Name, h)
				}
				if f.Demo && !a.Demo.Tour && (h.Temp > a.Demo.High || h.Temp < a.Demo.Low) {
					t.Errorf("%s has %d, outside %d to %d", a.Name, h.Temp, a.Demo.Low, a.Demo.High)
				}
			}
		}
	}
	if len(seen) != 7 {
		t.Errorf("the demos show %d of 7 kinds of weather", len(seen))
	}
}

func TestFind(t *testing.T) {
	if a := Areas[Find("Tokyo")]; a.Name != "Tokyo" {
		t.Error(a.Name)
	}
	if a := Areas[Find("nowhere")]; !a.Demo.Tour {
		t.Error(a.Name)
	}
}
