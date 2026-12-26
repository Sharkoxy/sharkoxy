// Command mkicons makes Sharkoxy's pixel artwork from the original 1.9.1 shark sprite (32x32,
// PICO-8 palette): the mascot mood SVGs, the tray icons (SVG, PNG, ICO) and review sheets.
//
//	go run ./tools/mkicons svg          writes ui/app/src/assets/mascot/*.svg and assets/icons/tray-*.svg
//	go run ./tools/mkicons png          writes assets/icons/png/tray-*.png and assets/icons/tray-*.ico
//	go run ./tools/mkicons sheets DIR   writes review sheets (PNG) into DIR
//
// The app icon is the 1.9.1 assets/app.ico itself and is not made here.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	switch arg(1) {
	case "svg":
		writeSVGs()
	case "png":
		writeTray()
	case "sheets":
		writeSheets(arg(2))
	default:
		fail("usage: mkicons svg | png | sheets DIR")
	}
}

func arg(i int) string {
	if len(os.Args) > i {
		return os.Args[i]
	}
	return ""
}

func fail(s string) { fmt.Fprintln(os.Stderr, s); os.Exit(1) }

func must(err error) {
	if err != nil {
		fail(err.Error())
	}
}

func write(path string, b []byte) {
	must(os.MkdirAll(filepath.Dir(path), 0o755))
	must(os.WriteFile(path, b, 0o644))
}

// ---- palette and grids -----------------------------------------------------------------------

// pal is the original sprite's PICO-8 palette plus the colours the old SCENES used for props.
var pal = map[byte]string{
	'K': "#1d2b53", // outline, navy
	'B': "#29adff", // body
	'L': "#83d6ff", // highlight
	'W': "#fff1e8", // belly, teeth, blade
	'R': "#ff004d", // cheeks, shield, plume
	'G': "#c2c3c7", // helmet, steel
	'D': "#83769c", // helmet shade
	'O': "#ffa300", // crossguard, amber badge
	'N': "#ab5236", // sword grip
	'Y': "#ffec27", // sparkles, confetti
	'E': "#00e436", // confetti
	'P': "#ff77a8", // confetti
	'M': "#3ddc84", // mint badge
	'S': "#8a8f98", // grey badge
	'X': "#000000", // badge ring
}

// shark is the original 1.9.1 sprite (internal-notes/old-brand/old-mascot-32x32.svg) without its
// plum background, one character per pixel.
var shark = []string{
	"................................",
	"................................",
	"................................",
	"................................",
	"................................",
	".........KK.....................",
	"........KBBK....................",
	".......KBBBBK............KKKK...",
	".......KBLBBK...........KBBBBK..",
	"......KBBLBBBK..........KBBBBK..",
	"......KBBLBBBK..........KBBBBK..",
	".....KBBBLBBBBKKKK......KBBBBK..",
	"....KBBBBBBBBBBBBBKK....KBBBBK..",
	"...KBBBBBBBBBBBBBBBBK...KBBBBK..",
	"..KBBBBBBBBBBBBBBBBBBK..KBBBBK..",
	".KBBBBBBBBBBBBBBBBBBBBK.KBBBBK..",
	"KBBBBBWKBBBBBBBBWKBBBBBKKBBBBKK.",
	"KBBBBBKKBBBBBBBBKKBBBBBBBBBBBBBK",
	"BBBBBBKKBBBBBBBBKKBBBBBBBBBBBBBK",
	"BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBK",
	"BBBBRBBBBBBBBBBBBBBRBBBBBBBBBBBK",
	"BBBBBBBKKKKKKKKKKBBBBBBBLLLLLLBK",
	"KBBBBBBBWKWKWKWKBBBBBBBBBBBBBBBK",
	"KBBBWWWWWWWWWWWWWWWWBBBBBBBBBBBK",
	".KBBWWWWWWWWWWWWWWWWBBBBLLLLLLBK",
	"..KBWWWWWWWWWWWWWWWWBKBBBBBBBBBK",
	"...KWWWWWWWWWWWWWWWWKKBBBBBBBBBK",
	"....KKWWWWWWWWWWWWKK.KBBBBBBBBBK",
	"......KKKKKKKKKKKK....KKKKKKKKK.",
	"................................",
	"................................",
	"................................",
}

type grid [][]byte

const cw, ch, dx = 40, 32, 4 // mood canvas, shark offset (room for speed lines and props)

