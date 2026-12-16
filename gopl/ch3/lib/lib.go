package lib

import "image/color"

type Coord struct {
	X int
	Y int
}
type Pixel struct {
	Loc   Coord
	Value color.Color
}
