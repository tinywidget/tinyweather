package ui

import (
	"math"
	"strconv"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyweather/art"
	"tinyweather/forecast"
)

// centred draws s in the middle of x0 to x1.
func centred(c *paint.Canvas, f *paint.Font, x0, x1, y int, s string, col paint.Color) {
	c.Text(f, (x0+x1-f.Width(s))/2, y, s, col)
}

func right(c *paint.Canvas, f *paint.Font, x, y int, s string, col paint.Color) {
	c.Text(f, x-f.Width(s), y, s, col)
}

func dot(c *paint.Canvas, x, y, radius int, col paint.Color) {
	c.RRect(paint.XYWH(x-radius, y-radius, 2*radius, 2*radius), radius, col)
}

// bigTemp is the temperature in big digits.
type bigTemp struct {
	tw.Node
	text string
}

func (b *bigTemp) set(s string) {
	if s != b.text {
		b.text = s
		b.MarkLayout()
	}
}

// The font has room for descenders, which digits don't have.
const digitsTop, digitsHeight = 24, 100

func (b *bigTemp) Layout(tw.Constraints) tw.Size {
	return tw.Size{W: art.Digits.Width(b.text), H: digitsHeight}
}

func (b *bigTemp) Paint(c *paint.Canvas) { c.Text(art.Digits, 0, -digitsTop, b.text, white) }

// hourCell is one hour in the strip.
type hourCell struct {
	tw.Node
	time, temp, rain string
	icon             *paint.Picture
}

const hourWidth, hourHeight = 76, 140

func (h *hourCell) Layout(tw.Constraints) tw.Size { return tw.Size{W: hourWidth, H: hourHeight} }

func (h *hourCell) Paint(c *paint.Canvas) {
	if h.icon == nil {
		return
	}
	f := h.Theme().Fonts
	centred(c, f[tw.BodySmall], 0, hourWidth, 6, h.time, white)
	c.Picture(h.icon, (hourWidth-h.icon.W)/2, 32)
	centred(c, f[tw.LabelLarge], 0, hourWidth, 84, h.temp, white)
	centred(c, f[tw.BodySmall], 0, hourWidth, 112, h.rain, blue)
}

// chart draws the temperature of the next hours as a curve, with the chance
// of rain as bars below it.
type chart struct {
	tw.Node
	hours [forecast.Hours]forecast.Hour
	units units
	curve [(forecast.Hours-1)*steps + 1]paint.PointF
}

const (
	steps       = 5 // pieces of the curve between two hours
	chartTop    = 34
	chartBottom = 150
	rainTop     = 158
	rainBottom  = 190
	chartHeight = 218
	chartSide   = 14
)

func (h *chart) set(hours [forecast.Hours]forecast.Hour, u units) {
	h.hours, h.units = hours, u
	h.MarkLayout()
}

func (h *chart) Layout(c tw.Constraints) tw.Size {
	s := c.Constrain(tw.Size{W: c.MaxW, H: chartHeight})
	low, high := h.hours[0].Temp, h.hours[0].Temp
	for _, o := range h.hours {
		low, high = min(low, o.Temp), max(high, o.Temp)
	}
	span := float32(max(high-low, 20)) // so that a steady day looks steady
	at := func(i int) float32 {
		i = min(max(i, 0), forecast.Hours-1)
		return chartBottom - 14 - float32(h.hours[i].Temp-low)/span*(chartBottom-chartTop-20)
	}
	for i := range h.curve {
		// Catmull-Rom, which goes through every hour's point.
		n, t := i/steps, float32(i%steps)/steps
		a, b, d, e := at(n-1), at(n), at(n+1), at(n+2)
		y := b + t*(d-a+t*(2*a-5*b+4*d-e+t*(3*(b-d)+e-a)))/2
		h.curve[i] = paint.PointF{X: chartSide + float32(i)*float32(s.W-2*chartSide)/float32(len(h.curve)-1), Y: y}
	}
	return s
}

