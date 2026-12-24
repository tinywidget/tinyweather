package forecast

import (
	"errors"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"
)

const host = "api.open-meteo.com"

// path asks for CSV, which is shorter than JSON and needs no reflection to
// read. forecast_hours starts at the present hour.
const path = "/v1/forecast?format=csv&timezone=auto&forecast_days=7&forecast_hours=24" +
	"&current=temperature_2m,apparent_temperature,relative_humidity_2m,is_day,weather_code,wind_speed_10m,wind_direction_10m,pressure_msl" +
	"&hourly=temperature_2m,weather_code,precipitation_probability,is_day" +
	"&daily=weather_code,temperature_2m_max,temperature_2m_min,sunrise,sunset,uv_index_max,precipitation_probability_max"

var errAnswer = errors.New("the weather service sent something unexpected")

// Fetch gets the weather of a real area from Open-Meteo. It takes a second or
// so, and at most 30.
func Fetch(a *Area) (f Forecast, err error) {
	err = get(host, path+"&latitude="+a.Lat+"&longitude="+a.Lon, func(body, head string) (err error) {
		f, err = read(head, body)
		return err
	})
	return f, err
}

// buffer is where get puts answers, which are up to about 5 KB. After a while
// the board's free memory is in pieces smaller than that, so making a new one
// each time ran out of memory.
var (
	buffer     [8 << 10]byte
	bufferLock sync.Mutex
)

