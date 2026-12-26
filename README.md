# tinyweather

A weather app for the Guition JC4880P443C (ESP32-P4, 480x800 touchscreen),
made with [TinyWidget](https://github.com/tinywidget/tinywidget) and TinyGo.
It also runs in a window on a PC.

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
aren't published yet (see `replace` in `go.mod`).

On the board, with TinyGo 0.45:

    tinygo flash -target=targets/jc4880p443.json -serial=usb -port /dev/serial/by-id/usb-Espressif_USB_JTAG_serial_debug_unit_... .

`ls /dev/serial/by-id` shows the whole name. Numbers like `ttyACM0` can change

This takes a while: the pictures are about 7 MB. On a PC:

    go run .

There, Wi-Fi is pretended (the password is "password"), but the weather is
real.

On a Luckfox Lyra Zero W with an 800x480 Raspberry Pi 7" display, without an
operating system, see `tinygo_rk3506`. That and the Wi-Fi driver `tiny_aic8800`
have to be next to this folder too. Run `tools/firmware.sh` in `tiny_aic8800`
first. The driver is under the GPL, version 2, so a program for this board is
too.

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
| `wifi`, `radio` | Wi-Fi as the app sees it, and the board's |
| `art` | pictures; see `art/README.md` |

`go test ./...` uses the app with a pretend finger. With `SHOTS=folder` it saves
pictures of the screens. On the board, `-tags=bench` does the same and prints
how long frames take.