func blank(w, h int) grid {
	g := make(grid, h)
	for y := range g {
		g[y] = bytes.Repeat([]byte{'.'}, w)
	}
	return g
}

// set paints c at shark coordinates (x, y); '.' clears. Out-of-canvas pixels are dropped.
func (g grid) set(x, y int, c byte) {
	x += dx
	if y >= 0 && y < len(g) && x >= 0 && x < len(g[0]) {
		g[y][x] = c
	}
}

// put stamps rows of characters at (x, y); ' ' leaves the pixel alone.
func (g grid) put(x, y int, rows ...string) {
	for j, r := range rows {
		for i := 0; i < len(r); i++ {
			if r[i] != ' ' {
				g.set(x+i, y+j, r[i])
			}
		}
	}
}

func (g grid) at(x, y int) byte { return g[y][x+dx] }

// base returns the original sprite on the mood canvas. The original is cut off at its left edge
// (rows 18-21); one outline pixel closes it there.
func base() grid {
	g := blank(cw, ch)
	for y, r := range shark {
		g.put(0, y, strings.ReplaceAll(r, ".", " "))
	}
	g.put(-1, 18, "K", "K", "K", "K")
	return g
}

// lowered replaces the thumbs-up with a closed flipper (the same fist, thumb folded down).
func lowered() grid {
	g := base()
	for y := 7; y <= 15; y++ {
		for x := 24; x <= 30; x++ {
			g.set(x, y, '.')
		}
	}
	g.put(23, 16, "KKKKKKK ")
	return g
}

func eyesClosed(g grid) {
	for _, x := range []int{6, 16} {
		g.put(x, 16, "BB", "BB", "KK")
	}
}

func mouthClosed(g grid) { g.put(8, 22, "BBBBBBBB") }

// ---- moods -----------------------------------------------------------------------------------

var moods = []string{"idle", "connecting", "connected", "error", "sleeping", "celebrate"}

// mood returns the still image and the two alternating overlays (frame A, frame B). For idle the
// B overlay is a short blink instead of a 50/50 swap.
func mood(m string) (g, a, b grid) {
	a, b = blank(cw, ch), blank(cw, ch)
	switch m {
	case "idle":
		g = lowered()
		eyesClosed(b)
	case "connecting":
		g = lowered()
		for _, x := range []int{6, 16} { // eyes look ahead: pupils one pixel to the right
			g.put(x, 16, "BWK", "BKK", "BKK")
		}
		a.put(-4, 12, "BBB", "", "", "", " BBB", "", "", "", "BBB", "", "", "", " BB")
		b.put(-4, 14, " BB", "", "", "", "BBB", "", "", "", " BBB", "", "", "", "BBB")
	case "connected":
		g = base()
		a.put(31, 3, " Y ", "YYY", " Y ")
		b.put(32, 1, "Y", "", "", "", "", "", "", "", "", "Y")
	case "error":
		g = lowered()
		knight(g)
		a.put(26, 0, "W")
		b.put(28, 5, "W")
	case "sleeping":
		g = lowered()
		eyesClosed(g)
		mouthClosed(g)
		a.put(25, 4, "BBBBB", "   B ", "  B  ", " B   ", "BBBBB")
		a.put(32, 0, "BBBB", "  B ", " B  ", "BBBB")
		b.put(26, 3, "BBBBB", "   B ", "  B  ", " B   ", "BBBBB")
		b.put(33, 0, "BBBB", "  B ", " B  ", "BBBB")
	case "celebrate":
		g = base()
		a.put(-3, 2, "R", "", "", "    Y", "", "", "", "", "", "", "E")
		a.put(14, 1, "P   ", "", "", "      E")
		a.put(33, 5, "Y", "", "", "", "", "", "R")
		b.put(-2, 0, "  E", "", "", "Y", "", "", "", "", "", "", "", "R")
		b.put(16, 0, "Y", "", "", "", "   R")
		b.put(32, 3, " P", "", "", "", "", "", "", "", "", "E")
	}
	return g, a, b
}

