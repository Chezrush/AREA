package shareimage

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/lang"
)

func newRenderer(t *testing.T, host string) *Renderer {
	t.Helper()
	r, err := New(host)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func decode(t *testing.T, i Image) image.Image {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(i.PNG))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func TestSite(t *testing.T) {
	r := newRenderer(t, "area.example")
	versions := map[string]string{}
	for _, language := range lang.Supported() {
		card := r.Site(language)
		img := decode(t, card)
		if got := img.Bounds().Size(); got != image.Pt(Width, Height) {
			t.Errorf("%s: size %v", language, got)
		}
		// WhatsApp asks for less than 600 KB, and is reported to drop pictures from 300 KB.
		if len(card.PNG) > 300_000 {
			t.Errorf("%s: %d bytes", language, len(card.PNG))
		}
		for name, c := range map[string]struct {
			x, y int
			want color.NRGBA
		}{
			"ground": {10, Height - 10, mandarine}, "drop of Discord": {1008, 300 + 55, curacao},
			"ground of its logo": {1008, 300 + 36, orgeat}, "logo of AREA": {margin + 24, top + 20, cassis},
		} {
			if got := color.NRGBAModel.Convert(img.At(c.x, c.y)); got != c.want {
				t.Errorf("%s: the %s is %v, want %v", language, name, got, c.want)
			}
		}
		if other, taken := versions[card.Version]; taken || len(card.Version) != 12 {
			t.Errorf("%s: version %q, also of %q", language, card.Version, other)
		}
		versions[card.Version] = language
	}
	if r.Site("de").Version != r.Site("en").Version {
		t.Error("an unknown language does not give the card in English")
	}
	if r.Site("en").Version != newRenderer(t, "area.example").Site("en").Version {
		t.Error("the same card has two versions")
	}
	if r.Site("en").Version == newRenderer(t, "other.example").Site("en").Version {
		t.Error("another card has the same version")
	}
}

// Every text leaves the margins of the card free, whatever its length.
func TestHeadingStaysInsideTheMargins(t *testing.T) {
	r := newRenderer(t, "area.example")
	for name, title := range map[string]string{
		"short": "Hi", "long": strings.Repeat("every morning ", 30), "one word": strings.Repeat("W", 200),
		"emoji": "Live 🎮 Twitch",
	} {
		c := newCanvas(mandarine)
		if err := r.heading(c, heading{title: title, description: title, size: 132, width: 560, lines: 3, descriptionWidth: 350, start: 136, end: Height - margin}); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		ground := c.img.RGBAAt(0, 0)
		for y := range Height {
			for x := range Width {
				// A letter may stand out of its own box by a few pixels.
				inside := x >= margin-8 && x <= margin+560+8 && y >= top && y <= Height-margin+8
				if !inside && c.img.RGBAAt(x, y) != ground {
					t.Fatalf("%s: drawn at %d, %d", name, x, y)
				}
			}
		}
	}
}

func TestHeadingWithoutATitle(t *testing.T) {
	r := newRenderer(t, "area.example")
	for _, title := range []string{"", "🎮", "日本語のタイトル", "\u200b"} {
		if err := r.heading(newCanvas(mandarine), heading{title: title, size: 132, width: 560, lines: 3, start: 136, end: Height - margin}); !errors.Is(err, ErrNoTitle) {
			t.Errorf("%q: %v", title, err)
		}
	}
}

func TestWrap(t *testing.T) {
	r := newRenderer(t, "area.example")
	face, err := newTypeface(30, 0, 1.3, r.medium)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		text  string
		width float64
		lines int
		want  []string
		whole bool
	}{
		{"", 300, 2, nil, true},
		{"one", 300, 2, []string{"one"}, true},
		{"  one \n two  ", 300, 2, []string{"one two"}, true},
		{"When this happens, do that.", 300, 2, []string{"When this happens,", "do that."}, true},
		{"When this happens, do that.", 300, 1, []string{"When this happens…"}, false},
		{"Live 🎮 on Twitch", 300, 1, []string{"Live on Twitch"}, true},
		{"e\u0301te\u0301", 300, 1, []string{"été"}, true},
		{"a\x00b\u00adc\u200bd\ufeffe q\u0301", 300, 1, []string{"abcde q"}, true},
		{"\xff\xfebytes", 300, 1, []string{"bytes"}, true},
		{"Constantinople GitHub", 150, 3, []string{"Constantin", "ople", "GitHub"}, false},
		{"W", 1, 2, []string{"W"}, false},
	} {
		got, whole := face.wrap(face.clean(c.text), c.width, c.lines)
		if whole != c.whole || strings.Join(got, "|") != strings.Join(c.want, "|") {
			t.Errorf("wrap(%q, %v, %d) = %q, %t, want %q, %t", c.text, c.width, c.lines, got, whole, c.want, c.whole)
		}
		for _, line := range got {
			if len(line) > 1 && face.width(line) > c.width {
				t.Errorf("%q is %.0f px wide", line, face.width(line))
			}
		}
	}
	if got := face.clean(strings.Repeat("a", 10*maxRunes)); len(got) != maxRunes {
		t.Errorf("%d characters are kept", len(got))
	}
}