func (h *chart) Paint(c *paint.Canvas) {
	f := h.Theme().Fonts[tw.BodySmall]
	w := h.Size().W
	step := h.curve[1].X - h.curve[0].X

	// The area below the curve gets fainter further down.
	from, to := max(chartSide, c.Clip.X0-c.Origin.X), min(w-chartSide, c.Clip.X1-c.Origin.X)
	for x := from; x < to; x++ {
		p := (float32(x) - chartSide) / step
		i := min(int(p), len(h.curve)-2)
		y := int(h.curve[i].Y + (h.curve[i+1].Y-h.curve[i].Y)*(p-float32(i)))
		for band := range 4 {
			y1 := y + (chartBottom-y)*(band+1)/4
			c.Fill(paint.Rect{X0: x, Y0: y + (chartBottom-y)*band/4, X1: x + 1, Y1: y1}, amber.WithOpacity(40-band*10))
		}
	}
	c.Polyline(h.curve[:], 4, amber)

	for i := range h.hours {
		x := int(h.curve[min(i*steps, len(h.curve)-1)].X)
		if r := int(h.hours[i].Rain) * (rainBottom - rainTop) / 100; r > 0 {
			c.RRect(paint.Rect{X0: x - 5, Y0: rainBottom - r, X1: x + 6, Y1: rainBottom}, min(3, r/2), blue)
		}
		if i%4 != 2 {
			continue
		}
		y := int(h.curve[i*steps].Y)
		dot(c, x, y, 6, white)
		centred(c, f, x-30, x+31, y-30, h.units.temp(h.hours[i].Temp), white)
		centred(c, f, x-40, x+41, chartHeight-22, h.units.hour(int(h.hours[i].Hour)), soft)
	}
	c.Fill(paint.XYWH(chartSide, rainBottom, w-2*chartSide, 1), track)
}

// dayRow is one day: its name, picture, chance of rain, and a bar from its
// lowest to its highest temperature.
type dayRow struct {
	tw.Node
	name             string
	icon             *paint.Picture
	rain, low, high  string
	from, to         forecast.Tenths // the day's
	weekLow, weekTop forecast.Tenths
}

func (d *dayRow) Layout(c tw.Constraints) tw.Size { return c.Constrain(tw.Size{W: c.MaxW, H: 56}) }

func (d *dayRow) Paint(c *paint.Canvas) {
	if d.icon == nil {
		return
	}
	f, w := d.Theme().Fonts, d.Size().W
	body, small := f[tw.BodyMedium], f[tw.BodySmall]
	y := (56 - body.Height()) / 2
	name, x := d.name, 0
	if w < 380 { // leave more room for the bar
		x = -58
		if name != "Today" {
			name = name[:3]
		}
	}
	c.Text(body, 0, y, name, white)
	c.Picture(d.icon, x+122, 4)
	c.Text(small, x+176, (56-small.Height())/2, d.rain, blue)
	right(c, body, x+268, y, d.low, soft)
	right(c, body, w, y, d.high, white)
	x0, x1 := x+280, w-56
	c.RRect(paint.Rect{X0: x0, Y0: 24, X1: x1, Y1: 32}, 4, track)
	span := max(int(d.weekTop-d.weekLow), 1)
	a := x0 + int(d.from-d.weekLow)*(x1-x0)/span
	b := x0 + int(d.to-d.weekLow)*(x1-x0)/span
	b = min(max(b, a+8), x1)
	c.RRect(paint.Rect{X0: min(a, b-8), Y0: 24, X1: b, Y1: 32}, 4, amber)
}

// scale is a bar in the colours of the UV index, with a mark on it.
type scale struct {
	tw.Node
	uv forecast.Tenths
}

var uvColors = [...]paint.Color{paint.Hex(0x4CC36A), paint.Hex(0xF5D547), paint.Hex(0xF79A3E), paint.Hex(0xE5484D), paint.Hex(0xA45BD6)}

// uvSteps is where each colour begins, in tenths, and where the last one ends.
var uvSteps = [...]int{0, 30, 60, 80, 110, 140}

func (s *scale) Layout(c tw.Constraints) tw.Size { return c.Constrain(tw.Size{W: c.MaxW, H: 20}) }

