//go:build tinygo && bench

package main

import (
	"runtime"
	"time"
	"unsafe"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyweather/store"
	"tinyweather/ui"
)

// With -tags=bench, a pretend finger uses the app, and the time that each
// thing takes goes to the serial port. If a network is saved, the bench joins it and
// also searches and fetches. It leaves the settings in the flash alone.

// scratch has a copy of the settings, for the bench to change.
type scratch [2][store.Size]byte

func flash() store.Flash {
	s := new(scratch)
	for i := range s {
		if err := store.Default().Read(i, s[i][:]); err != nil {
			println("flash:", err.Error())
		}
	}
	return s
}

func (s *scratch) Read(n int, p []byte) error { copy(p, s[n][:]); return nil }

func (s *scratch) Write(n int, p []byte) error {
	for i := range s[n] {
		s[n][i] = 0xFF
	}
	copy(s[n][:], p)
	return nil
}

//go:linkname freeRangeStats runtime.freeRangeStats
func freeRangeStats(dump bool) (free, largest uintptr)

// guards are pieces of memory with a known content, to find out if something
// else writes there. They stay the same all the time: the garbage collector
// often takes something old on a stack for a pointer to one, and keeps it.
var guards [4][]uint32

func pattern(round, i, j int) uint32 { return uint32(round*7919+i*104729+j) * 2654435761 }

func setGuards(round int) {
	print("  guards at")
	for i := range guards {
		if guards[i] == nil {
			guards[i] = make([]uint32, 6<<10)
		}
		for j := range guards[i] {
			guards[i][j] = pattern(round, i, j)
		}
		print(" ", uintptr(unsafe.Pointer(&guards[i][0])))
	}
	println()
}

func checkGuards(round int) {
	bad := 0
	for i := range guards {
		for j, v := range guards[i] {
			if v != pattern(round, i, j) {
				if bad++; bad < 10 {
					println("DAMAGE at", uintptr(unsafe.Pointer(&guards[i][j])), "is", v)
				}
			}
		}
	}
	println("  damaged words", bad)
}

// stacks tells how many bytes at the end of each goroutine's stack were never
// used. TinyGo puts a certain number at the end of a stack, and the rest is
// zero until something is there. Stacks of goroutines that ended may show too.
func stacks() {
	const canary = 0xb83bf575
	print("  stack bytes never used:")
	start, end := memoryEnds()
	for p := (start + 15) &^ 15; p+4096 < end; p += 16 {
		if *(*uint32)(unsafe.Pointer(p)) != canary {
			continue
		}
		q := p + 4
		for q < end && *(*uint32)(unsafe.Pointer(q)) == 0 {
			q += 4
		}
		print(" ", q-p)
	}
	println()
}

// part is something the finger does, in steps of one frame.
type part struct {
	name  string
	steps int
	at    func(n int) (x, y int, down bool)
	do    func(app *tw.App) // at the start
}

// towns are the ones to add, one in a round. Every third round removes one, and
// in the end there is no room.
var towns = []string{"Springfield", "Houston", "Paris", "Portland", "Lodz", "Boulder", "Berlin", "Quito", "Perth", "Nairobi", "Oslo", "Lima", "Kyoto"}
var town int

func tap(x, y int) func(int) (int, int, bool) {
	return func(n int) (int, int, bool) { return x, y, n < 5 }
}

func none(int) (int, int, bool) { return 0, 0, false }

type timed struct {
	*screen
	part, step  int
	began, last time.Time
	drawn, late int
	worst, sum  time.Duration
	idle        bool
}

func (t *timed) Read() (x, y int, down bool, err error) {
	t.screen.Read()
	x, y, down = parts[t.part].at(t.step)
	return x, y, down, nil
}

func (t *timed) Show(changed []paint.Rect) error {
	d := time.Since(t.began)
	t.worst, t.sum, t.drawn = max(t.worst, d), t.sum+d, t.drawn+1
	err := t.screen.Show(changed)
	now := time.Now()
	if !t.idle && now.Sub(t.last) > 25*time.Millisecond {
		t.late++
	}
	t.last, t.idle = now, false
	return err
}

func run(board *screen, root *ui.Weather) error {
	t := &timed{screen: board, idle: true}
	app := tw.NewApp(t, t, root)
	app.SetTheme(&ui.Theme)
	var m runtime.MemStats
	tick := time.Now()
	for round := 0; ; round++ {
		setGuards(round)
		for t.part = range parts {
			t.drawn, t.late, t.worst, t.sum = 0, 0, 0, 0
			runtime.ReadMemStats(&m)
			before := m.Mallocs
			turned, waited := turning(board)
			if do := parts[t.part].do; do != nil {
				do(app)
			}
			for t.step = 0; t.step < parts[t.part].steps; t.step++ {
				t.began = time.Now()
				drawn, err := app.Step()
				if err != nil {
					return err
				}
				if time.Since(tick) >= time.Second {
					tick = time.Now()
					root.Tick()
				}
				if !drawn {
					t.idle = true
					time.Sleep(16 * time.Millisecond)
				}
			}
			runtime.ReadMemStats(&m)
			all, waiting := turning(board)
			println(round, parts[t.part].name+": frames", t.drawn, "late", t.late,
				"mean us", int(t.sum.Microseconds())/max(t.drawn, 1), "worst us", int(t.worst.Microseconds()),
				"turning us", int((all-turned).Microseconds())/max(t.drawn, 1), "of it waiting", int((waiting-waited).Microseconds())/max(t.drawn, 1),
				"allocations", m.Mallocs-before, "heap", m.HeapInuse, "of", m.HeapSys)
		}
		println("Wi-Fi state", wireless.Status().State, "(2 is connected)")
		checkGuards(round)
		runtime.GC()
		runtime.ReadMemStats(&m)
		println("round", round, "after collecting: heap", m.HeapInuse, "of", m.HeapSys)
		free, largest := freeRangeStats(false)
		println("  free blocks", free, "largest", largest) // of 16 bytes
		stacks()
	}
}
