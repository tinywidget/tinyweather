package forecast

import (
	"os"
	"strings"
	"testing"
	"unsafe"
)

// What a search found must stay when the next answer comes into the buffer.
func TestNothingKeepsTheBuffer(t *testing.T) {
	file, err := os.ReadFile("testdata/springfield.http")
	if err != nil {
		t.Fatal(err)
	}
	buf := append([]byte(nil), file...)
	body, _, err := split(unsafe.String(&buf[0], len(buf)))
	if err != nil {
		t.Fatal(err)
	}
	found, err := parsePlaces(body)
	if err != nil || len(found) == 0 {
		t.Fatal(len(found), err)
	}
	copies := make([]Area, len(found))
	for i, a := range found {
		copies[i] = Area{Name: strings.Clone(a.Name), Region: strings.Clone(a.Region), Lat: strings.Clone(a.Lat), Lon: strings.Clone(a.Lon)}
	}
	for i := range buf {
		buf[i] = '#'
	}
	for i, a := range found {
		if a.Name != copies[i].Name || a.Region != copies[i].Region || a.Lat != copies[i].Lat || a.Lon != copies[i].Lon {
			t.Errorf("place %d changed with the buffer: %+v", i, a)
		}
	}
}
