//go:build esp32p4

package store

import (
	"errors"
	"runtime/interrupt"
	"unsafe"
)

// The chip's ROM has functions for the flash. TinyGo 0.45 uses them on other
// ESP32 chips, but not on this one. Their addresses are in
// targets/jc4880p443.ld, for chip revisions below 3.

//export esp_rom_spiflash_read
func romRead(addr uint32, data *uint32, n uint32) int32

//export esp_rom_spiflash_write
func romWrite(addr uint32, data *uint32, n uint32) int32

//export esp_rom_spiflash_erase_sector
func romErase(sector uint32) int32

//export esp_rom_spiflash_unlock
func romUnlock() int32

type romChip struct{ id, chipSize, blockSize, sectorSize, pageSize, statusMask uint32 }

//go:extern rom_spiflash_legacy_data
var romData *romChip

const (
	flashSize  = 16 << 20
	sectorSize = 4096
	first      = flashSize/sectorSize - 2 // far behind the program
)

var errFlash = errors.New("the flash did not answer")

// Default is the end of the board's flash.
func Default() Flash { return rom{} }

type rom struct{}

// The CPU gets its program from the same flash, so nothing else may run
// during these calls: they are in ROM, and interrupts are off.

func (rom) Read(n int, p []byte) error {
	var buf [Size / 4]uint32
	state := interrupt.Disable()
	romData.chipSize = flashSize
	res := romRead(uint32(first+n)*sectorSize, &buf[0], Size)
	interrupt.Restore(state)
	copy(p, unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), Size))
	if res != 0 {
		return errFlash
	}
	return nil
}

func (rom) Write(n int, p []byte) error {
	var buf [Size / 4]uint32
	if len(p) > Size {
		return errFlash
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(&buf[0])), Size), p)
	state := interrupt.Disable()
	defer interrupt.Restore(state)
	romData.chipSize = flashSize
	romUnlock()
	if romErase(uint32(first+n)) != 0 {
		return errFlash
	}
	if len(p) > 0 && romWrite(uint32(first+n)*sectorSize, &buf[0], uint32(len(p)+3)&^3) != 0 {
		return errFlash
	}
	return nil
}
