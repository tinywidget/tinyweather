// Command artconv turns the pictures in art/src into Go code for the app:
// the scenes and their thumbnails as RGB565, the icons with transparency.
//
// From the project root:
//
//	go run ./tools/artconv
//
// go:embed would be simpler, but TinyGo 0.45 can't link it for the ESP32-P4.
package main

import (
	"bufio"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const (
	sceneW, sceneH = 480, 560
	fullH          = 596 // the scene before its bottom is cut off
	thumbW, thumbH = 96, 60
	fade           = 150 // rows at the bottom that fade into the page
)

// page is the app's background, which the scenes fade into: Surface in
// ui/theme.go, 0x0E1624, as RGB565 has it.
var page = px{1.0 / 31, 5.0 / 63, 4.0 / 31, 1}

// scenes, with how much to darken the sky (0 to 1) so that white text can be
// read on it.
var scenes = []struct {
	name  string
	shade float64
}{
	{"clear_day", 0.10}, {"clear_night", 0}, {"partly_day", 0.42}, {"partly_night", 0},
	{"cloudy_day", 0.45}, {"cloudy_night", 0.1}, {"fog", 0.55}, {"rain_day", 0.15}, {"rain_night", 0},
	{"snow_day", 0.55}, {"snow_night", 0}, {"storm", 0},
}

var icons = []string{"clear_day", "clear_night", "partly_day", "partly_night", "cloudy", "fog", "rain", "snow", "storm"}

// px is a pixel with channels from 0 to 1, multiplied by alpha.
type px struct{ r, g, b, a float64 }

type pic struct {
	w, h int
	p    []px
}

func main() {
	log.SetFlags(0)
	var wg sync.WaitGroup
	for _, s := range scenes {
		wg.Go(func() {
			src := load(s.name)
			img := resize(src, sceneW, fullH)
			img.h, img.p = sceneH, img.p[:sceneW*sceneH]
			for y := range img.h {
				dark := s.shade * (1 - smooth(float64(y)/(0.62*sceneH)))
				out := smooth(float64(y-(sceneH-fade)) / fade)
				for x := range img.w {
					c := &img.p[y*img.w+x]
					*c = mix(*c, px{0.05, 0.09, 0.18, 1}, dark)
					*c = mix(*c, page, out)
				}
			}
			write("scene_"+s.name, "Scene", s.name, img, false)
			small := resize(src, thumbW, thumbW*fullH/sceneW)
			top := small.h * 25 / 100
			small.p, small.h = small.p[top*thumbW:(top+thumbH)*thumbW], thumbH
			write("thumb_"+s.name, "Thumb", s.name, small, false)
		})
	}
	for _, name := range icons {
		wg.Go(func() {
			src := load("icon_" + name)
			cut(src)
			write("icon_"+name, "Icon", name, resize(src, 48, 48), true)
			write("large_"+name, "Large", name, resize(src, 136, 136), true)
		})
	}
	wg.Wait()
}

func smooth(t float64) float64 {
	t = min(max(t, 0), 1)
	return t * t * (3 - 2*t)
}

func mix(a, b px, t float64) px {
	return px{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t, a.a + (b.a-a.a)*t}
}

func load(name string) *pic {
	f, err := os.Open(filepath.Join("art/src", name+".jpeg"))
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	m, _, err := image.Decode(bufio.NewReader(f))
	if err != nil {
		log.Fatal(name, ": ", err)
	}
	b := m.Bounds()
	out := &pic{b.Dx(), b.Dy(), make([]px, b.Dx()*b.Dy())}
	for y := range out.h {
		for x := range out.w {
			r, g, bl, _ := m.At(b.Min.X+x, b.Min.Y+y).RGBA()
			out.p[y*out.w+x] = px{float64(r) / 65535, float64(g) / 65535, float64(bl) / 65535, 1}
		}
	}
	return out
}

// cut makes the magenta background clear. A pixel is as solid as it is not
// magenta, which also gives soft edges; the background's share is then taken
// out of its colour.
func cut(p *pic) {
	for i, c := range p.p {
		m := (min(c.r, c.b) - c.g) / 0.95
		a := 1 - min(max((m-0.04)/0.90, 0), 1)
		if a <= 0.03 {
			p.p[i] = px{}
			continue
		}
		back := 1 - a
		p.p[i] = px{min(max(c.r-back, 0), a), min(c.g, a), min(max(c.b-back, 0), a), a}
	}
}

// resize averages all source pixels under each new one.
func resize(p *pic, w, h int) *pic {
	out := &pic{w, h, make([]px, w*h)}
	sx, sy := float64(p.w)/float64(w), float64(p.h)/float64(h)
	for y := range h {
		for x := range w {
			var sum px
			var area float64
			y0, y1 := float64(y)*sy, float64(y+1)*sy
			x0, x1 := float64(x)*sx, float64(x+1)*sx
			for v := int(y0); v < p.h && float64(v) < y1; v++ {
				hv := min(y1, float64(v+1)) - max(y0, float64(v))
				for u := int(x0); u < p.w && float64(u) < x1; u++ {
					k := hv * (min(x1, float64(u+1)) - max(x0, float64(u)))
					c := p.p[v*p.w+u]
					sum.r, sum.g, sum.b, sum.a = sum.r+c.r*k, sum.g+c.g*k, sum.b+c.b*k, sum.a+c.a*k
					area += k
				}
			}
			out.p[y*w+x] = px{sum.r / area, sum.g / area, sum.b / area, sum.a / area}
		}
	}
	return out
}

// bayer spreads rounding errors over 4x4 pixels, so that skies have no bands.
var bayer = [16]float64{0, 8, 2, 10, 12, 4, 14, 6, 3, 11, 1, 9, 15, 7, 13, 5}

func write(file, kind, name string, p *pic, alpha bool) {
	var pix, al []byte
	seen := image.NewNRGBA(image.Rect(0, 0, p.w, p.h))
	for y := range p.h {
		for x := range p.w {
			c := p.p[y*p.w+x]
			if c.a > 0 { // straight colours, not multiplied by alpha
				c.r, c.g, c.b = c.r/c.a, c.g/c.a, c.b/c.a
			}
			d := (bayer[y%4*4+x%4]+0.5)/16 - 0.5
			q := func(v, top float64) uint16 {
				return uint16(min(max(math.Round(v*top+d), 0), top))
			}
			v := q(c.r, 31)<<11 | q(c.g, 63)<<5 | q(c.b, 31)
			pix = append(pix, byte(v), byte(v>>8))
			n := byte(math.Round(c.a * 15))
			if x%2 == 0 {
				al = append(al, n<<4)
			} else {
				al[len(al)-1] |= n
			}
			o := seen.PixOffset(x, y)
			seen.Pix[o], seen.Pix[o+1], seen.Pix[o+2], seen.Pix[o+3] = byte(v>>11<<3), byte(v>>5&63<<2), byte(v&31<<3), n*17
		}
	}

	f, err := os.Create(filepath.Join("art", file+"_gen.go"))
	if err != nil {
		log.Fatal(err)
	}
	w := bufio.NewWriter(f)
	fmt.Fprintf(w, "// Code generated by tools/artconv. DO NOT EDIT.\n\npackage art\n\nimport \"github.com/tinywidget/tinywidget/paint\"\n\n")
	fmt.Fprintf(w, "var %s = &paint.Picture{W: %d, H: %d, Pix: %s", kind+camel(name), p.w, p.h, quote(pix))
	if alpha {
		fmt.Fprintf(w, ", Alpha: %s", quote(al))
	}
	fmt.Fprintf(w, "}\n")
	if err := w.Flush(); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}

	os.MkdirAll("art/preview", 0o755)
	g, err := os.Create(filepath.Join("art/preview", file+".png"))
	if err != nil {
		log.Fatal(err)
	}
	defer g.Close()
	if err := png.Encode(g, seen); err != nil {
		log.Fatal(err)
	}
}

func camel(s string) string {
	var b strings.Builder
	for _, w := range strings.Split(s, "_") {
		b.WriteString(strings.ToUpper(w[:1]) + w[1:])
	}
	return b.String()
}

// quote writes bytes as a Go string, as short as is simple.
func quote(b []byte) string {
	const hex = "0123456789abcdef"
	out := make([]byte, 0, len(b)*3)
	out = append(out, '"')
	for _, c := range b {
		if c >= ' ' && c < 0x7f && c != '"' && c != '\\' {
			out = append(out, c)
		} else {
			out = append(out, '\\', 'x', hex[c>>4], hex[c&15])
		}
	}
	return string(append(out, '"'))
}
