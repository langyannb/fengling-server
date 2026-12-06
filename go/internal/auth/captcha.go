package auth

import (
	"bytes"
	"crypto/rand"
	"image"
	"image/color"
	"image/png"
	"math/big"
	"strings"
)

const captchaAlphabet = "ABCDEFGHJKLMNPQRSTUVWXY3456789"

// NewCaptchaCode returns the 4-character code api.php generates.
func NewCaptchaCode() string {
	var b strings.Builder
	for i := 0; i < 4; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(captchaAlphabet))))
		if err != nil {
			b.WriteByte(captchaAlphabet[0])
			continue
		}
		b.WriteByte(captchaAlphabet[n.Int64()])
	}
	return b.String()
}

// 5x7 bitmap glyphs for the captcha alphabet. Kept in-source so the server has
// no font-file dependency; it is deliberately simple, not a GD replacement.
var glyphs = map[byte][7]string{
	'A': {".###.", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'B': {"####.", "#...#", "#...#", "####.", "#...#", "#...#", "####."},
	'C': {".####", "#....", "#....", "#....", "#....", "#....", ".####"},
	'D': {"####.", "#...#", "#...#", "#...#", "#...#", "#...#", "####."},
	'E': {"#####", "#....", "#....", "####.", "#....", "#....", "#####"},
	'F': {"#####", "#....", "#....", "####.", "#....", "#....", "#...."},
	'G': {".###.", "#...#", "#....", "#.###", "#...#", "#...#", ".###."},
	'H': {"#...#", "#...#", "#...#", "#####", "#...#", "#...#", "#...#"},
	'J': {"..###", "...#.", "...#.", "...#.", "...#.", "#..#.", ".##.."},
	'K': {"#...#", "#..#.", "#.#..", "##...", "#.#..", "#..#.", "#...#"},
	'L': {"#....", "#....", "#....", "#....", "#....", "#....", "#####"},
	'M': {"#...#", "##.##", "#.#.#", "#.#.#", "#...#", "#...#", "#...#"},
	'N': {"#...#", "##..#", "#.#.#", "#..##", "#...#", "#...#", "#...#"},
	'P': {"####.", "#...#", "#...#", "####.", "#....", "#....", "#...."},
	'Q': {".###.", "#...#", "#...#", "#...#", "#.#.#", "#..#.", ".##.#"},
	'R': {"####.", "#...#", "#...#", "####.", "#.#..", "#..#.", "#...#"},
	'S': {".####", "#....", "#....", ".###.", "....#", "....#", "####."},
	'T': {"#####", "..#..", "..#..", "..#..", "..#..", "..#..", "..#.."},
	'U': {"#...#", "#...#", "#...#", "#...#", "#...#", "#...#", ".###."},
	'V': {"#...#", "#...#", "#...#", "#...#", "#...#", ".#.#.", "..#.."},
	'W': {"#...#", "#...#", "#...#", "#.#.#", "#.#.#", "##.##", "#...#"},
	'X': {"#...#", "#...#", ".#.#.", "..#..", ".#.#.", "#...#", "#...#"},
	'Y': {"#...#", "#...#", ".#.#.", "..#..", "..#..", "..#..", "..#.."},
	'3': {"####.", "....#", "....#", ".###.", "....#", "....#", "####."},
	'4': {"...#.", "..##.", ".#.#.", "#..#.", "#####", "...#.", "...#."},
	'5': {"#####", "#....", "####.", "....#", "....#", "#...#", ".###."},
	'6': {".###.", "#....", "#....", "####.", "#...#", "#...#", ".###."},
	'7': {"#####", "....#", "...#.", "..#..", ".#...", ".#...", ".#..."},
	'8': {".###.", "#...#", "#...#", ".###.", "#...#", "#...#", ".###."},
	'9': {".###.", "#...#", "#...#", ".####", "....#", "....#", ".###."},
}

// CaptchaPNG renders a 280x100 PNG that stays legible on a phone, matching
// the dimensions captcha_image() grew to after the 2026-10 report.
func CaptchaPNG(code string) ([]byte, error) {
	const w, h = 280, 100
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	fill(img, color.RGBA{246, 247, 251, 255})

	// Interference: light curves and dots, same idea as imagearc/imagestring.
	for i := 0; i < 5; i++ {
		c := color.RGBA{uint8(randRange(200, 232)), uint8(randRange(200, 232)), uint8(randRange(215, 245)), 255}
		drawCurve(img, randRange(0, w), randRange(0, h), randRange(80, 240), randRange(50, 130), c)
	}
	for i := 0; i < 140; i++ {
		c := color.RGBA{uint8(randRange(170, 235)), uint8(randRange(170, 235)), uint8(randRange(170, 235)), 255}
		img.Set(randRange(0, w-1), randRange(0, h-1), c)
	}

	scale := 6
	step := (w - 56) / max(1, len(code))
	for i := 0; i < len(code); i++ {
		c := color.RGBA{uint8(randRange(15, 80)), uint8(randRange(15, 80)), uint8(randRange(105, 185)), 255}
		x := 24 + i*step + randRange(0, 8)
		y := 26 + randRange(0, 14)
		drawGlyph(img, code[i], x, y, scale, c)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func fill(img *image.RGBA, c color.Color) {
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			img.Set(x, y, c)
		}
	}
}

func drawGlyph(img *image.RGBA, ch byte, x, y, scale int, c color.Color) {
	rows, ok := glyphs[ch]
	if !ok {
		return
	}
	for gy, row := range rows {
		for gx := 0; gx < len(row); gx++ {
			if row[gx] != '#' {
				continue
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.Set(x+gx*scale+dx, y+gy*scale+dy, c)
				}
			}
		}
	}
}

func drawCurve(img *image.RGBA, x0, y0, rx, ry int, c color.Color) {
	cx, cy := x0+randRange(-40, 40), y0+randRange(-30, 30)
	x2, y2 := x0+randRange(-rx/2, rx/2), y0+randRange(-ry/2, ry/2)
	for t := 0.0; t <= 1.0; t += 0.05 {
		x := int((1-t)*(1-t)*float64(x0) + 2*(1-t)*t*float64(cx) + t*t*float64(x2))
		y := int((1-t)*(1-t)*float64(y0) + 2*(1-t)*t*float64(cy) + t*t*float64(y2))
		if x >= 0 && x < img.Bounds().Dx() && y >= 0 && y < img.Bounds().Dy() {
			img.Set(x, y, c)
		}
	}
}

func randRange(lo, hi int) int {
	if hi <= lo {
		return lo
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(hi-lo+1)))
	if err != nil {
		return lo
	}
	return lo + int(n.Int64())
}
