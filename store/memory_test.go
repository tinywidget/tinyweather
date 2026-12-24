package store

import (
	"hash/crc32"
	"strings"
	"testing"
)

func TestChecksum(t *testing.T) {
	for _, s := range []string{"", "a", "123456789", strings.Repeat("\xff\x00weather", 100)} {
		if got, want := checksum([]byte(s)), crc32.ChecksumIEEE([]byte(s)); got != want {
			t.Errorf("%.9q: %x, not %x", s, got, want)
		}
	}
}

type sectors [2][Size]byte

func (f *sectors) Read(n int, p []byte) error { copy(p, f[n][:]); return nil }

func (f *sectors) Write(n int, p []byte) error {
	for i := range f[n] {
		f[n][i] = 0xFF
	}
	copy(f[n][:], p)
	return nil
}

// Saving must work when the board has no big piece of memory left. It also
// leaves no password behind in the buffer.
func TestSaveNeedsLittleMemory(t *testing.T) {
	f := &sectors{}
	f.Write(0, nil)
	f.Write(1, nil)
	s, set, err := Open(f)
	if err != nil {
		t.Fatal(err)
	}
	set.Area, set.SSID, set.Password = "Denver", "Living room", "secret"
	for i := range set.Cities {
		set.Cities[i] = City{strings.Repeat("n", 30), strings.Repeat("r", 30), "40.1234", "-105.1234"}
	}
	r := testing.Benchmark(func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			if err := s.Save(set); err != nil {
				b.Fatal(err)
			}
		}
	})
	if r.AllocedBytesPerOp() > 1024 { // only the strings that it reads back
		t.Errorf("a save takes %d bytes", r.AllocedBytesPerOp())
	}
	if s.buf != [Size]byte{} {
		t.Error("the buffer still has the settings")
	}
	if _, got, err := Open(f); err != nil || got != set {
		t.Errorf("read back %v, %v", got, err)
	}
}
