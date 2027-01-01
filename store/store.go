// Package store keeps the app's settings where they survive a restart: in the
// last two sectors of the board's flash (of the partition "boot" on the Lyra), or
// in a file on a PC. The Radxa ZERO 3E only keeps them in memory.
//
// The Wi-Fi password is among them, not encrypted.
package store

import (
	"encoding/binary"
	"errors"
)

// Settings is what is kept.
type Settings struct {
	Area     string // its name
	Metric   bool   // °C and km/h instead of °F and mph
	Clock24  bool
	Manual   bool // don't update by itself
	SSID     string
	Password string
	Cities   [MaxCities]City // the person's own; those without a name are free
}

// MaxCities is how many cities there is room for.
const MaxCities = 8

// City is a place that the person added.
type City struct{ Name, Region, Lat, Lon string }

// Flash is the memory for the settings: two sectors, 0 and 1.
type Flash interface {
	Read(sector int, p []byte) error
	// Write erases the sector and writes p to its start. An empty p just
	// erases.
	Write(sector int, p []byte) error
}

// Size is the most that is read from or written to a sector.
const Size = 1024

// ErrForeign means that something else is stored where the settings should go.
var ErrForeign = errors.New("the flash holds something else, so settings are not saved")

const magic = "TWx1"

// A record is the magic, a number that counts up, the length of what follows,
// the settings, and a checksum of it all.
const header = 4 + 4 + 2

// Store writes the two sectors by turns, so that a power cut in the middle
// leaves the older settings.
type Store struct {
	flash   Flash
	seq     uint32
	last    int // the sector with the newest settings, or -1
	foreign bool

	// buf is for a record. It is here because later there may be no free piece
	// of memory on the board that is big enough.
	buf [Size]byte
}

// Open reads the settings. If there are none yet, they are the zero Settings.
func Open(f Flash) (*Store, Settings, error) {
	s := &Store{flash: f, last: -1}
	var found Settings
	buf := s.buf[:]
	defer clear(buf)
	for sector := range 2 {
		if err := f.Read(sector, buf); err != nil {
			return s, found, err
		}
		if string(buf[:4]) != magic {
			for _, b := range buf {
				if b != 0xFF {
					s.foreign = true
				}
			}
			continue
		}
		if set, seq, ok := decode(buf); ok && (s.last < 0 || int32(seq-s.seq) > 0) {
			s.last, s.seq, found = sector, seq, set
		}
	}
	if s.foreign {
		return s, found, ErrForeign
	}
	return s, found, nil
}

// Save writes the settings and then erases the ones before, so that a
// password that was forgotten is really gone.
func (s *Store) Save(set Settings) error {
	if s.foreign {
		return ErrForeign
	}
	to := 0
	if s.last == 0 {
		to = 1
	}
	defer clear(s.buf[:]) // there is a password in it
	rec, err := encode(s.buf[:], set, s.seq+1)
	if err != nil {
		return err
	}
	if err := s.flash.Write(to, rec); err != nil {
		return err
	}
	check := s.buf[:]
	clear(check)
	if err := s.flash.Read(to, check); err != nil {
		return err
	}
	if got, _, ok := decode(check); !ok || got != set {
		return errors.New("the settings could not be written to the flash")
	}
	old := s.last
	s.last, s.seq = to, s.seq+1
	if old >= 0 {
		return s.flash.Write(old, nil)
	}
	return nil
}

// encode makes a record in buf, which has the length Size.
func encode(buf []byte, set Settings, seq uint32) ([]byte, error) {
	b := buf[:header]
	copy(b, magic)
	binary.LittleEndian.PutUint32(b[4:], seq)
	var flags byte
	for i, on := range [...]bool{set.Metric, set.Clock24, set.Manual} {
		if on {
			flags |= 1 << i
		}
	}
	b = append(b, flags)
	for _, s := range [...]string{set.Area, set.SSID, set.Password} {
		if len(s) > 64 {
			return nil, errors.New("a setting is too long to save")
		}
		b = append(b, byte(len(s)))
		b = append(b, s...)
	}
	for _, c := range set.Cities {
		if c.Name == "" {
			continue
		}
		for _, s := range [...]string{c.Name, c.Region, c.Lat, c.Lon} {
			if len(s) > 40 {
				return nil, errors.New("a city's name is too long to save")
			}
			b = append(b, byte(len(s)))
			b = append(b, s...)
		}
	}
	if len(b)+4 > Size {
		return nil, errors.New("there are too many settings to save")
	}
	binary.LittleEndian.PutUint16(b[8:], uint16(len(b)-header))
	b = binary.LittleEndian.AppendUint32(b, checksum(b))
	for len(b)%4 != 0 { // flash is written in words
		b = append(b, 0xFF)
	}
	return b, nil
}

// checksum is crc32.ChecksumIEEE, without the 8 KB of tables that one makes.
func checksum(p []byte) uint32 {
	c := ^uint32(0)
	for _, b := range p {
		c ^= uint32(b)
		for range 8 {
			c = c>>1 ^ 0xEDB88320&-(c&1)
		}
	}
	return ^c
}

func decode(b []byte) (set Settings, seq uint32, ok bool) {
	if len(b) < header+5 || string(b[:4]) != magic {
		return set, 0, false
	}
	end := header + int(binary.LittleEndian.Uint16(b[8:]))
	if end+4 > len(b) || checksum(b[:end]) != binary.LittleEndian.Uint32(b[end:]) {
		return set, 0, false
	}
	p := b[header:end]
	if len(p) == 0 {
		return set, 0, false
	}
	flags := p[0]
	p = p[1:]
	set.Metric, set.Clock24, set.Manual = flags&1 != 0, flags&2 != 0, flags&4 != 0
	next := func(s *string) bool {
		if len(p) == 0 || len(p) < 1+int(p[0]) {
			return false
		}
		*s = string(p[1 : 1+p[0]])
		p = p[1+p[0]:]
		return true
	}
	if !next(&set.Area) || !next(&set.SSID) || !next(&set.Password) {
		return Settings{}, 0, false
	}
	// Settings from before there were cities end here.
	for i := 0; len(p) > 0; i++ {
		if i == MaxCities {
			return Settings{}, 0, false
		}
		c := &set.Cities[i]
		if !next(&c.Name) || !next(&c.Region) || !next(&c.Lat) || !next(&c.Lon) {
			return Settings{}, 0, false
		}
	}
	return set, binary.LittleEndian.Uint32(b[4:]), true
}
