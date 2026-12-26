//go:build rk3506

package store

import (
	"tinygo_rk3506/flash"
)

// The settings are in the last two blocks of the partition that the board
// starts from. The program is at its start and may take up the rest.
const first = 20<<20/flash.BlockSize - 2

// Default is the board's flash.
func Default() Flash {
	c, err := flash.Open()
	return &nand{c, err}
}

type nand struct {
	chip *flash.Chip
	err  error
}

func (f *nand) Read(n int, p []byte) error {
	if f.err != nil {
		return f.err
	}
	err := f.chip.Read((first+n)*flash.PagesPerBlock, p)
	if err == flash.ErrDamaged {
		// The power went during a write or an erase. The other sector has
		// the settings, and the next write to this one erases it.
		for i := range p {
			p[i] = 0xFF
		}
		return nil
	}
	return err
}

func (f *nand) Write(n int, p []byte) error {
	if f.err != nil {
		return f.err
	}
	if err := f.chip.Erase(first + n); err != nil || len(p) == 0 {
		return err
	}
	return f.chip.Write((first+n)*flash.PagesPerBlock, p)
}
