package forecast

import (
	"os"
	"strings"
	"testing"
)

func places(t *testing.T, name string) (string, []Area) {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".http")
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(b), "\r\n\r\n")
	found, err := parsePlaces(body)
	if err != nil {
		t.Fatal(name, err)
	}
	return body, found
}

func TestSearch(t *testing.T) {
	_, found := places(t, "springfield")
	if len(found) != 8 || found[0] != (Area{Name: "Springfield", Region: "Missouri, United States", Lat: "37.215", Lon: "-93.298"}) {
		t.Errorf("found %+v", found)
	}
	if _, found = places(t, "lodz"); len(found) == 0 || found[0].Name != "Lodz" || found[0].Region != "Lódz Voivodeship, Poland" {
		t.Errorf("found %+v", found)
	}
	if _, found = places(t, "nothing"); len(found) != 0 {
		t.Errorf("found %+v", found)
	}
}

func TestSearchBroken(t *testing.T) {
	body, _ := places(t, "springfield")
	for i := range len(body) {
		if _, err := parsePlaces(body[:i]); err == nil {
			t.Fatalf("no error for the first %d bytes", i)
		}
	}
	for _, s := range []string{strings.Repeat("[", 1000), `{"results":` + strings.Repeat("[", 1000), `{"results":[{"name":"\u12"}]}`, `{"results":[{"name":"\`, `{"results":[{"latitude":999}]}`, `{"results":[{"latitude":NaN}]}`} {
		if _, err := parsePlaces(s); err == nil {
			t.Errorf("no error for %.30s", s)
		}
	}
}

func TestText(t *testing.T) {
	j := json{s: `"S\u00e3o \"P\"\/x"`}
	if got := j.text(); got != `São "P"/x` || j.bad {
		t.Errorf("got %q", got)
	}
	if len(plain) != 128 {
		t.Error("plain has", len(plain))
	}
	if got := short("Žižkov Łódź Iași"); got != "Zizkov Lódz Iasi" {
		t.Errorf("got %q", got)
	}
	if got := short(strings.Repeat("ã", 50)); len(got) != MaxName {
		t.Error("too long:", len(got))
	}
	if got := escape("São & x"); got != "S%C3%A3o%20%26%20x" {
		t.Error(got)
	}
}
