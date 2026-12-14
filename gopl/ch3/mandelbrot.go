// Copyright © 2016 Alan A. A. Donovan & Brian W. Kernighan.
// License: https://creativecommons.org/licenses/by-nc-sa/4.0/

// See page 61.
//!+

// Mandelbrot emits a PNG image of the Mandelbrot fractal.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math/cmplx"
	"os"
	"runtime"
	"sync"
	"time"
)

func julia(z complex128) color.Color {
	const iterations = 200
	const contrast = 15

	var c complex128 = -0.8 + 0.156i
	var v complex128 = z
	for n := range iterations {
		v = v*v + c
		if cmplx.Abs(v) > 2 {
			return color.Gray{255 - contrast*uint8(n)}
		}
	}
	return color.Black
}

func mandelbrot(z complex128) color.Color {
	const iterations = 200
	const contrast = 15

	var v complex128
	for n := range iterations {
		v = v*v + z
		if cmplx.Abs(v) > 2 {
			return color.Gray{255 - contrast*uint8(n)}
		}
	}
	return color.Black
}

//!-

// Some other interesting functions:

func acos(z complex128) color.Color {
	v := cmplx.Acos(z)
	blue := uint8(real(v)*128) + 127
	red := uint8(imag(v)*128) + 127
	return color.YCbCr{192, blue, red}
}

func sqrt(z complex128) color.Color {
	v := cmplx.Sqrt(z)
	blue := uint8(real(v)*128) + 127
	red := uint8(imag(v)*128) + 127
	return color.YCbCr{128, blue, red}
}

// f(x) = x^4 - 1
//
// z' = z - f(z)/f'(z)
//
//	= z - (z^4 - 1) / (4 * z^3)
//	= z - (z - 1/z^3) / 4
func newton(z complex128) color.Color {
	const iterations = 37
	const contrast = 7
	for i := range iterations {
		z -= (z - 1/(z*z*z)) / 4
		if cmplx.Abs(z*z*z*z-1) < 1e-6 {
			return color.Gray{255 - contrast*uint8(i)}
		}
	}
	return color.Black
}

type Coord struct {
	x int
	y int
}
type Pixel struct {
	loc   Coord
	value color.Color
}

type Handler func(complex128) color.Color

func generateFractal(name string, width int, height int) {
	fractalMap := map[string]Handler{
		"julia":      julia,
		"mandelbrot": mandelbrot,
		"newton":     newton,
		"sqrt":       sqrt,
		"acos":       acos,
	}
	fn, ok := fractalMap[name]
	if !ok {
		log.Fatalln("Unknown fractal")
	}

	const (
		xmin, ymin, xmax, ymax = -2, -2, +2, +2
	)

	wg := new(sync.WaitGroup)

	coords := make([]Coord, 0, height*width)
	pixels := make(chan Pixel, runtime.NumCPU()*2)

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for py := range height {
		// y := float64(py)/height*(ymax-ymin)
		for px := range width {
			// x := float64(px/width*(xmax-xmin)) + xmin
			coords = append(coords, Coord{px, py})
		}
	}

	for _, c := range coords {
		y := ymin + float64(c.y)/float64(height)*(ymax-ymin)
		x := xmin + float64(c.x)/float64(width)*(xmax-xmin)
		z := complex(x, y)
		wg.Add(1)
		go func(c Coord, z complex128) {
			defer wg.Done()
			// fmt.Fprintf(os.Stderr, "Working on: (%d, %d)\n", c.x, c.y)
			pixels <- Pixel{c, fn(z)}
		}(c, z)
	}

	go func() {
		wg.Wait()
		close(pixels)
	}()

	for pixel := range pixels {
		img.Set(pixel.loc.x, pixel.loc.y, pixel.value)
	}
	if err := png.Encode(os.Stdout, img); err != nil {
		log.Fatalln("Failed to encode image")
	}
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
	name := flag.String("name", "mandelbrot", "fractal to generate, choices are [julia, mandelbrot, newton, acos, sqrt]")
	width := flag.Int("width", 1024, "width of output in pixels")
	height := flag.Int("height", 1024, "height of the output in pixels")
	flag.Parse()
	done := make(chan bool)
	go spinner(done)
	generateFractal(*name, *width, *height)
	done <- true
}
