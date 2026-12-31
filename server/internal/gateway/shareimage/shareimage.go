// Package shareimage draws the pictures that go with a link to AREA in a message or a social network
// (Open Graph). They follow the OgCard component of @area/ui; docs/en/adr/0029-share-images.md says why
// they are drawn here.
package shareimage

import (
	"bytes"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"

	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/lang"
)

//go:embed assets/fonts/*.ttf assets/logos/*.png assets/icons/*.png locales.json
var files embed.FS

// The colors of the design (packages/ui-tokens). A share image has no theme.
var (
	mandarine = color.NRGBA{0xFF, 0x7A, 0x1A, 0xFF}
	curacao   = color.NRGBA{0x62, 0xC6, 0xFF, 0xFF}
	litchi    = color.NRGBA{0xFF, 0xB0, 0xC3, 0xFF}
	pistache  = color.NRGBA{0xD2, 0xF0, 0x45, 0xFF}
	grenadine = color.NRGBA{0xFF, 0x3B, 0x54, 0xFF}
	orgeat    = color.NRGBA{0xFF, 0xF7, 0xF2, 0xFF}
	cassis    = color.NRGBA{0x25, 0x06, 0x0F, 0xFF}
)

// toneOf returns a color by its name in the design, the one of the product when it is unknown.
func toneOf(name string) color.NRGBA {
	switch name {
	case "curacao":
		return curacao
	case "litchi":
		return litchi
	case "pistache":
		return pistache
	case "grenadine":
		return grenadine
	case "orgeat":
		return orgeat
	case "cassis":
		return cassis
	}
	return mandarine
}

// Margins of a card. Messengers crop the edges, so no text goes further.
const (
	margin = 64
	top    = 56
)

// Image is a drawn card.
type Image struct {
	PNG []byte
	// Version changes with the picture.
	Version string
}

// words are the texts of the cards in one language.
type words struct {
	SiteTitle       string `json:"siteTitle"`
	SiteDescription string `json:"siteDescription"`
	Template        string `json:"template"`
	Free            string `json:"free"`
	Verified        string `json:"verified"`
}

// Renderer draws the cards. It is safe for concurrent use.
type Renderer struct {
	host                           string
	poster, medium, semibold, bold *sfnt.Font
	logos, icons                   map[string]image.Image
	words                          map[string]words
	site                           map[string]Image
	cards                          *cache
}

// New loads the fonts, the logos and the texts, and draws the card of the site in every language: it
// stands in for any other card, so it must not depend on a drawing that could fail. host is the public
// host name, written on the cards.
func New(host string) (*Renderer, error) {
	r := &Renderer{host: host, site: map[string]Image{}, cards: newCache()}
	for name, target := range map[string]**sfnt.Font{
		"AREAPoster-Black": &r.poster, "InterDisplay-Medium": &r.medium, "InterDisplay-SemiBold": &r.semibold, "InterDisplay-Bold": &r.bold,
	} {
		data, err := files.ReadFile("assets/fonts/" + name + ".ttf")
		if err != nil {
			return nil, fmt.Errorf("share images: %w", err)
		}
		if *target, err = opentype.Parse(data); err != nil {
			return nil, fmt.Errorf("share images: font %s: %w", name, err)
		}
	}
	var err error
	if r.logos, err = pictures("assets/logos"); err != nil {
		return nil, err
	}
	if r.icons, err = pictures("assets/icons"); err != nil {
		return nil, err
	}
	data, err := files.ReadFile("locales.json")
	if err != nil {
		return nil, fmt.Errorf("share images: %w", err)
	}
	if err := json.Unmarshal(data, &r.words); err != nil {
		return nil, fmt.Errorf("share images: texts: %w", err)
	}
	for language, text := range r.words {
		if r.site[language], err = r.drawSite(text); err != nil {
			return nil, fmt.Errorf("share images: %w", err)
		}
	}
	return r, nil
}

// pictures reads the PNG files of a directory, by name without extension.
func pictures(directory string) (map[string]image.Image, error) {
	entries, err := files.ReadDir(directory)
	if err != nil {
		return nil, fmt.Errorf("share images: %w", err)
	}
	found := make(map[string]image.Image, len(entries))
	for _, entry := range entries {
		data, err := files.ReadFile(directory + "/" + entry.Name())
		if err != nil {
			return nil, fmt.Errorf("share images: %w", err)
		}
		if found[strings.TrimSuffix(entry.Name(), ".png")], err = png.Decode(bytes.NewReader(data)); err != nil {
			return nil, fmt.Errorf("share images: %s: %w", entry.Name(), err)
		}
	}
	return found, nil
}

func (r *Renderer) textsOf(language string) words { return r.words[lang.Normalize(language)] }

// Site returns the card of the product: the one of every page that has none of its own. An unknown
// language gives the card in English.
func (r *Renderer) Site(language string) Image { return r.site[lang.Normalize(language)] }

// scattered are the services drawn on the card of the site, with the place of the center of each.
var scattered = []struct {
	service Service
	center  point
}{
	{Service{ID: "github", Color: "cassis"}, point{848, 210}},
	{Service{ID: "discord", Color: "curacao"}, point{1008, 300}},
	{Service{ID: "gmail", Color: "grenadine"}, point{888, 420}},
	{Service{ID: "spotify", Color: "pistache"}, point{1068, 480}},
	{Service{ID: "twitch", Color: "litchi"}, point{768, 530}},
}

