// Zala Studio Irányítópult – QR code as a PNG without any library (byte mode, error correction M,
// versions 1–10). Used to set up the phone-code login. The same code runs in the Vadvirág apps; it follows
// the steps of the public QR standard (after Nayuki's description).

package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
)

// level M, versions 1–10: all codewords, error-correction codewords per block, number of blocks
var qrTotal = [11]int{0, 26, 44, 70, 100, 134, 172, 196, 242, 292, 346}
var qrEcc = [11]int{0, 10, 16, 26, 18, 24, 16, 18, 22, 22, 26}
var qrBlocks = [11]int{0, 1, 1, 1, 2, 2, 4, 4, 4, 5, 5}
var qrAlign = [11][]int{nil, nil, {6, 18}, {6, 22}, {6, 26}, {6, 30}, {6, 34}, {6, 22, 38}, {6, 24, 42}, {6, 26, 46}, {6, 28, 50}}

type qrCode struct {
	size int
	mod  [][]bool // [y][x], true = dark
	fn   [][]bool // function module (no data, never masked)
}

func (q *qrCode) set(x, y int, dark bool) { q.mod[y][x] = dark; q.fn[y][x] = true }

func qrEncode(text string) (*qrCode, error) {
	data := []byte(text)
	ver := 0
	for v := 1; v <= 10; v++ {
		cc := 8
		if v >= 10 {
			cc = 16
		}
		if 4+cc+8*len(data) <= (qrTotal[v]-qrEcc[v]*qrBlocks[v])*8 {
			ver = v
			break
		}
	}
	if ver == 0 {
		return nil, errors.New("text too long for a QR code")
	}
	dataCw := qrTotal[ver] - qrEcc[ver]*qrBlocks[ver]

	// bit stream: mode (byte), length, data, terminator, padding
	var bits []bool
	put := func(v, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, (v>>i)&1 == 1)
		}
	}
	put(4, 4)
	if ver >= 10 {
		put(len(data), 16)
	} else {
		put(len(data), 8)
	}
	for _, b := range data {
		put(int(b), 8)
	}
	put(0, min(4, dataCw*8-len(bits)))
	for len(bits)%8 != 0 {
		bits = append(bits, false)
	}
	for pad := 0xEC; len(bits) < dataCw*8; pad ^= 0xEC ^ 0x11 {
		put(pad, 8)
	}
	cw := make([]byte, dataCw)
	for i, b := range bits {
		if b {
			cw[i>>3] |= 1 << (7 - uint(i&7))
		}
	}
	all := qrInterleave(cw, ver)

	size := ver*4 + 17
	q := &qrCode{size: size, mod: make([][]bool, size), fn: make([][]bool, size)}
	for i := range q.mod {
		q.mod[i] = make([]bool, size)
		q.fn[i] = make([]bool, size)
	}
	q.functionPatterns(ver)
	q.drawCodewords(all)

	// the mask with the lowest penalty
	best, bestScore := 0, -1
	for m := 0; m < 8; m++ {
		q.applyMask(m)
		q.formatBits(m)
		if s := q.penalty(); bestScore < 0 || s < bestScore {
			best, bestScore = m, s
		}
		q.applyMask(m)
	}
	q.applyMask(best)
	q.formatBits(best)
	return q, nil
}

func (q *qrCode) functionPatterns(ver int) {
	n := q.size
	for i := 0; i < n; i++ {
		q.set(6, i, i%2 == 0)
		q.set(i, 6, i%2 == 0)
	}
	finder := func(x, y int) {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				d := max(abs(dx), abs(dy))
				xx, yy := x+dx, y+dy
				if xx >= 0 && xx < n && yy >= 0 && yy < n {
					q.set(xx, yy, d != 2 && d != 4)
				}
			}
		}
	}
	finder(3, 3)
	finder(n-4, 3)
	finder(3, n-4)
	al := qrAlign[ver]
	for i := range al {
		for j := range al {
			if (i == 0 && j == 0) || (i == 0 && j == len(al)-1) || (i == len(al)-1 && j == 0) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					q.set(al[i]+dx, al[j]+dy, max(abs(dx), abs(dy)) != 1)
				}
			}
		}
	}
	q.formatBits(0) // reserves the place, overwritten at the end
	if ver >= 7 {
		rem := ver
		for i := 0; i < 12; i++ {
			rem = (rem << 1) ^ ((rem >> 11) * 0x1F25)
		}
		b := ver<<12 | rem
		for i := 0; i < 18; i++ {
			dark := (b>>i)&1 == 1
			a, c := n-11+i%3, i/3
			q.set(a, c, dark)
			q.set(c, a, dark)
		}
	}
}

func (q *qrCode) formatBits(mask int) {
	data := 0<<3 | mask // level M = 00
	rem := data
	for i := 0; i < 10; i++ {
		rem = (rem << 1) ^ ((rem >> 9) * 0x537)
	}
	b := (data<<10 | rem) ^ 0x5412
	bit := func(i int) bool { return (b>>i)&1 == 1 }
	n := q.size
	for i := 0; i <= 5; i++ {
		q.set(8, i, bit(i))
	}
	q.set(8, 7, bit(6))
	q.set(8, 8, bit(7))
	q.set(7, 8, bit(8))
	for i := 9; i < 15; i++ {
		q.set(14-i, 8, bit(i))
	}
	for i := 0; i < 8; i++ {
		q.set(n-1-i, 8, bit(i))
	}
	for i := 8; i < 15; i++ {
		q.set(8, n-15+i, bit(i))
	}
	q.set(8, n-8, true)
}