// knight dresses the shark for errors, after the old SCENES.knight: helmet, sword raised in the
// flipper, red shield with a white cross.
func knight(g grid) {
	for y := 12; y <= 14; y++ { // helmet over the brow; the dorsal fin stays out like a crest
		for x := 0; x < 32; x++ {
			if g.at(x, y) == 'B' || g.at(x, y) == 'L' {
				g.set(x, y, 'G')
			}
		}
	}
	for x := 0; x < 32; x++ {
		if g.at(x, 15) == 'B' {
			g.set(x, 15, 'D')
		}
	}
	g.put(8, 13, "W   W   W   W")
	g.put(26, 0, " KK ", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK", "KWGK")
	g.put(23, 13, "KKKKKKKK", "KOOOOOOK", "KKKKNNKK")
	g.put(-3, 19, "KKKKKKK", "KRRWRRK", "KRRWRRK", "KWWWWWK", "KRRWRRK", "KRRWRRK", " KRWRK ", "  KKK  ")
}

// ---- SVG ---------------------------------------------------------------------------------------

// rects turns a grid into one <rect> per horizontal run of the same colour.
func rects(g grid) string {
	var sb strings.Builder
	for y, row := range g {
		for x := 0; x < len(row); {
			c := row[x]
			n := 1
			for x+n < len(row) && row[x+n] == c {
				n++
			}
			if c != '.' {
				fmt.Fprintf(&sb, `<rect x="%d" y="%d" width="%d" height="1" fill="%s"/>`, x, y, n, pal[c])
			}
			x += n
		}
	}
	return sb.String()
}

// Two-frame motion with CSS only: .fa shows in the first half second, .fb in the second; idle uses
// .bl, a short blink every four seconds. All motion stops under prefers-reduced-motion.
const style = `<style>
.fa{animation:fa 1s steps(1) infinite}.fb{opacity:0;animation:fb 1s steps(1) infinite}
@keyframes fa{50%{opacity:0}}@keyframes fb{50%{opacity:1}}
.bl{opacity:0;animation:bl 4s steps(1) infinite}@keyframes bl{94%{opacity:1}98%{opacity:0}}
.once{animation-iteration-count:3}
@media (prefers-reduced-motion:reduce){*{animation:none!important}.fb,.bl{opacity:0}}
</style>`

func moodSVG(m string) []byte {
	g, a, b := mood(m)
	ca, cb := "fa", "fb"
	if m == "idle" {
		ca, cb = "", "bl"
	}
	if m == "celebrate" {
		ca, cb = "fa once", "fb once"
	}
	return []byte(fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="%d" height="%d" shape-rendering="crispEdges" aria-hidden="true">`,
		cw, ch, cw*8, ch*8) + style + rects(g) +
		`<g class="` + ca + `">` + rects(a) + `</g><g class="` + cb + `">` + rects(b) + `</g></svg>` + "\n")
}

func writeSVGs() {
	for _, m := range moods {
		write(filepath.Join("ui", "app", "src", "assets", "mascot", m+".svg"), moodSVG(m))
	}
	for _, s := range trayStates {
		g := trayGrid(s, 32)
		write(filepath.Join("assets", "icons", "tray-"+s+".svg"), []byte(fmt.Sprintf(
			`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" width="32" height="32" shape-rendering="crispEdges">%s</svg>`+"\n",
			len(g[0]), len(g), rects(g))))
	}
}

// ---- tray icons ------------------------------------------------------------------------------

// The original head, redrawn on a 16 and a 20 pixel grid (fin, eyes, red cheeks, teeth); 24 is
// the 20 grid with a 2 px margin, 32 is the 16 grid doubled. A state badge sits bottom right.
var head16 = []string{
	"......KK........",
	".....KBBK.......",
	"....KBLBBK......",
	"..KKKBLBBBKKK...",
	".KBBBBBBBBBBBK..",
	"KBBBBBBBBBBBBBK.",
	"KBBWKBBBBBWKBBK.",
	"KBBKKBBBBBKKBBK.",
	"KRBKKBBBBBKKBRK.",
	"KBBBKKKKKKKBBBK.",
	"KBBBWKWKWKWBBBK.",
	"KBWWWWWWWWWWWBK.",
	".KWWWWWWWWWWWK..",
	"..KKKKKKKKKKK...",
	"................",
	"................",
}

