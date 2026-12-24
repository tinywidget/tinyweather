package store

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"strings"
	"testing"
)

// memory is flash that fails after a number of writes.
type memory struct {
	s    [2][Size]byte
	left int
}

func blank() *memory {
	m := &memory{left: 1 << 30}
	for i := range m.s {
		for j := range m.s[i] {
			m.s[i][j] = 0xFF
		}
	}
	return m
}

func (m *memory) Read(n int, p []byte) error { copy(p, m.s[n][:]); return nil }
func (m *memory) Write(n int, p []byte) error {
	if m.left == 0 {
		return errors.New("power cut")
	}
	m.left--
	for j := range m.s[n] {
		m.s[n][j] = 0xFF
	}
	copy(m.s[n][:], p)
	return nil
}

func TestSaveAndOpen(t *testing.T) {
	m := blank()
	s, set, err := Open(m)
	if err != nil || set != (Settings{}) {
		t.Fatal(set, err)
	}
	for i := range 5 {
		want := Settings{Area: "Tokyo", Metric: i%2 == 0, Clock24: true, SSID: strings.Repeat("n", 32), Password: strings.Repeat("p", 63-i)}
		if err := s.Save(want); err != nil {
			t.Fatal(err)
		}
		if _, got, err := Open(m); got != want || err != nil {
			t.Fatalf("got %+v, %v", got, err)
		}
	}
}

func TestForgottenPasswordIsGone(t *testing.T) {
	m := blank()
	s, _, _ := Open(m)
	s.Save(Settings{SSID: "home", Password: "secret-password"})
	s.Save(Settings{})
	for i := range m.s {
		if bytes.Contains(m.s[i][:], []byte("secret")) {
			t.Errorf("sector %d still has the password", i)
		}
	}
}

func TestPowerCut(t *testing.T) {
	for left := range 3 {
		m := blank()
		s, _, _ := Open(m)
		s.Save(Settings{Area: "old"})
		m.left = left
		s.Save(Settings{Area: "new"})
		_, got, err := Open(m)
		if err != nil || got.Area != "old" && got.Area != "new" {
			t.Errorf("cut after %d writes: %+v, %v", left, got, err)
		}
	}
}

func TestForeignDataStays(t *testing.T) {
	m := blank()
	copy(m.s[1][:], "someone else's")
	s, _, err := Open(m)
	if err != ErrForeign {
		t.Error(err)
	}
	before := m.s
	if s.Save(Settings{Area: "x"}) != ErrForeign || m.s != before {
		t.Error("wrote over foreign data")
	}
}

func TestDamaged(t *testing.T) {
	m := blank()
	s, _, _ := Open(m)
	s.Save(Settings{Area: "Cairo", SSID: "a", Password: "b"})
	for i := 4; i < 25; i++ { // up to the end of the checksum
		d := *m
		d.s[0][i] ^= 0x10
		if _, got, _ := Open(&d); got != (Settings{}) {
			t.Errorf("byte %d damaged, still got %+v", i, got)
		}
	}
}

// oldRecord was written by the first version, which knew no cities.
const oldRecord = "TWx1\x03\x00\x00\x00\x18\x00\x02\x06Denver\x04home\x0asecret1234"

func TestReadsOldSettings(t *testing.T) {
	m := blank()
	b := binary.LittleEndian.AppendUint32([]byte(oldRecord), crc32.ChecksumIEEE([]byte(oldRecord)))
	copy(m.s[1][:], b)
	s, set, err := Open(m)
	want := Settings{Area: "Denver", Clock24: true, SSID: "home", Password: "secret1234"}
	if err != nil || set != want {
		t.Fatalf("got %+v, %v", set, err)
	}
	set.Cities[0] = City{"Boulder", "Colorado, United States", "40.015", "-105.271"}
	if err := s.Save(set); err != nil {
		t.Fatal(err)
	}
	if _, got, _ := Open(m); got != set {
		t.Errorf("got %+v", got)
	}
}

func TestFullOfCities(t *testing.T) {
	m := blank()
	s, set, _ := Open(m)
	set.Area, set.SSID, set.Password = strings.Repeat("a", 64), strings.Repeat("s", 32), strings.Repeat("p", 63)
	for i := range set.Cities {
		set.Cities[i] = City{strings.Repeat("n", 40), strings.Repeat("r", 40), "-89.123", "-179.123"}
	}
	if err := s.Save(set); err != nil {
		t.Fatal(err)
	}
	if _, got, _ := Open(m); got != set {
		t.Error("not the same")
	}
}
