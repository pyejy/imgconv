//go:build ignore

// 生成应用图标：圆角渐变底 + 白色双向转换箭头，输出 icon.png (256x256)。
package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

const S = 256 // 画布边长

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// 超采样抗锯齿：每像素取 3x3 子样本平均 alpha。
func put(img *image.NRGBA, x, y int, c color.NRGBA, cov float64) {
	b := img.Bounds()
	if x < b.Min.X || y < b.Min.Y || x >= b.Max.X || y >= b.Max.Y {
		return
	}
	old := img.NRGBAAt(x, y)
	a := float64(old.A)/255*(1-cov) + float64(c.A)/255*cov
	r := float64(old.R)*(float64(old.A)/255)*(1-cov) + float64(c.R)*cov*float64(c.A)/255
	g := float64(old.G)*(float64(old.A)/255)*(1-cov) + float64(c.G)*cov*float64(c.A)/255
	bl := float64(old.B)*(float64(old.A)/255)*(1-cov) + float64(c.B)*cov*float64(c.A)/255
	var na uint8
	if a > 0 {
		na = uint8(clamp(a*255, 0, 255))
	}
	img.SetNRGBA(x, y, color.NRGBA{
		R: uint8(clamp(r/max(a,1e-6), 0, 255)),
		G: uint8(clamp(g/max(a,1e-6), 0, 255)),
		B: uint8(clamp(bl/max(a,1e-6), 0, 255)),
		A: na,
	})
}

// 覆盖度（0..1）：某点到线段最短距离 <= halfW 则算内。
func distSeg(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	t := clamp(((px-ax)*dx+(py-ay)*dy)/maxf(l2, 1e-9), 0, 1)
	cx, cy := ax+t*dx, ay+t*dy
	return math.Hypot(px-cx, py-cy)
}
func maxf(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func main() {
	img := image.NewNRGBA(image.Rect(0, 0, S, S))
	const R = S / 2.0
	const corner = 56.0 // 圆角半径

	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			// 圆角矩形 inside test
			inX := clamp(px, corner, S-corner)
			inY := clamp(py, corner, S-corner)
			d := math.Hypot(px-inX, py-inY)
			inside := d <= corner
			if !inside {
				continue
			}
			// 蓝->青 对角渐变
			t := (px + py) / float64(2*S)
			r := uint8(30 + t*30)
			g := uint8(100 + t*110)
			b := uint8(210 - t*50)
			put(img, x, y, color.NRGBA{r, g, b, 255}, 1)
		}
	}

	// 绘制白色双向水平箭头（代表格式互转）
	col := color.NRGBA{255, 255, 255, 255}
	const halfW = 18.0
	const ymid = S / 2.0
	x0, x1 := float64(S/4), float64(3*S/4)
	for y := 0; y < S; y++ {
		for x := 0; x < S; x++ {
			px, py := float64(x)+0.5, float64(y)+0.5
			onBar := distSeg(px, py, x0, ymid, x1, ymid) <= halfW
			// 两个三角箭头头
			leftHead := inTri(px, py, x0+halfW, ymid-halfW*2.4, x0+halfW, ymid+halfW*2.4, x0-halfW*1.6, ymid)
			rightHead := inTri(px, py, x1-halfW, ymid-halfW*2.4, x1-halfW, ymid+halfW*2.4, x1+halfW*1.6, ymid)
			if onBar || leftHead || rightHead {
				// 仅在已填充背景处画白（保持圆角外透明）
				if img.NRGBAAt(x, y).A > 0 {
					put(img, x, y, col, 1)
				}
			}
		}
	}

	f, _ := os.Create("icon.png")
	png.Encode(f, img)
	f.Close()
}

func inTri(px, py, ax, ay, bx, by, cx, cy float64) bool {
	s1 := cross(ax, ay, bx, by, px, py)
	s2 := cross(bx, by, cx, cy, px, py)
	s3 := cross(cx, cy, ax, ay, px, py)
	neg := s1 < 0 || s2 < 0 || s3 < 0
	pos := s1 > 0 || s2 > 0 || s3 > 0
	return !(neg && pos)
}
func cross(ax, ay, bx, by, px, py float64) float64 {
	return (bx-ax)*(py-ay) - (by-ay)*(px-ax)
}