func (s *scale) Paint(c *paint.Canvas) {
	w := s.Size().W
	for i, col := range uvColors {
		c.RRect(paint.Rect{X0: i * w / 5, Y0: 6, X1: (i+1)*w/5 - 3, Y1: 14}, 4, col)
	}
	uv, band := min(int(s.uv), uvSteps[5]), 0
	for band < 4 && uv >= uvSteps[band+1] {
		band++
	}
	x := band*w/5 + (uv-uvSteps[band])*(w/5)/(uvSteps[band+1]-uvSteps[band])
	x = min(max(x, 10), w-10)
	dot(c, x, 10, 9, card)
	dot(c, x, 10, 7, white)
}

// compass shows where the wind blows to.
type compass struct {
	tw.Node
	from  int
	shaft [2]paint.PointF
	head  [3]paint.PointF
}

const compassSize = 104

func (k *compass) set(from int) {
	k.from = from
	k.MarkLayout()
}

func (k *compass) Layout(tw.Constraints) tw.Size {
	sin, cos := math.Sincos(float64(k.from+180) * math.Pi / 180)
	at := func(along, side float64) paint.PointF {
		return paint.PointF{
			X: float32(compassSize/2 + along*sin + side*cos),
			Y: float32(compassSize/2 - along*cos + side*sin),
		}
	}
	k.shaft = [2]paint.PointF{at(-26, 0), at(26, 0)}
	k.head = [3]paint.PointF{at(12, -12), at(27, 0), at(12, 12)}
	return tw.Size{W: compassSize, H: compassSize}
}

func (k *compass) Paint(c *paint.Canvas) {
	f := k.Theme().Fonts[tw.BodySmall]
	const mid = compassSize / 2
	dot(c, mid, mid, mid, track)
	dot(c, mid, mid, mid-3, card)
	centred(c, f, 0, compassSize, 5, "N", soft)
	centred(c, f, 0, compassSize, compassSize-26, "S", soft)
	centred(c, f, 4, 24, mid-11, "W", soft)
	centred(c, f, compassSize-24, compassSize-4, mid-11, "E", soft)
	c.Polyline(k.shaft[:], 5, blue)
	c.Polyline(k.head[:], 5, blue)
}

// sunPath shows how far the sun is on its way across the sky.
type sunPath struct {
	tw.Node
	rise, set, now int // minutes after midnight
	units          units
	arc            [41]paint.PointF
	done           int // points of the arc that the sun has passed
}

func (s *sunPath) show(rise, set, now int, u units) {
	if s.rise == rise && s.set == set && s.now == now && s.units == u {
		return
	}
	s.rise, s.set, s.now, s.units = rise, set, now, u
	s.MarkLayout()
}

func (s *sunPath) Layout(c tw.Constraints) tw.Size {
	size := c.Constrain(tw.Size{W: c.MaxW, H: 150})
	for i := range s.arc {
		t := float32(i) / float32(len(s.arc)-1)
		s.arc[i] = paint.PointF{X: 44 + t*float32(size.W-88), Y: 112 - 4*t*(1-t)*84}
	}
	s.done = 0
	switch {
	case s.rise < 0 || s.now < s.rise:
	case s.now >= s.set:
		s.done = len(s.arc)
	default:
		s.done = 1 + (s.now-s.rise)*(len(s.arc)-1)/max(s.set-s.rise, 1)
	}
	return size
}

func (s *sunPath) Paint(c *paint.Canvas) {
	f, w := s.Theme().Fonts, s.Size().W
	c.Polyline(s.arc[:], 4, track)
	c.Fill(paint.XYWH(0, 113, w, 1), track)
	if s.rise < 0 {
		centred(c, f[tw.BodySmall], 0, w, 122, "No sunrise or sunset today", soft)
		return
	}
	if s.done > 0 {
		c.Polyline(s.arc[:s.done], 4, amber)
	}
	if s.done > 0 && s.done < len(s.arc) {
		p := s.arc[s.done-1]
		c.Picture(art.IconClearDay, int(p.X)-24, int(p.Y)-24)
	}
	c.Text(f[tw.BodySmall], 4, 122, s.units.time(s.rise), white)
	right(c, f[tw.BodySmall], w-4, 122, s.units.time(s.set), white)
	long := s.set - s.rise
	centred(c, f[tw.BodySmall], 0, w, 122, strconv.Itoa(long/60)+" h "+strconv.Itoa(long%60)+" min of daylight", soft)
}
