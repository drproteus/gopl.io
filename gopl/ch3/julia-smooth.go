package main

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"math"
	"math/cmplx"
	"os"
	"runtime"
	"sync"
	"time"
)

func julia(z complex128, c complex128) color.Color {
	const iterations = 200
	const contrast = 15

	var v complex128 = z
	for n := range iterations {
		v = v*v + c
		if cmplx.Abs(v) > 2 {
			return color.Gray{255 - contrast*uint8(n)}
		}
	}
	return color.Black
}

func juliaSmooth(z, c complex128, maxIter int, escapeR2 float64) (float64, bool) {
	for i := range maxIter {
		z = z*z + c
		re, im := real(z), imag(z)
		r2 := re*re + im*im
		if r2 > escapeR2 {
			logZn := math.Log(r2) / 2
			nu := math.Log(logZn/math.Log(2)) / math.Log(2)
			return float64(i) + 1 - nu, false
		}
	}
	return 0, true
}

type Coord struct {
	x int
	y int
}
type Pixel struct {
	loc   Coord
	value color.Color
}

type Options struct {
	width     int
	height    int
	xMin      float64
	xMax      float64
	yMin      float64
	yMax      float64
	cInitial  complex128
	super     int
	offset    float64
	cycle     float64
	pal       color.Palette
	maxIter   int
	insideIdx uint8
}

// Good starting vectors: a={0.5,0.5,0.5}, b={0.5,0.5,0.5}, c={1,1,1}, d={0.0,0.33,0.67}.
func cosinePalette(n int, a, b, c, d [3]float64) color.Palette {
	p := make(color.Palette, n)
	clamp := func(v float64) uint8 {
		return uint8(math.Max(0, math.Min(255, v*255)))
	}
	for i := range n {
		t := float64(i) / float64(n-1)
		var rgb [3]float64
		for j := range 3 {
			rgb[j] = a[j] + b[j]*math.Cos(2*math.Pi*(c[j]*t+d[j]))
		}
		p[i] = color.RGBA{clamp(rgb[0]), clamp(rgb[1]), clamp(rgb[2]), 255}
	}
	return p
}

func generateFrame(o Options) *image.Paletted {
	img := image.NewPaletted(image.Rect(0, 0, o.width, o.height), o.pal)
	const escapeR2 = 1e8
	rows := make(chan int, o.height)
	for y := range o.height {
		rows <- y
	}
	close(rows)
	wg := new(sync.WaitGroup)
	for range runtime.NumCPU() {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for y := range rows {
				for x := range o.width {
					img.Pix[y*img.Stride+x] = o.shade(x, y, escapeR2)
				}
			}
		}()
	}
	wg.Wait()
	return img
}

func (o Options) shade(x, y int, escapeR2 float64) uint8 {
	dx := (o.xMax - o.xMin) / float64(o.width)
	dy := (o.yMax - o.yMin) / float64(o.height)
	n := o.super // supersampling factor
	var sum float64
	var inCount int
	for sy := range n {
		for sx := range n {
			cx := o.xMin + (float64(x)+(float64(sx)+0.5)/float64(n))*dx
			cy := o.yMin + (float64(y)+(float64(sy)+0.5)/float64(n))*dy
			mu, inside := juliaSmooth(complex(cx, cy), o.cInitial, o.maxIter, escapeR2)
			if inside {
				inCount++
			} else {
				sum += mu
			}
		}
	}
	if inCount*2 >= n*n {
		return o.insideIdx
	}
	mu := sum / float64(n*n-inCount)
	return o.paletteIndex(mu)
}

func (o Options) paletteIndex(mu float64) uint8 {
	t := mu/o.cycle + o.offset
	t -= math.Floor(t)
	i := int(t * float64(len(o.pal)))
	if i >= len(o.pal) {
		i = len(o.pal) - 1
	}
	return uint8(i)
}

func spinner(done chan bool) {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		fmt.Fprintf(os.Stderr, "\rDone in %f seconds.", duration.Seconds())
	}()
	frames := []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	i := 0
	for {
		select {
		case <-done:
			return
		default:
			fmt.Fprintf(os.Stderr, "\r%s", frames[i])
			i = (i + 1) % len(frames)
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func main() {
	nFrames := 20
	anim := gif.GIF{LoopCount: nFrames}
	b := 0.7885
	options := Options{
		width:   1024,
		height:  1024,
		xMin:    -2,
		yMin:    -2,
		xMax:    2,
		yMax:    2,
		super:   1,
		maxIter: 3000,
		cycle:   32,
		offset:  0.002,
		pal: cosinePalette(255,
			[3]float64{0.5, 0.5, 0.5},
			[3]float64{0.5, 0.5, 0.5},
			[3]float64{1, 1, 1},
			[3]float64{0.0, 0.33, 0.67}),
	}
	done := make(chan bool)
	go spinner(done)
	q := float64(nFrames) / 2.0
	for j := range nFrames {
		/*
			julia sets for z^2 + 0.7885e^(i*a) for a in [0, 2pi]
			loop i 0 to 20, a := i/10 * pi
		*/
		a := complex(0, float64(j)/q*math.Pi)
		c := complex(b, 0) * cmplx.Exp(a)
		options.cInitial = c
		frame := generateFrame(options)
		anim.Delay = append(anim.Delay, 8)
		anim.Image = append(anim.Image, frame)
	}
	gif.EncodeAll(os.Stdout, &anim)
	done <- true
}
