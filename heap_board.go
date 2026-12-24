//go:build tinygo

package main

import (
	"runtime/interrupt"
	"unsafe"
)

// The heap has two parts, with 20 KB between them that belong to the chip's ROM
// (see targets/jc4880p443.ld). TinyGo 0.45.0's heap has to be in one piece, so
// growHeap makes the ROM's part look like an object that is never freed. These
// are functions and types of TinyGo's runtime/gc_blocks.go. After an update of
// TinyGo, check that they still work like this.

const (
	block     = 16   // bytes in a block of the heap
	allTails  = 0xF0 // the state of 4 blocks that aren't the last of an object
	allMarked = 0xFF // of 4 blocks that are the last, and in use
)

//go:linkname setHeapEnd runtime.setHeapEnd
func setHeapEnd(end uintptr)

//go:linkname freeRangeStats runtime.freeRangeStats
func freeRangeStats(dump bool) (free, largest uintptr)

//go:linkname popFreeRange runtime.popFreeRange
func popFreeRange(blocks uintptr) unsafe.Pointer

//go:linkname insertFreeRange runtime.insertFreeRange
func insertFreeRange(p unsafe.Pointer, blocks uintptr)

//go:linkname setBlockStates runtime.setBlockStates
func setBlockStates(start, end uintptr, state byte)

//go:extern _heap_start
var heapStart [0]byte

//go:extern _heap_end
var heapEnd [0]byte

//go:extern _rom_end
var romEnd [0]byte

//go:extern _heap_top
var heapTop [0]byte

// blocksIn is how many blocks a heap of that many bytes has. The rest is the
// table of their states, one byte for 4 blocks.
func blocksIn(bytes uintptr) uintptr {
	const each = 4 * block
	return (bytes - (bytes+each)/(1+each)) / block
}

// growHeap adds the second part to the heap. main calls it first, once.
func growHeap() {
	start, end := uintptr(unsafe.Pointer(&heapStart)), uintptr(unsafe.Pointer(&heapEnd))
	rom, top := uintptr(unsafe.Pointer(&romEnd)), uintptr(unsafe.Pointer(&heapTop))
	state := interrupt.Disable()
	defer interrupt.Restore(state)

	// The runtime takes new memory to be zero.
	for p := rom; p < top; p += 4 {
		*(*uint32)(unsafe.Pointer(p)) = 0
	}
	setHeapEnd(top)

	// The new piece starts a little before end, where the table of the blocks'
	// states was.
	old := blocksIn(end - start)
	blocks := blocksIn(top-start) - old
	p := uintptr(popFreeRange(blocks))
	if p != start+old*block {
		panic("growHeap: this is not the new piece")
	}
	taken := (rom+block-p)/block + 1 // with one block for the object's end
	setBlockStates(old, old+taken-1, allTails)
	setBlockStates(old+taken-1, old+taken, allMarked)
	// An object's last word is its header, and 1 means that it stays.
	*(*uintptr)(unsafe.Pointer(p + taken*block - 4)) = 1
	insertFreeRange(unsafe.Pointer(p+taken*block), blocks-taken)
}
