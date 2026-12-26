//go:build esp32p4

package main

import "unsafe"

// Laying out and drawing nested widgets takes up to 13 KB of stack, and nothing
// else here more than 6 KB. TinyGo has one stack size for all goroutines,
// default-stack-size in targets/jc4880p443.json. If that were enough for the
// widgets, too little memory would be left for Wi-Fi. So the widgets' goroutine
// is started with a size of its own, by the function that a go statement calls.

const bigStack = 16 << 10

//go:linkname startTask internal/task.start
func startTask(fn uintptr, args unsafe.Pointer, stackSize uintptr)

// goBig is "go f()" with a stack of bigStack bytes.
func goBig(f func()) {
	enter := callBoxed
	// A func value is two words: what a closure captured, and the code.
	code := (*[2]uintptr)(unsafe.Pointer(&enter))[1]
	startTask(code, unsafe.Pointer(&f), bigStack)
}

func callBoxed(f unsafe.Pointer) { (*(*func())(f))() }
