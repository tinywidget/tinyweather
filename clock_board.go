//go:build esp32p4

package main

import "device/esp"

// slowCPU halves the processor's clock to 180 MHz. The memory, bus and
// peripheral clocks stay as they are.
//
// At TinyGo's 360 MHz, this board (chip revision v1.3) corrupted its internal
// memory while the display was on and the program wrote much to the PSRAM: 32 of
// every 256 bytes from 0x4FF40000 on got data that was on its way through the
// L2 cache. At 180 MHz, or with the internal memory's clock halved instead,
// that never happened. It started after hours of working well, so a short test
// at 360 MHz proves nothing.
//
// TinyGo 0.45.0 sets the core voltage once. ESP-IDF 5.5.1 keeps adjusting it
// (ESP_ENABLE_PVT, "a must for stable mass production"), which may be what is
// missing.
func slowCPU() {
	c := esp.HP_SYS_CLKRST
	update := func() {
		c.SetROOT_CLK_CTRL0_REG_SOC_CLK_DIV_UPDATE(1)
		for c.GetROOT_CLK_CTRL0_REG_SOC_CLK_DIV_UPDATE() != 0 {
		}
	}
	// In this order no clock is ever faster than before. The memory's clock is
	// divided from the processor's.
	c.SetROOT_CLK_CTRL0_REG_CPU_CLK_DIV_NUM(2 - 1)
	update()
	c.SetROOT_CLK_CTRL1_REG_MEM_CLK_DIV_NUM(1 - 1)
	update()
}