// get loads a page. The board has no TLS, so this goes over plain HTTP;
// nothing in it is private but the place. The strings that use gets are only
// good until it returns: it has to copy what it keeps.
func get(host, path string, use func(body, head string) error) error {
	c, err := net.DialTimeout("tcp", host+":80", 10*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := c.SetDeadline(time.Now().Add(20 * time.Second)); err != nil {
		return err
	}
	// HTTP/1.0, so that the answer comes in one piece and ends with the
	// connection.
	req := "GET " + path + " HTTP/1.0\r\nHost: " + host + "\r\nUser-Agent: tinyweather\r\nConnection: close\r\n\r\n"
	if _, err := io.WriteString(c, req); err != nil {
		return err
	}
	bufferLock.Lock()
	defer bufferLock.Unlock()
	n, err := io.ReadFull(c, buffer[:])
	if err == nil { // it is full, so there may be more
		return errAnswer
	}
	if n == 0 || err != io.ErrUnexpectedEOF { // which is the normal end
		return err
	}
	body, head, err := split(unsafe.String(&buffer[0], n))
	if err != nil {
		return err
	}
	return use(body, head)
}

// split takes an answer apart, if it is a good one.
func split(s string) (body, head string, err error) {
	head, body, ok := strings.Cut(s, "\r\n\r\n")
	if !ok {
		return "", "", errAnswer
	}
	line, _, _ := strings.Cut(head, "\r\n")
	if f := strings.Fields(line); len(f) < 2 || f[1] != "200" {
		return "", "", errors.New("the weather service said " + line)
	}
	if strings.Contains(strings.ToLower(head), "transfer-encoding: chunked") {
		return "", "", errAnswer // not in HTTP/1.0
	}
	return body, head, nil
}

func read(head, body string) (Forecast, error) {
	f, date, err := parse(body)
	if err != nil {
		return f, err
	}
	// "current" is up to 15 minutes old. The server's clock is better.
	if m, ok := clock(head, date.offset); ok {
		f.Minute = m
	}
	return f, nil
}

// clock finds the Date header's time, as minutes of the local day.
func clock(head string, offset int) (int16, bool) {
	for _, l := range strings.Split(head, "\r\n") {
		name, v, _ := strings.Cut(l, ":")
		if !strings.EqualFold(name, "date") {
			continue
		}
		// Thu, 24 Dec 2026 00:13:19 GMT
		p := strings.Fields(v)
		if len(p) < 5 || len(p[4]) < 5 {
			return 0, false
		}
		h, err1 := strconv.Atoi(p[4][:2])
		m, err2 := strconv.Atoi(p[4][3:5])
		return int16(((h*60+m+offset/60)%1440 + 1440) % 1440), err1 == nil && err2 == nil
	}
	return 0, false
}

type place struct{ offset int } // seconds east of Greenwich

// parse reads the four tables: the place, now, the hours and the days. Each
// begins with a line of names, and an empty line ends it.
func parse(s string) (f Forecast, p place, err error) {
	r := reader{rest: s}
	r.next() // names
	if r.next() {
		r.field(3)
		p.offset = r.int(3)
	}
	r.table()
	if r.next() {
		f.Minute = r.minute(0)
		f.Temp, f.Feels, f.Humidity = r.tenths(1), r.tenths(2), int8(r.int(3))
		f.Night, f.Code = r.int(4) == 0, Code(r.int(5))
		f.Wind, f.WindFrom, f.Pressure = r.tenths(6), int16(r.int(7)), r.tenths(8)
	}
	r.table()
	for i := range f.Hours {
		if !r.next() {
			return f, p, errAnswer
		}
		f.Hours[i] = Hour{Hour: int8(r.minute(0) / 60), Temp: r.tenths(1), Code: Code(r.int(2)), Rain: int8(r.int(3)), Night: r.int(4) == 0}
	}
	r.table()
	for i := range f.Days {
		if !r.next() {
			return f, p, errAnswer
		}
		f.Days[i] = Day{
			Weekday: r.weekday(0), Code: Code(r.int(1)), High: r.tenths(2), Low: r.tenths(3),
			Sunrise: r.minute(4), Sunset: r.minute(5), UV: r.tenths(6), Rain: int8(r.int(7)),
		}
		// Where the sun doesn't rise or set, both are midnight.
		if d := &f.Days[i]; d.Sunrise == d.Sunset {
			d.Sunrise, d.Sunset = -1, -1
		}
	}
	if r.bad {
		return f, p, errAnswer
	}
	return f, p, nil
}

type reader struct {
	rest, line string
	bad        bool
}

// next goes to the next line, and reports whether it has anything in it.
func (r *reader) next() bool {
	r.line, r.rest, _ = strings.Cut(r.rest, "\n")
	r.line = strings.TrimSuffix(r.line, "\r")
	return r.line != ""
}

// table skips to the first line below the next table's names.
func (r *reader) table() {
	for r.next() {
	}
	r.next()
}

func (r *reader) field(n int) string {
	s := r.line
	for ; n > 0; n-- {
		_, after, ok := strings.Cut(s, ",")
		if !ok {
			r.bad = true
			return ""
		}
		s = after
	}
	s, _, _ = strings.Cut(s, ",")
	return s
}

// tenths reads a number. One that is missing, which the service writes as an
// empty field or NaN, counts as 0.
func (r *reader) tenths(n int) Tenths {
	s := r.field(n)
	if s == "" || strings.EqualFold(s, "nan") || s == "null" {
		return 0
	}
	v, err := strconv.ParseFloat(s, 32)
	if err != nil || v > 1e6 || v < -1e6 {
		r.bad = true
		return 0
	}
	if v < 0 {
		return Tenths(v*10 - 0.5)
	}
	return Tenths(v*10 + 0.5)
}

func (r *reader) int(n int) int {
	v := int(r.tenths(n))
	return v / 10
}

// minute reads the time of 2026-12-24T08:05.
func (r *reader) minute(n int) int16 {
	s := r.field(n)
	if len(s) < 16 {
		return -1
	}
	h, err1 := strconv.Atoi(s[11:13])
	m, err2 := strconv.Atoi(s[14:16])
	if err1 != nil || err2 != nil {
		r.bad = true
	}
	return int16(h*60 + m)
}

func (r *reader) weekday(n int) int8 {
	s := r.field(n)
	if len(s) < 10 {
		r.bad = true
		return 0
	}
	y, err1 := strconv.Atoi(s[:4])
	m, err2 := strconv.Atoi(s[5:7])
	d, err3 := strconv.Atoi(s[8:10])
	if err1 != nil || err2 != nil || err3 != nil {
		r.bad = true
		return 0
	}
	return int8(time.Date(y, time.Month(m), d, 12, 0, 0, 0, time.UTC).Weekday())
}