// The poster font has few characters: the others come from Inter.
func TestTypefaceFallsBack(t *testing.T) {
	r := newRenderer(t, "area.example")
	face, err := newTypeface(100, 0, 1, r.poster, r.bold)
	if err != nil {
		t.Fatal(err)
	}
	if face.faceOf('A') != face.faces[0] || face.faceOf('Ж') != face.faces[1] || face.faceOf('🎮') != nil {
		t.Error("a character comes from the wrong font")
	}
}

func TestDisc(t *testing.T) {
	c := newCanvas(mandarine)
	c.disc(cassis, point{100, 100}, 20)
	painted := 0
	for y := range Height {
		for x := range Width {
			if c.img.RGBAAt(x, y) != c.img.RGBAAt(0, 0) {
				painted++
			}
		}
	}
	if area := math.Pi * 20 * 20; math.Abs(float64(painted)-area) > area/8 {
		t.Errorf("%d pixels painted, want about %.0f", painted, area)
	}
	c.disc(cassis, point{-500, -500}, 20) // out of the card
}

// A title that fits at a smaller size is never cut: here the whole of it is drawn, over two lines.
func TestHeadingShrinksBeforeItCuts(t *testing.T) {
	r := newRenderer(t, "area.example")
	drawn := func(title string) []byte {
		c := newCanvas(mandarine)
		if err := r.heading(c, heading{title: title, size: 132, width: 560, lines: 3, start: 136, end: Height - margin}); err != nil {
			t.Fatal(err)
		}
		return c.img.Pix
	}
	if bytes.Equal(drawn("Constantinople GitHub"), drawn("Constantinople Gitlab")) {
		t.Error("the second word of the title is not drawn")
	}
}

func TestTemplate(t *testing.T) {
	r := newRenderer(t, "area.example")
	template := Template{
		Title: "Tell everyone", Summary: "Every new GitHub issue is announced on Discord.", Color: "pistache",
		Services: []Service{{ID: "github", Mark: "Gh", Color: "cassis"}, {ID: "unknown", Mark: "Un", Color: "litchi"}},
	}
	draw := func(change func(*Template), language string) Image {
		asked := template
		change(&asked)
		card, err := r.Template(t.Context(), asked, language)
		if err != nil {
			t.Fatal(err)
		}
		return card
	}
	card := draw(func(*Template) {}, "en")
	img := decode(t, card)
	for name, c := range map[string]struct {
		x, y int
		want color.NRGBA
	}{
		"ground": {600, 600, pistache}, "logo of a known service": {104 - 34, 538 + 8, cassis}, "mark of an unknown one": {170 + 34, 538, litchi},
	} {
		if got := color.NRGBAModel.Convert(img.At(c.x, c.y)); got != c.want {
			t.Errorf("the %s is %v, want %v", name, got, c.want)
		}
	}

	versions := map[string]string{card.Version: "the card"}
	for name, other := range map[string]Image{
		"title":    draw(func(a *Template) { a.Title = "Tell nobody" }, "en"),
		"summary":  draw(func(a *Template) { a.Summary = "" }, "en"),
		"color":    draw(func(a *Template) { a.Color = "cassis" }, "en"),
		"services": draw(func(a *Template) { a.Services = nil }, "en"),
		"many":     draw(func(a *Template) { a.Services = slices.Repeat(a.Services, 4) }, "en"),
		"language": draw(func(*Template) {}, "fr"),
	} {
		if same, taken := versions[other.Version]; taken {
			t.Errorf("%s: same picture as %s", name, same)
		}
		versions[other.Version] = name
	}
	if again := draw(func(*Template) {}, "en"); again.Version != card.Version {
		t.Error("the same card has two versions")
	}

	if _, err := r.Template(t.Context(), Template{Title: "日本語"}, "en"); !errors.Is(err, ErrNoTitle) {
		t.Errorf("a title that cannot be drawn: %v", err)
	}
}

// Each color of the design has its own ground, on which the texts can be read.
func TestToneOf(t *testing.T) {
	seen := map[color.NRGBA]bool{}
	for _, name := range []string{"mandarine", "curacao", "litchi", "pistache", "grenadine", "orgeat", "cassis"} {
		tone := toneOf(name)
		if seen[tone] || newCanvas(tone).ink == tone {
			t.Errorf("%s: %v", name, tone)
		}
		seen[tone] = true
	}
	if toneOf("unknown") != mandarine {
		t.Error("an unknown color is not the one of the product")
	}
}

// Anyone can choose the text of a card one day: the worst one must not hold the processor.
func BenchmarkLongestTitle(b *testing.B) {
	r, err := New("area.example")
	if err != nil {
		b.Fatal(err)
	}
	for _, text := range []string{strings.Repeat("i", maxRunes), strings.Repeat("W", maxRunes), strings.Repeat("every morning ", 30), "Tell everyone"} {
		b.Run(text[:5], func(b *testing.B) {
			for b.Loop() {
				if _, err := r.drawTemplate(Template{Title: text, Summary: text}, words{}); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