func (q *qrCode) drawCodewords(data []byte) {
	n, i := q.size, 0
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for vert := 0; vert < n; vert++ {
			for j := 0; j < 2; j++ {
				x := right - j
				y := vert
				if (right+1)&2 == 0 {
					y = n - 1 - vert
				}
				if !q.fn[y][x] && i < len(data)*8 {
					q.mod[y][x] = (data[i>>3]>>(7-uint(i&7)))&1 == 1
					i++
				}
			}
		}
	}
}

func (q *qrCode) applyMask(m int) {
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			var inv bool
			switch m {
			case 0:
				inv = (x+y)%2 == 0
			case 1:
				inv = y%2 == 0
			case 2:
				inv = x%3 == 0
			case 3:
				inv = (x+y)%3 == 0
			case 4:
				inv = (x/3+y/2)%2 == 0
			case 5:
				inv = x*y%2+x*y%3 == 0
			case 6:
				inv = (x*y%2+x*y%3)%2 == 0
			case 7:
				inv = ((x+y)%2+x*y%3)%2 == 0
			}
			if inv && !q.fn[y][x] {
				q.mod[y][x] = !q.mod[y][x]
			}
		}
	}
}

// penalty (simplified): long runs of one colour, 2×2 blocks, balance of dark and light.
func (q *qrCode) penalty() int {
	n, p := q.size, 0
	for y := 0; y < n; y++ {
		for _, horiz := range []bool{true, false} {
			run := 1
			for x := 1; x < n; x++ {
				a, b := q.mod[y][x], q.mod[y][x-1]
				if !horiz {
					a, b = q.mod[x][y], q.mod[x-1][y]
				}
				if a == b {
					run++
					if run == 5 {
						p += 3
					} else if run > 5 {
						p++
					}
				} else {
					run = 1
				}
			}
		}
	}
	dark := 0
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if q.mod[y][x] {
				dark++
			}
			if x > 0 && y > 0 {
				c := q.mod[y][x]
				if c == q.mod[y-1][x] && c == q.mod[y][x-1] && c == q.mod[y-1][x-1] {
					p += 3
				}
			}
		}
	}
	k := (abs(dark*20-n*n*10) + n*n - 1) / (n * n)
	return p + (k-1)*10
}

func qrInterleave(data []byte, ver int) []byte {
	nb, ecc, raw := qrBlocks[ver], qrEcc[ver], qrTotal[ver]
	short := nb - raw%nb
	shortLen := raw / nb
	div := rsDivisor(ecc)
	var blocks [][]byte
	k := 0
	for i := 0; i < nb; i++ {
		l := shortLen - ecc
		if i >= short {
			l++
		}
		dat := append([]byte{}, data[k:k+l]...)
		k += l
		e := rsRemainder(dat, div)
		if i < short {
			dat = append(dat, 0)
		}
		blocks = append(blocks, append(dat, e...))
	}
	var out []byte
	for i := range blocks[0] {
		for j, b := range blocks {
			if i != shortLen-ecc || j >= short {
				out = append(out, b[i])
			}
		}
	}
	return out
}

func rsMul(x, y byte) byte {
	z := 0
	for i := 7; i >= 0; i-- {
		z = (z << 1) ^ ((z >> 7) * 0x11D)
		z ^= int((y>>uint(i))&1) * int(x)
	}
	return byte(z)
}

func rsDivisor(deg int) []byte {
	r := make([]byte, deg)
	r[deg-1] = 1
	root := byte(1)
	for i := 0; i < deg; i++ {
		for j := 0; j < deg; j++ {
			r[j] = rsMul(r[j], root)
			if j+1 < deg {
				r[j] ^= r[j+1]
			}
		}
		root = rsMul(root, 2)
	}
	return r
}

func rsRemainder(data, div []byte) []byte {
	r := make([]byte, len(div))
	for _, b := range data {
		f := b ^ r[0]
		copy(r, r[1:])
		r[len(r)-1] = 0
		for i := range r {
			r[i] ^= rsMul(div[i], f)
		}
	}
	return r
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// qrPNG draws the code with `scale` pixels per module and a white border of 4 modules.
func qrPNG(text string, scale int) ([]byte, error) {
	q, err := qrEncode(text)
	if err != nil {
		return nil, err
	}
	n := (q.size + 8) * scale
	img := image.NewPaletted(image.Rect(0, 0, n, n), color.Palette{color.White, color.Black})
	for y := 0; y < q.size; y++ {
		for x := 0; x < q.size; x++ {
			if !q.mod[y][x] {
				continue
			}
			for dy := 0; dy < scale; dy++ {
				for dx := 0; dx < scale; dx++ {
					img.SetColorIndex((x+4)*scale+dx, (y+4)*scale+dy, 1)
				}
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
