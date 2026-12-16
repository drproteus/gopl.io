package main

import (
	"image"
	"image/color"
	"image/color/palette"
	"image/gif"
	"math"
	"math/cmplx"
	"os"
	"runtime"
	"sync"

	. "github.com/drproteus/practical-go/gopl/ch3/lib"
	. "github.com/drproteus/practical-go/utils"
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

type Options struct {
	width    int
	height   int
	xMin     float64
	xMax     float64
	yMin     float64
	yMax     float64
	cInitial complex128
}

func generateFrame(o Options) *image.Paletted {
	wg := new(sync.WaitGroup)

	coords := make([]Coord, 0, o.height*o.width)
	pixels := make(chan Pixel, runtime.NumCPU()*2)

	img := image.NewPaletted(image.Rect(0, 0, o.width, o.height), palette.Plan9)

	// c := -0.8 + 0.156i
	c := o.cInitial
	for py := range o.height {
		// y := float64(py)/height*(ymax-ymin)
		for px := range o.width {
			// x := float64(px/width*(xmax-xmin)) + xmin
			coords = append(coords, Coord{X: px, Y: py})
		}
	}

	for _, xy := range coords {
		y := o.yMin + float64(xy.Y)/float64(o.height)*(o.yMax-o.yMin)
		x := o.xMin + float64(xy.X)/float64(o.width)*(o.xMax-o.xMin)
		z := complex(x, y)
		wg.Add(1)
		go func(xy Coord, z complex128) {
			defer wg.Done()
			pixels <- Pixel{Loc: xy, Value: julia(z, c)}
		}(xy, z)
	}

	go func() {
		wg.Wait()
		close(pixels)
	}()

	for pixel := range pixels {
		img.Set(pixel.Loc.X, pixel.Loc.Y, pixel.Value)
	}
	return img
}

func main() {
	nFrames := 20
	anim := gif.GIF{LoopCount: nFrames}
	b := 0.7885
	options := Options{
		width:  800,
		height: 800,
		xMin:   -2,
		yMin:   -2,
		xMax:   2,
		yMax:   2,
	}
	done := make(chan bool)
	go Spinner(done)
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