var head20 = []string{
	"........KK..........",
	".......KBBK.........",
	"......KBLBBK........",
	"......KBLBBBK.......",
	"...KKKBBLBBBKKKK....",
	"..KBBBBBBBBBBBBBK...",
	".KBBBBBBBBBBBBBBBK..",
	"KBBBBBBBBBBBBBBBBBK.",
	"KBBBWKBBBBBBBWKBBBK.",
	"KBBBKKBBBBBBBKKBBBK.",
	"KBBBKKBBBBBBBKKBBBK.",
	"KBRBBBBBBBBBBBBBRBK.",
	"KBBBBKKKKKKKKKBBBBK.",
	"KBBBBBWKWKWKWBBBBBK.",
	"KBBWWWWWWWWWWWWWBBK.",
	".KBWWWWWWWWWWWWWBK..",
	"..KWWWWWWWWWWWWWK...",
	"...KKKKKKKKKKKKK....",
	"....................",
	"....................",
}

var trayStates = []string{"off", "connecting", "connected", "error"}
var badge = map[string]byte{"off": 'S', "connecting": 'O', "connected": 'M', "error": 'R'}

func trayGrid(state string, size int) grid {
	var g grid
	switch size {
	case 16, 32:
		g = blank(16, 16)
		for y, r := range head16 {
			copy(g[y], r)
		}
	case 20, 24:
		g = blank(size, size)
		o := (size - 20) / 2
		for y, r := range head20 {
			copy(g[y+o][o:], r)
		}
	}
	// Badge: a filled disc with a black ring, so it reads on light and dark taskbars.
	n := len(g)
	d := map[int]int{16: 7, 20: 9, 24: 9}[n]
	o := n - d
	if n == 24 {
		o = n - d - 2
	}
	r := float64(d) / 2
	for y := 0; y < d; y++ {
		for x := 0; x < d; x++ {
			dist := (float64(x)+.5-r)*(float64(x)+.5-r) + (float64(y)+.5-r)*(float64(y)+.5-r)
			switch {
			case dist <= (r-1.2)*(r-1.2):
				g[o+y][o+x] = badge[state]
			case dist <= r*r:
				g[o+y][o+x] = 'X'
			}
		}
	}
	if size == 32 {
		g = scale(g, 2)
	}
	return g
}

func scale(g grid, k int) grid {
	out := blank(len(g[0])*k, len(g)*k)
	for y, row := range g {
		for x, c := range row {
			for j := 0; j < k; j++ {
				for i := 0; i < k; i++ {
					out[y*k+j][x*k+i] = c
				}
			}
		}
	}
	return out
}

func toImage(g grid, k int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, len(g[0])*k, len(g)*k))
	for y, row := range g {
		for x, c := range row {
			if c == '.' {
				continue
			}
			draw.Draw(img, image.Rect(x*k, y*k, x*k+k, y*k+k), &image.Uniform{hex(pal[c])}, image.Point{}, draw.Src)
		}
	}
	return img
}

func hex(s string) color.NRGBA {
	v, _ := strconv.ParseUint(strings.TrimPrefix(s, "#"), 16, 32)
	return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255}
}

func pngBytes(img image.Image) []byte {
	var b bytes.Buffer
	must(png.Encode(&b, img))
	return b.Bytes()
}

func writeTray() {
	sizes := []int{16, 20, 24, 32}
	for _, s := range trayStates {
		var pngs [][]byte
		for _, n := range sizes {
			p := pngBytes(toImage(trayGrid(s, n), 1))
			write(filepath.Join("assets", "icons", "png", fmt.Sprintf("tray-%s-%d.png", s, n)), p)
			pngs = append(pngs, p)
		}
		write(filepath.Join("assets", "icons", "tray-"+s+".ico"), ico(sizes, pngs))
	}
}

// ico writes an ICO file with PNG-compressed images (supported by Windows Vista and later).
func ico(sizes []int, pngs [][]byte) []byte {
	var b bytes.Buffer
	le := binary.LittleEndian
	binary.Write(&b, le, [3]uint16{0, 1, uint16(len(pngs))})
	off := 6 + 16*len(pngs)
	for i, p := range pngs {
		d := byte(sizes[i])
		if sizes[i] >= 256 {
			d = 0
		}
		b.Write([]byte{d, d, 0, 0})
		binary.Write(&b, le, [2]uint16{1, 32})
		binary.Write(&b, le, [2]uint32{uint32(len(p)), uint32(off)})
		off += len(p)
	}
	for _, p := range pngs {
		b.Write(p)
	}
	return b.Bytes()
}

// ---- review sheets ---------------------------------------------------------------------------

func fill(img draw.Image, r image.Rectangle, c string) {
	draw.Draw(img, r, &image.Uniform{hex(c)}, image.Point{}, draw.Src)
}

