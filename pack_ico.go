//go:build ignore

// pack_ico.go —— 把 icon.png 重采样成多尺寸并打包为标准 .ico（PNG 压缩条目）。
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

var sizes = []int{16, 24, 32, 48, 64, 128, 256}

func main() {
	f, err := os.Open("icon.png")
	if err != nil {
		panic(err)
	}
	defer f.Close()
	src, _, err := image.Decode(f)
	if err != nil {
		panic(err)
	}

	type entry struct {
		w, h int
		data []byte
	}
	var entries []entry

	for _, s := range sizes {
		dst := resize(src, s)
		var buf bytes.Buffer
		png.Encode(&buf, dst)
		entries = append(entries, entry{s, s, buf.Bytes()})
	}

	var out bytes.Buffer
	binary.Write(&out, binary.LittleEndian, uint16(0))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint16(len(entries)))

	const dirSize = 16
	offset := 6 + dirSize*len(entries)
	for _, e := range entries {
		wb, hb := byte(e.w), byte(e.h)
		if e.w == 256 {
			wb = 0
		}
		if e.h == 256 {
			hb = 0
		}
		out.WriteByte(wb)
		out.WriteByte(hb)
		out.WriteByte(0)
		out.WriteByte(0)
		binary.Write(&out, binary.LittleEndian, uint16(1))
		binary.Write(&out, binary.LittleEndian, uint16(32))
		binary.Write(&out, binary.LittleEndian, uint32(len(e.data)))
		binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(e.data)
	}
	for _, e := range entries {
		out.Write(e.data)
	}

	os.WriteFile("app.ico", out.Bytes(), 0644)
}

func resize(src image.Image, n int) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := float64(sb.Dx()), float64(sb.Dy())
	dst := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			gx := (float64(x)+0.5)*sw/float64(n) - 0.5
			gy := (float64(y)+0.5)*sh/float64(n) - 0.5
			x0 := int(math.Floor(gx))
			y0 := int(math.Floor(gy))
			x1, y1 := x0+1, y0+1
			fx, fy := gx-float64(x0), gy-float64(y0)
			c00 := at(src, sb, x0, y0)
			c10 := at(src, sb, x1, y0)
			c01 := at(src, sb, x0, y1)
			c11 := at(src, sb, x1, y1)
			r := lerp(lerp(c00[0], c10[0], fx), lerp(c01[0], c11[0], fx), fy)
			g := lerp(lerp(c00[1], c10[1], fx), lerp(c01[1], c11[1], fx), fy)
			b := lerp(lerp(c00[2], c10[2], fx), lerp(c01[2], c11[2], fx), fy)
			a := lerp(lerp(c00[3], c10[3], fx), lerp(c01[3], c11[3], fx), fy)
			dst.SetNRGBA(x, y, color.NRGBA{uint8(r), uint8(g), uint8(b), uint8(a)})
		}
	}
	return dst
}

func at(src image.Image, b image.Rectangle, x, y int) [4]float64 {
	x += b.Min.X
	y += b.Min.Y
	if x < b.Min.X {
		x = b.Min.X
	}
	if y < b.Min.Y {
		y = b.Min.Y
	}
	if x >= b.Max.X {
		x = b.Max.X - 1
	}
	if y >= b.Max.Y {
		y = b.Max.Y - 1
	}
	r, g, bb, a := src.At(x, y).RGBA()
	return [4]float64{float64(r) / 257, float64(g) / 257, float64(bb) / 257, float64(a) / 257}
}
func lerp(a, b, t float64) float64 { return a*(1-t) + b*t }
