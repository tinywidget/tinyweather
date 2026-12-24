package forecast

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

const searchHost = "geocoding-api.open-meteo.com"

// Search finds places by the start of their name. No places is not an error.
func Search(name string) (found []Area, err error) {
	err = get(searchHost, "/v1/search?count=8&language=en&format=json&name="+escape(name), func(body, _ string) (err error) {
		found, err = parsePlaces(body)
		return err
	})
	return found, err
}

// escape makes text fit for a web address.
func escape(s string) string {
	const hex = "0123456789ABCDEF"
	var b []byte
	for i := range len(s) {
		c := s[i]
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			b = append(b, c)
		} else {
			b = append(b, '%', hex[c>>4], hex[c&15])
		}
	}
	return string(b)
}

// parsePlaces reads the search's JSON. encoding/json would need more memory
// than is left on the board while Wi-Fi runs.
func parsePlaces(s string) ([]Area, error) {
	j := json{s: s}
	var found []Area
	j.object(func(key string) {
		if key != "results" {
			j.skip()
			return
		}
		j.list(func() {
			var a Area
			var state, country string
			j.object(func(key string) {
				switch key {
				case "name":
					a.Name = short(j.text())
				case "admin1":
					state = j.text()
				case "country":
					country = j.text()
				case "latitude":
					a.Lat = j.degrees()
				case "longitude":
					a.Lon = j.degrees()
				default:
					j.skip()
				}
			})
			if state != "" && country != "" {
				state += ", "
			}
			a.Region = short(state + country)
			if a.Name != "" && a.Lat != "" && a.Lon != "" {
				found = append(found, a)
			}
		})
	})
	if j.bad {
		return nil, errAnswer
	}
	return found, nil
}

// MaxName is how many bytes a found place's Name and Region have at most.
const MaxName = 40

// short cuts text to MaxName, and writes letters that the screen's font lacks
// as similar ones it has.
func short(s string) string {
	var b []byte
	for _, r := range s {
		switch {
		case r >= 0x100 && r < 0x180:
			r = rune(plain[r-0x100])
		case r == 'Ș', r == 'ș', r == 'Ț', r == 'ț':
			r = rune("SsTt"[r-'Ș'])
		}
		if len(b)+utf8.RuneLen(r) > MaxName {
			break
		}
		b = utf8.AppendRune(b, r)
	}
	return string(b)
}

// plain has a letter for each character from U+0100 to U+017F.
const plain = "AaAaAaCcCcCcCcDdDdEeEeEeEeEeGgGgGgGgHhHhIiIiIiIiIiIiJjKkkLlLlLlLlLl" +
	"NnNnNnnNnOoOoOoOoRrRrRrSsSsSsSsTtTtTtUuUuUuUuUuUuWwYyYZzZzZzs"

// json reads JSON from its start to its end, without building anything. After
// something it can't read, bad is set and it is at the end.
type json struct {
	s     string
	bad   bool
	depth int
}

func (j *json) fail() { j.bad, j.s = true, "" }

// peek is the next character that isn't a space, or 0 at the end.
func (j *json) peek() byte {
	j.s = strings.TrimLeft(j.s, " \t\r\n")
	if j.s == "" {
		return 0
	}
	return j.s[0]
}

func (j *json) take(c byte) bool {
	if j.peek() != c {
		return false
	}
	j.s = j.s[1:]
	return true
}

// items calls item for each of the things between two brackets.
func (j *json) items(open, end byte, item func()) {
	j.depth++
	defer func() { j.depth-- }()
	if j.depth > 8 || !j.take(open) {
		j.fail()
		return
	}
	if j.take(end) {
		return
	}
	for {
		item()
		if j.take(end) {
			return
		}
		if !j.take(',') {
			j.fail()
			return
		}
	}
}

func (j *json) list(item func()) { j.items('[', ']', item) }

// object calls member for each key. It has to read the value.
func (j *json) object(member func(key string)) {
	j.items('{', '}', func() {
		key := j.text()
		if !j.take(':') {
			j.fail()
			return
		}
		member(key)
	})
}

func (j *json) skip() {
	switch j.peek() {
	case '{':
		j.object(func(string) { j.skip() })
	case '[':
		j.list(j.skip)
	case '"':
		j.text()
	default:
		j.word()
	}
}

// word reads a number, true, false or null.
func (j *json) word() string {
	j.peek()
	n := strings.IndexAny(j.s, ",]} \t\r\n")
	if n <= 0 {
		j.fail()
		return ""
	}
	w := j.s[:n]
	j.s = j.s[n:]
	return w
}

func (j *json) degrees() string {
	v, err := strconv.ParseFloat(j.word(), 64)
	if err != nil || !(v >= -180 && v <= 180) {
		j.fail()
		return ""
	}
	return strconv.FormatFloat(v, 'f', 3, 64) // to about 100 m
}

func (j *json) text() string {
	if !j.take('"') {
		j.fail()
		return ""
	}
	var b []byte
	for i := 0; i < len(j.s); i++ {
		switch c := j.s[i]; c {
		case '"':
			if b == nil {
				b = []byte(j.s[:i])
			}
			j.s = j.s[i+1:]
			return string(b)
		case '\\':
			if b == nil {
				b = append(make([]byte, 0, i+16), j.s[:i]...)
			}
			i++
			if i == len(j.s) {
				break
			}
			switch e := j.s[i]; e {
			case 'u':
				if i+5 > len(j.s) {
					j.fail()
					return ""
				}
				r, err := strconv.ParseUint(j.s[i+1:i+5], 16, 32)
				if err != nil {
					j.fail()
					return ""
				}
				b = utf8.AppendRune(b, rune(r)) // halves of a pair become U+FFFD
				i += 4
			case 'n', 't', 'r', 'b', 'f':
				b = append(b, ' ')
			default:
				b = append(b, e)
			}
		default:
			if b != nil {
				b = append(b, c)
			}
		}
	}
	j.fail() // no closing quote
	return ""
}
