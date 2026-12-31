package shareimage

import (
	"context"
	"image"
	"image/color"
	"strconv"
)

// Service is a service that a card shows, as the catalogue displays it.
type Service struct {
	ID, Mark, Color string
}

// Template is what the card of a template of the Store shows.
type Template struct {
	Title, Summary string
	// Color is the name of a color of the design.
	Color string
	// Services are those of the steps, in order.
	Services []Service
}

// Template returns the card of a template of the Store.
func (r *Renderer) Template(ctx context.Context, t Template, language string) (Image, error) {
	text := r.textsOf(language)
	return r.cards.get(ctx, []any{"template", text, t}, func() (Image, error) { return r.drawTemplate(t, text) })
}

func (r *Renderer) drawTemplate(t Template, text words) (Image, error) {
	c := newCanvas(toneOf(t.Color))
	c.backdrop()
	if err := r.header(c, text.Template); err != nil {
		return Image{}, err
	}
	if err := r.pills(c, pill{"store", text.Free}, pill{"shield-check", text.Verified}); err != nil {
		return Image{}, err
	}
	const pillsEnd, chainTop, radius = 184, Height - 52 - 80, 40
	if err := r.heading(c, heading{
		title: t.Title, description: t.Summary, size: 160, width: 1000, lines: 2, descriptionWidth: 1000,
		start: pillsEnd + 22, end: chainTop - 28,
	}); err != nil {
		return Image{}, err
	}
	if err := r.chain(c, t.Services, point{margin + radius, chainTop + radius}, radius); err != nil {
		return Image{}, err
	}
	return encode(c)
}

// backdrop draws the large pale discs that some grounds have in the design.
func (c *canvas) backdrop() {
	light := func(opacity float64) color.NRGBA { return faded(color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF}, opacity) }
	switch c.ground {
	case mandarine, orgeat:
		c.disc(light(0.16), point{1160, 80}, 260)
		c.disc(faded(cassis, 0.08), point{1160, 480}, 150)
	case pistache, curacao, grenadine: // the design has no card on grenadine
		c.disc(light(0.24), point{1160, 60}, 280)
	}
}

type pill struct{ icon, label string }

// pills draws labels in a row, under the header.
func (r *Renderer) pills(c *canvas, pills ...pill) error {
	const (
		y       = 136
		height  = 48
		padding = 20
		icon    = 20
		size    = 22
	)
	face, err := newTypeface(size, 0, 1, r.bold)
	if err != nil {
		return err
	}
	x := float64(margin)
	for _, p := range pills {
		width := padding + icon + 10 + face.width(p.label) + padding
		c.capsule(faded(c.ink, 0.1), point{x, y}, width, height)
		left := int(x) + padding
		c.icon(r.icons[p.icon], image.Rect(left, y+(height-icon)/2, left+icon, y+(height+icon)/2))
		face.draw(c, c.ink, x+padding+icon+10, y+(height-size)/2, p.label)
		x += width + 12
	}
	return nil
}

// chain draws the services of the steps, each over the previous one.
func (r *Renderer) chain(c *canvas, services []Service, center point, radius float64) error {
	const shown = 4
	const overlap, ring = 14, 6
	for i, s := range services[:min(len(services), shown)] {
		if i > 0 {
			center.x += 2*radius - overlap
			c.disc(c.ground, center, radius+ring)
		}
		if err := r.drop(c, s, center, radius); err != nil {
			return err
		}
	}
	if more := len(services) - shown; more > 0 {
		face, err := newTypeface(30, 0, 1, r.bold)
		if err != nil {
			return err
		}
		face.draw(c, c.ink, center.x+radius+26, center.y-15, "+"+strconv.Itoa(more))
	}
	return nil
}
