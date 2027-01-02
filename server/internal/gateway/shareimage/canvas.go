package shareimage

import (
	"image"
	"image/color"
	"image/draw"
	"math"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

// Size of a share image, the one that every messenger expects.
const (
	Width  = 1200
	Height = 630
)

type point struct{ x, y float64 }

// canvas is the picture being drawn. Coordinates are in pixels, from the top left corner.
type canvas struct {
	img *image.RGBA
}

func newCanvas(ground color.Color) *canvas {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	draw.Draw(img, img.Bounds(), image.NewUniform(ground), image.Point{}, draw.Src)
	return &canvas{img: img}
}

// polygon fills a closed outline. Only the area around it is rasterized: a card holds many small shapes.
func (c *canvas) polygon(fill color.Color, outline []point) {
	low, high := outline[0], outline[0]
	for _, p := range outline {
		low = point{math.Min(low.x, p.x), math.Min(low.y, p.y)}
		high = point{math.Max(high.x, p.x), math.Max(high.y, p.y)}
	}
	box := image.Rect(int(math.Floor(low.x)), int(math.Floor(low.y)), int(math.Ceil(high.x)), int(math.Ceil(high.y))).Intersect(c.img.Bounds())
	if box.Empty() {
		return
	}
	shape := vector.NewRasterizer(box.Dx(), box.Dy())
	for i, p := range outline {
		x, y := float32(p.x-float64(box.Min.X)), float32(p.y-float64(box.Min.Y))
		if i == 0 {
			shape.MoveTo(x, y)
		} else {
			shape.LineTo(x, y)
		}
	}
	shape.ClosePath()
	shape.Draw(c.img, box, image.NewUniform(fill), image.Point{})
}

// arc returns the points of an arc, in radians and clockwise from the right.
func arc(center point, radius, from, to float64) []point {
	const steps = 180 // the outline of the largest disc is off by less than a twentieth of a pixel
	points := make([]point, 0, steps+1)
	for i := range steps + 1 {
		sin, cos := math.Sincos(from + (to-from)*float64(i)/steps)
		points = append(points, point{center.x + radius*cos, center.y + radius*sin})
	}
	return points
}

func (c *canvas) disc(fill color.Color, center point, radius float64) {
	c.polygon(fill, arc(center, radius, 0, 2*math.Pi))
}

// picture draws an image scaled to a box.
func (c *canvas) picture(img image.Image, box image.Rectangle) {
	xdraw.CatmullRom.Scale(c.img, box, img, img.Bounds(), draw.Over, nil)
}
