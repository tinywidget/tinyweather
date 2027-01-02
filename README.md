# tinyweather

A weather app for microcontroller boards with a 480x800 touchscreen, made with
[TinyWidget](https://github.com/tinywidget/tinywidget) and TinyGo. It runs on the
Guition JC4880P443C (ESP32-P4), on the Luckfox Lyra Zero W (RK3506B) and the Radxa
ZERO 3E (RK3566) without an operating system, and in a window on a PC.

<p align="center">
  <img src="docs/sunny.png" width="30%" alt="A sunny day, with the next hours and a temperature curve">
  <img src="docs/thunderstorm.png" width="30%" alt="A thunderstorm in the evening">
  <img src="docs/night.png" width="30%" alt="A clear night">
</p>
<p align="center">
  <img src="docs/snow.png" width="30%" alt="Heavy snow">
  <img src="docs/week.png" width="30%" alt="The temperature curve and the next 7 days">
  <img src="docs/details.png" width="30%" alt="Humidity, UV index, wind, sun and air pressure">
</p>

- Painted scenes and icons for 7 kinds of weather, by day and by night
- 24 hours to swipe through, a temperature curve, 7 days, wind, sun, UV and
  humidity
- 15 cities with live weather from [Open-Meteo](https://open-meteo.com), which
  needs no account, and up to 8 of your own, found by name
- 9 demo areas with made-up weather, which work without Wi-Fi. Weather Tour
  goes through every scene
- Live weather updates every 15 minutes, a demo moves on every 10 seconds

## Run it

TinyWidget has to be next to this folder, because the app uses parts of it that
are newer than its last release (see `replace` in `go.mod`):

    git clone https://github.com/tinywidget/tinywidget
    git clone https://github.com/tinywidget/tinyweather
    cd tinyweather

On the Guition board, with TinyGo 0.45:

    tinygo flash -target=targets/jc4880p443.json -serial=usb -port /dev/serial/by-id/usb-Espressif_USB_JTAG_serial_debug_unit_... .

`ls /dev/serial/by-id` shows the whole name. Numbers like `ttyACM0` can change.

This takes a while: the pictures are about 7 MB. On a PC:

    go run .

There, Wi-Fi is pretended (the password is "password"), but the weather is
real. `-w 800 -h 480` shows how it looks on a wide screen.

On a Luckfox Lyra Zero W with an 800x480 Raspberry Pi 7" display, without an
operating system, see [tinygo_rk3506](https://github.com/tinywidget/tinygo_rk3506).
That and the Wi-Fi driver [tiny_aic8800](https://github.com/tinywidget/tiny_aic8800)
have to be next to this folder too. Run `tools/firmware.sh` in `tiny_aic8800`
first. The driver is under the GPL, version 2, so a program for this board is
too.

On a Radxa ZERO 3E, the app uses a monitor at the HDMI port, a mouse or keyboard at the
USB port and a network cable instead of Wi-Fi. `tinygo_rk3566` has to be next to this
folder; it isn't published yet. From there:

    tools/build.sh rk3566 ../tinyweather
    go run ./cmd/run build/tinyweather-rk3566.elf

The cable connects by itself. The settings are kept in memory only, so they are gone
after a restart.

## How fast it is

Measured on the Lyra Zero W with `-tags=bench`, where a simulated finger uses the
app. The weather was made up and Wi-Fi was off. The display shows 60 frames a
second, so there are 16.7 ms for each.

| | Frames | Drawing, mean | Drawing, worst | Turning for the display | Late frames |
| --- | --- | --- | --- | --- | --- |
| Scrolling the main page down | 140 | 1.1 ms | 2.0 ms | 1.1 ms | 0 |
| Scrolling it up | 186 | 1.1 ms | 2.4 ms | 1.1 ms | 0 |
| Swiping through the hours | 196 | 1.1 ms | 8.7 ms | 0.4 ms | 0 |
| Scrolling the list of areas | 93 | 0.9 ms | 1.2 ms | 0.9 ms | 0 |
| Opening the settings | 60 | 0.7 ms | 2.8 ms | 0.5 ms | 0 |

The app draws upright and the display lies on its side, so each picture has to be
turned. The chip's 2D engine does most of that, so scrolling keeps the processor busy
for about 1.4 ms of each frame.

What made the difference, scrolling the main page down:

| | Drawing | Turning | Together |
| --- | --- | --- | --- |
| First version | 8.1 ms | 6.1 ms | 14.1 ms |
| Faster copying and turning, with NEON | 1.2 ms | 3.5 ms | 4.7 ms |
| Turning with the 2D engine | 1.1 ms | 1.1 ms | 2.2 ms |

The Radxa ZERO 3E at 1104 MHz, with an 800x480 monitor, measured the same way:

| | Frames | Drawing, mean | Drawing, worst | Copying to the display | Late frames |
| --- | --- | --- | --- | --- | --- |
| Scrolling the cards down | 176 | 0.3 ms | 0.8 to 12.3 ms | 0.5 ms | 0 |
| Scrolling them up | 185 | 0.3 ms | 1.3 ms | 0.5 ms | 0 |
| Swiping through the hours | 195 | 0.4 to 0.5 ms | 2.9 to 16.0 ms | 0.2 ms | 0 |
| Scrolling the list of areas | 97 | 0.2 ms | 0.5 ms | 0.2 ms | 0 |
| Opening the settings | 20 | 0.5 ms | 1.8 to 2.1 ms | 0.5 ms | 0 |

The worst ones are when a demo moves on and the whole big picture changes.

There is no such table for the Guition board yet. TinyWidget's README has
[measurements of its widgets](https://github.com/tinywidget/tinywidget#how-fast-it-is)
there.

## Things to know

- **The Wi-Fi password** is stored in the board's flash without encryption, in
  the last two sectors. On the Lyra, it is in the last two blocks of the
  partition `boot`. "Forget this network" erases it. Untick "Remember it" to
  keep it in memory only.
- **The forecast travels over plain HTTP**, because the board has no TLS. Others
  on the network can see which city you look at.
- **Your own cities:** tap the pin, then "Add your own city". The search sends
  the name to Open-Meteo. The built-in ones are in `forecast/area.go`.
- Open-Meteo's free service is for non-commercial use, and its data is under
  CC BY 4.0, which asks for the credit at the bottom of the first page.
- **The processor runs at 180 MHz**, half of TinyGo's speed. At 360 MHz the
  board this was made on corrupted its memory; see `clock_board.go`.
- **The heap is 440 KB**, twice what TinyGo could use on this chip revision.
  `heap_board.go` does it with internals of TinyGo 0.45.0, so check it after an
  update.
- `targets/` has addresses of ROM functions that fit chip revisions below 3.

## Layout

| Folder | Contents |
| --- | --- |
| `ui` | the screens |
| `forecast` | areas, Open-Meteo, demo weather |
| `store` | settings in flash |
| `wifi`, `radio` | the network as the app sees it, and the boards' Wi-Fi or cable |
| `art` | pictures; see `art/README.md` |

`go test ./...` uses the app with a pretend finger. With `SHOTS=folder` it saves
pictures of the screens. On the board, `-tags=bench` does the same and prints
how long frames take.

## License

Copyright 2026 John Harris. Licensed under the Apache License, Version 2.0, see
[LICENSE](LICENSE), except for `radio/radio_rk3506.go`, which is under the GPL,
version 2 only, like the Lyra's Wi-Fi driver that it uses.
[THIRD_PARTY.md](THIRD_PARTY.md) lists what comes from others.