func (r *Renderer) drawSite(text words) (Image, error) {
	c := newCanvas(mandarine)
	for _, s := range scattered {
		c.disc(faded(cassis, 0.25), point{s.center.x, s.center.y + 9}, 64)
		if err := r.drop(c, s.service, s.center, 64); err != nil {
			return Image{}, err
		}
	}
	if err := r.header(c, r.host); err != nil {
		return Image{}, err
	}
	// The services take the right half.
	if err := r.heading(c, heading{title: text.SiteTitle, description: text.SiteDescription, size: 132, width: 560, lines: 3, descriptionWidth: 350, start: 136, end: Height - margin}); err != nil {
		return Image{}, err
	}
	return encode(c)
}

// header writes the logo and, on the right, what the card is about.
func (r *Renderer) header(c *canvas, label string) error {
	const height = 40
	logo := r.logos["area-ink"]
	if c.ground == cassis {
		logo = r.logos["area-orgeat"]
	}
	c.picture(logo, image.Rect(margin, top, margin+height*logo.Bounds().Dx()/logo.Bounds().Dy(), top+height))
	face, err := newTypeface(26, 0, 1, r.semibold)
	if err != nil {
		return err
	}
	label = face.shorten(face.clean(label), 700)
	face.draw(c, faded(c.ink, 0.8), Width-margin-face.width(label), top+(height-26)/2, label)
	return nil
}

// heading is the title of a card and the sentence under it.
type heading struct {
	title, description string
	// size is the largest one of the title, in pixels.
	size  float64
	width float64
	lines int

	descriptionWidth float64
	// start and end are the room of the title and the sentence, from the top of the card.
	start, end float64
}

// ErrNoTitle says that the fonts have none of the characters of a title: Latin, Greek and Cyrillic are
// covered, not Chinese, Japanese or Arabic. A card without its title is worth less than the one of the site.
var ErrNoTitle = errors.New("the fonts have no character of the title")

// heading writes the title as large as the space above the margin lets it be: a long one gets smaller,
// and is cut only at the smallest size.
func (r *Renderer) heading(c *canvas, h heading) error {
	const (
		gap      = 18
		smallest = 72
		step     = 4
	)
	sentence, err := newTypeface(30, 0, 1.3, r.medium)
	if err != nil {
		return err
	}
	faint := c.ink
	if c.ground == cassis {
		faint = faded(c.ink, 0.75)
	}
	description, _ := sentence.wrap(sentence.clean(h.description), h.descriptionWidth, 2)
	room := h.end - h.start - gap - sentence.leading*float64(len(description))
	var cleaned string
	for size := h.size; ; size -= step {
		poster, err := newTypeface(size, -0.02, 1.02, r.poster, r.bold)
		if err != nil {
			return err
		}
		if cleaned == "" { // the same characters at every size
			cleaned = poster.clean(h.title)
		}
		title, whole := poster.wrap(cleaned, h.width, h.lines)
		if len(title) == 0 {
			return ErrNoTitle
		}
		if size > smallest && (!whole || poster.leading*float64(len(title)) > room) {
			continue
		}
		bottom := poster.draw(c, c.ink, margin, h.start, title...)
		sentence.draw(c, faint, margin, bottom+gap, description...)
		return nil
	}
}

// drop draws a service: a colored disc with a glint, and its logo on a light ground. A service whose logo
// is not here shows its mark, the two letters of the catalogue.
func (r *Renderer) drop(c *canvas, s Service, center point, radius float64) error {
	tone := toneOf(s.Color)
	if tone == c.ground { // an edge, or it would not be seen
		c.disc(faded(c.ink, 0.3), center, radius)
		c.disc(tone, center, radius-3)
	} else {
		c.disc(tone, center, radius)
	}
	// The glint is a part of a ring, at the top left.
	const middle, half = math.Pi * 216 / 180, math.Pi * 24 / 180
	outer := arc(center, radius*0.89, middle-half, middle+half)
	c.polygon(faded(orgeat, 0.6), append(outer, arc(center, radius*0.805, middle+half, middle-half)...))
	logo, known := r.logos[s.ID]
	if !known {
		ink := cassis
		if tone == cassis {
			ink = orgeat
		}
		face, err := newTypeface(radius*0.76, -0.02, 1, r.bold)
		if err != nil {
			return err
		}
		mark := face.clean(s.Mark)
		face.draw(c, ink, center.x-face.width(mark)/2, center.y-face.leading/2, mark)
		return nil
	}
	c.disc(orgeat, center, radius*0.62)
	side := radius / 2
	c.picture(logo, image.Rect(int(center.x-side), int(center.y-side), int(center.x+side), int(center.y+side)))
	return nil
}

func faded(c color.NRGBA, opacity float64) color.NRGBA {
	c.A = uint8(math.Round(255 * opacity))
	return c
}

func encode(c *canvas) (Image, error) {
	var file bytes.Buffer
	if err := png.Encode(&file, c.img); err != nil {
		return Image{}, fmt.Errorf("encode a share image: %w", err)
	}
	return Image{PNG: file.Bytes(), Version: hex.EncodeToString(crypto.Digest(file.Bytes()))[:12]}, nil
}
