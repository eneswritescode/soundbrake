//go:build !windows

// Package icon provides the SoundBrake tray icon as a PNG byte slice
// generated at runtime — no external image files required.
package icon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

var iconData []byte

func init() {
	iconData = generate()
}

// PNG returns the tray icon as a valid PNG byte slice (64×64 RGBA).
func PNG() []byte {
	return iconData
}

// generate draws a 64×64 SoundBrake icon with anti-aliasing:
//   - blue filled circle background
//   - white headphone silhouette in the centre
func generate() []byte {
	const size = 64
	img := image.NewRGBA(image.Rect(0, 0, size, size))

	cx, cy := float64(size)/2, float64(size)/2
	bgRadius := float64(size)/2 - 1

	bg := color.RGBA{0x1a, 0x73, 0xe8, 0xff} // blue
	fw := color.RGBA{0xff, 0xff, 0xff, 0xff} // white

	// aa returns an alpha-blended colour based on how far outside a radius we are.
	blend := func(base, fg color.RGBA, t float64) color.RGBA {
		if t <= 0 {
			return fg
		}
		if t >= 1 {
			return base
		}
		a := t
		return color.RGBA{
			uint8(float64(base.R)*a + float64(fg.R)*(1-a)),
			uint8(float64(base.G)*a + float64(fg.G)*(1-a)),
			uint8(float64(base.B)*a + float64(fg.B)*(1-a)),
			255,
		}
	}

	for py := 0; py < size; py++ {
		for px := 0; px < size; px++ {
			dx := float64(px) - cx + 0.5
			dy := float64(py) - cy + 0.5
			dist := math.Sqrt(dx*dx + dy*dy)

			// Outside background circle → transparent
			if dist > bgRadius+0.5 {
				continue
			}
			// Anti-aliased edge of background circle
			px2 := blend(color.RGBA{}, bg, math.Max(0, bgRadius+0.5-dist))
			img.SetRGBA(px, py, px2)

			// ── Headphone shape (scaled to 64×64) ──────────────────────────
			// Arc band: outer R=22, inner R=14, centred at (32,30)
			hcx, hcy := cx, cy+2.0
			outerR, innerR := 22.0, 14.0
			hd := math.Sqrt((float64(px)-hcx)*(float64(px)-hcx) + (float64(py)-hcy)*(float64(py)-hcy))

			// Only upper half (arc)
			inArc := float64(py) < hcy && hd > innerR-0.5 && hd < outerR+0.5
			if inArc {
				t := math.Min(math.Abs(hd-innerR), math.Abs(outerR-hd))
				img.SetRGBA(px, py, blend(img.RGBAAt(px, py), fw, math.Max(0, 1-t)))
			}

			// Left ear cup: ellipse around (cx-22, cy+4)
			lEx, lEy := cx-22.0, cy+4.0
			lDx, lDy := (float64(px)-lEx)/6.0, (float64(py)-lEy)/9.0
			lD := math.Sqrt(lDx*lDx + lDy*lDy)
			if lD < 1.5 {
				img.SetRGBA(px, py, blend(img.RGBAAt(px, py), fw, math.Max(0, 1.5-lD)))
			}

			// Right ear cup: ellipse around (cx+22, cy+4)
			rEx, rEy := cx+22.0, cy+4.0
			rDx, rDy := (float64(px)-rEx)/6.0, (float64(py)-rEy)/9.0
			rD := math.Sqrt(rDx*rDx + rDy*rDy)
			if rD < 1.5 {
				img.SetRGBA(px, py, blend(img.RGBAAt(px, py), fw, math.Max(0, 1.5-rD)))
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
