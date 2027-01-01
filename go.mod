module tinyweather

go 1.27.5

require (
	github.com/tinywidget/tiny_aic8800 v0.0.0
	github.com/tinywidget/tiny_esp_hosted v0.0.0-20270101013338-f2525f951579
	github.com/tinywidget/tinywidget v0.1.0
	github.com/tinywidget/tinywidget/backend/desktop v0.0.0-00010101000000-000000000000
	github.com/tinywidget/tinywidget/backend/jc4880 v0.0.0-00010101000000-000000000000
	github.com/tinywidget/tinywidget/backend/lyra v0.0.0-00010101000000-000000000000
	github.com/tinywidget/tinywidget/backend/radxa v0.0.0-00010101000000-000000000000
	golang.org/x/image v0.45.0
	tinygo_rk3506 v0.0.0
	tinygo_rk3566 v0.0.0
)

require (
	github.com/ebitengine/gomobile v0.0.0-20260820040257-d11f821a26a6 // indirect
	github.com/ebitengine/hideconsole v1.0.0 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/hajimehoshi/ebiten/v2 v2.10.7 // indirect
	github.com/soypat/lneto v0.4.1-0.20261222195253-4a1a0a057bc1 // indirect
	golang.org/x/sync v0.22.0 // indirect
	golang.org/x/sys v0.47.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

// The toolkit's new widgets (Image, Card, sideways scrolling) are not
// published yet.
replace (
	github.com/tinywidget/tiny_aic8800 => ../tiny_aic8800
	github.com/tinywidget/tinywidget => ../tinywidget
	github.com/tinywidget/tinywidget/backend/desktop => ../tinywidget/backend/desktop
	github.com/tinywidget/tinywidget/backend/jc4880 => ../tinywidget/backend/jc4880
	github.com/tinywidget/tinywidget/backend/lyra => ../tinywidget/backend/lyra
	github.com/tinywidget/tinywidget/backend/radxa => ../tinywidget/backend/radxa
	tinygo_rk3506 => ../tinygo_rk3506
	tinygo_rk3566 => ../tinygo_rk3566
)
