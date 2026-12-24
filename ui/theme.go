package ui

import (
	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/paint"

	"tinyweather/art"
	"tinyweather/forecast"
)

var (
	white = paint.Hex(0xFFFFFF)
	soft  = paint.Hex(0xB9C6DA) // less important text
	blue  = paint.Hex(0x6FB8FF) // rain
	amber = paint.Hex(0xFFC857) // sun and warmth
	card  = paint.Hex(0x1A2538)
	track = paint.Hex(0x31405A) // the empty part of a bar
	night = paint.Hex(0x0A1322) // see-through boxes on the pictures
)

// Theme is a night-blue version of the toolkit's dark theme.
var Theme = func() tw.Theme {
	t := tw.Dark
	c := &t.Colors
	c.Primary, c.OnPrimary, c.PrimaryPressed = paint.Hex(0x8CC8FF), paint.Hex(0x00274A), paint.Hex(0x5FA8E8)
	c.Surface, c.OnSurface = paint.Hex(0x0E1624), paint.Hex(0xEAF0FA)
	c.SurfaceContainer, c.OnSurfaceVariant, c.SurfacePressed = card, soft, paint.Hex(0x2C3B55)
	c.SurfaceContainerHighest, c.OutlineVariant = track, paint.Hex(0x2A374E)
	c.Dialog, c.Outline = paint.Hex(0x223049), paint.Hex(0x8494AD)
	c.Key, c.KeySpecial = paint.Hex(0x3A4A66), paint.Hex(0x26344C)
	return t
}()

func pick(night bool, day, dark *paint.Picture) *paint.Picture {
	if night {
		return dark
	}
	return day
}

func scene(k forecast.Kind, night bool) *paint.Picture {
	switch k {
	case forecast.Clear:
		return pick(night, art.SceneClearDay, art.SceneClearNight)
	case forecast.Partly:
		return pick(night, art.ScenePartlyDay, art.ScenePartlyNight)
	case forecast.Cloudy:
		return pick(night, art.SceneCloudyDay, art.SceneCloudyNight)
	case forecast.Fog:
		return art.SceneFog
	case forecast.Rain:
		return pick(night, art.SceneRainDay, art.SceneRainNight)
	case forecast.Snow:
		return pick(night, art.SceneSnowDay, art.SceneSnowNight)
	}
	return art.SceneStorm
}

func thumb(k forecast.Kind, night bool) *paint.Picture {
	switch k {
	case forecast.Clear:
		return pick(night, art.ThumbClearDay, art.ThumbClearNight)
	case forecast.Partly:
		return pick(night, art.ThumbPartlyDay, art.ThumbPartlyNight)
	case forecast.Cloudy:
		return pick(night, art.ThumbCloudyDay, art.ThumbCloudyNight)
	case forecast.Fog:
		return art.ThumbFog
	case forecast.Rain:
		return pick(night, art.ThumbRainDay, art.ThumbRainNight)
	case forecast.Snow:
		return pick(night, art.ThumbSnowDay, art.ThumbSnowNight)
	}
	return art.ThumbStorm
}

func icon(k forecast.Kind, night bool) *paint.Picture {
	switch k {
	case forecast.Clear:
		return pick(night, art.IconClearDay, art.IconClearNight)
	case forecast.Partly:
		return pick(night, art.IconPartlyDay, art.IconPartlyNight)
	case forecast.Cloudy:
		return art.IconCloudy
	case forecast.Fog:
		return art.IconFog
	case forecast.Rain:
		return art.IconRain
	case forecast.Snow:
		return art.IconSnow
	}
	return art.IconStorm
}

func largeIcon(k forecast.Kind, night bool) *paint.Picture {
	switch k {
	case forecast.Clear:
		return pick(night, art.LargeClearDay, art.LargeClearNight)
	case forecast.Partly:
		return pick(night, art.LargePartlyDay, art.LargePartlyNight)
	case forecast.Cloudy:
		return art.LargeCloudy
	case forecast.Fog:
		return art.LargeFog
	case forecast.Rain:
		return art.LargeRain
	case forecast.Snow:
		return art.LargeSnow
	}
	return art.LargeStorm
}
