//go:build rk3506

package store

// Default is in RAM, so settings last until the board restarts. The board's
// flash holds its Linux, which this leaves alone.
func Default() Flash {
	r := new(ram)
	r.Write(0, nil)
	r.Write(1, nil)
	return r
}

type ram [2][Size]byte

func (r *ram) Read(n int, p []byte) error { copy(p, r[n][:]); return nil }

func (r *ram) Write(n int, p []byte) error {
	for i := range r[n] {
		r[n][i] = 0xFF
	}
	copy(r[n][:], p)
	return nil
}