func paste(dst draw.Image, src image.Image, x, y int) {
	draw.Draw(dst, src.Bounds().Sub(src.Bounds().Min).Add(image.Pt(x, y)), src, src.Bounds().Min, draw.Over)
}

func load(path string) image.Image {
	f, err := os.Open(path)
	must(err)
	defer f.Close()
	img, err := png.Decode(f)
	must(err)
	return img
}

// overlay merges a frame overlay onto a copy of the still image.
func overlay(g, o grid) grid {
	out := blank(len(g[0]), len(g))
	for y := range g {
		for x := range g[y] {
			out[y][x] = g[y][x]
			if o[y][x] != '.' {
				out[y][x] = o[y][x]
			}
		}
	}
	return out
}

func writeSheets(dir string) {
	if dir == "" {
		fail("usage: mkicons sheets DIR")
	}
	kit := filepath.Join("internal-notes", "old-brand")
	logo := load(filepath.Join(kit, "logo.png")) // 256 px: the 32 px sprite at 8x

	// 1. moods: one row per mood = old logo | frame A on light | frame B on light | frame A on dark
	const k = 8
	rowH, colW := ch*k+16, cw*k+16
	img := image.NewNRGBA(image.Rect(0, 0, 256+16+3*colW, len(moods)*rowH))
	fill(img, img.Bounds(), "#d9d9de")
	for i, m := range moods {
		y := i*rowH + 8
		paste(img, logo, 8, y)
		g, a, b := mood(m)
		for j, f := range []struct {
			g  grid
			bg string
		}{{overlay(g, a), "#f2f2f7"}, {overlay(g, b), "#f2f2f7"}, {overlay(g, a), "#0c0a1f"}} {
			x := 256 + 16 + j*colW
			fill(img, image.Rect(x, y, x+cw*k, y+ch*k), f.bg)
			paste(img, toImage(f.g, k), x, y)
		}
	}
	write(filepath.Join(dir, "2c-moods.png"), pngBytes(img))

	// 2. tray: real size on light and dark taskbar strips, then the same at 4x
	bars := []string{"#f3f3f3", "#e5e5e5", "#202020", "#000000"}
	sizes := []int{16, 20, 24, 32}
	w := 0
	for _, n := range sizes {
		w += 4*(n+8) + 16
	}
	tray := image.NewNRGBA(image.Rect(0, 0, w*4, len(bars)*48+len(bars)*40*4))
	fill(tray, tray.Bounds(), "#808080")
	for bi, bar := range bars {
		for zi, z := range []int{1, 4} {
			top := bi * 48
			hgt := 48
			if zi == 1 {
				top = len(bars)*48 + bi*40*4
				hgt = 40 * 4
			}
			fill(tray, image.Rect(0, top, w*z, top+hgt-4), bar)
			x := 8 * z
			for _, n := range sizes {
				for _, s := range trayStates {
					paste(tray, toImage(trayGrid(s, n), z), x, top+(hgt-4-n*z)/2)
					x += (n + 8) * z
				}
				x += 16 * z
			}
		}
	}
	write(filepath.Join(dir, "2c-tray.png"), pngBytes(tray))

	// 3. themes: the kit's themes.png, below it each theme's tokens as swatches
	shot := load(filepath.Join(kit, "themes.png"))
	sw := image.NewNRGBA(image.Rect(0, 0, shot.Bounds().Dx(), shot.Bounds().Dy()+4*72+8))
	fill(sw, sw.Bounds(), "#808080")
	paste(sw, shot, 0, 0)
	css, err := os.ReadFile(filepath.Join("ui", "app", "src", "lib", "themes.css"))
	must(err)
	block := regexp.MustCompile(`\[data-theme='([\w-]+)'\] \{([^}]*)\}`)
	decl := regexp.MustCompile(`--color-[\w-]+:\s*(#[0-9a-fA-F]{6})`)
	row := 0
	for _, m := range block.FindAllStringSubmatch(string(css), -1) {
		cols := decl.FindAllStringSubmatch(m[2], -1)
		if len(cols) < 10 {
			continue
		}
		y := shot.Bounds().Dy() + 8 + row*72
		for i, c := range cols {
			fill(sw, image.Rect(8+i*60, y, 8+i*60+56, y+64), c[1])
		}
		row++
	}
	write(filepath.Join(dir, "2c-themes.png"), pngBytes(sw))
}
