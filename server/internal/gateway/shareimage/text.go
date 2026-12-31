package shareimage

import (
	"fmt"
	"image"
	"image/color"
	"sort"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/norm"
)

const ellipsis = "…"

// maxRunes bounds the text that is measured and drawn, whatever its author wrote.
const maxRunes = 300

// typeface is a font at one size, with the font that has the characters it lacks. It is not safe for
// concurrent use.
type typeface struct {
	fonts    []*sfnt.Font
	faces    []font.Face
	tracking fixed.Int26_6
	leading  float64
}

// newTypeface takes the space between letters in ems and the height of a line in sizes, as CSS does.
func newTypeface(size, tracking, leading float64, fonts ...*sfnt.Font) (*typeface, error) {
	t := &typeface{fonts: fonts, tracking: toFixed(size * tracking), leading: size * leading}
	for _, f := range fonts {
		face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
		if err != nil {
			return nil, fmt.Errorf("size a font: %w", err)
		}
		t.faces = append(t.faces, face)
	}
	return t, nil
}

func toFixed(pixels float64) fixed.Int26_6 { return fixed.Int26_6(pixels * 64) }

// faceOf returns the first face that has the character, or nil.
func (t *typeface) faceOf(r rune) font.Face {
	for i, f := range t.fonts {
		if index, err := f.GlyphIndex(nil, r); err == nil && index != 0 {
			return t.faces[i]
		}
	}
	return nil
}

// clean keeps what the fonts can draw: neither an emoji nor a script they lack, nor what has no shape
// of its own, such as a control character or an accent that no letter carries. It joins the spaces.
func (t *typeface) clean(text string) string {
	const longestRune = 4
	// Cut before the work: the text may be much longer than what is kept.
	text = strings.ToValidUTF8(text[:min(len(text), 4*longestRune*maxRunes)], "")
	var kept strings.Builder
	count := 0
	for _, r := range norm.NFC.String(strings.Join(strings.Fields(text), " ")) {
		if count == maxRunes {
			break
		}
		if !unicode.In(r, unicode.C, unicode.M) && t.faceOf(r) != nil {
			kept.WriteRune(r)
			count++
		}
	}
	return strings.Join(strings.Fields(kept.String()), " ")
}

// walk calls visit with each character and the distance of its origin from the start of the line, and
// returns the width of the line.
func (t *typeface) walk(line string, visit func(face font.Face, r rune, x fixed.Int26_6)) fixed.Int26_6 {
	var x fixed.Int26_6
	var before font.Face
	var previous rune
	for _, r := range line {
		face := t.faceOf(r)
		if face == nil {
			continue
		}
		if before != nil {
			x += t.tracking
			if before == face {
				x += face.Kern(previous, r)
			}
		}
		if visit != nil {
			visit(face, r, x)
		}
		advance, _ := face.GlyphAdvance(r)
		x += advance
		before, previous = face, r
	}
	return x
}

func (t *typeface) width(line string) float64 { return float64(t.walk(line, nil)) / 64 }

// wrap cuts a cleaned text into lines no wider than width. whole is false when the text had to be damaged to
// fit: a word cut in two, or an ellipsis at the end.
func (t *typeface) wrap(text string, width float64, lines int) (wrapped []string, whole bool) {
	words := strings.Fields(text)
	whole = true
	for len(words) > 0 {
		if len(wrapped) == lines-1 {
			rest := strings.Join(words, " ")
			last := t.shorten(rest, width)
			return append(wrapped, last), whole && last == rest
		}
		line, taken := words[0], 1
		if t.width(line) > width {
			whole = false
			line = t.start(line, width)
			if rest := words[0][len(line):]; rest != "" {
				words[0] = rest
				taken = 0
			}
		}
		for taken > 0 && taken < len(words) && t.width(line+" "+words[taken]) <= width {
			line += " " + words[taken]
			taken++
		}
		wrapped = append(wrapped, line)
		words = words[taken:]
	}
	return wrapped, whole
}

// start returns the longest beginning of a word that fits in width, one character at least.
func (t *typeface) start(word string, width float64) string {
	runes := []rune(word)
	return string(runes[:max(1, longest(runes, func(part string) bool { return t.width(part) <= width }))])
}

// shorten cuts the end of a line that is too wide.
func (t *typeface) shorten(line string, width float64) string {
	if t.width(line) <= width {
		return line
	}
	cut := func(part string) string { return strings.TrimRight(part, " ,.;:") + ellipsis }
	runes := []rune(line)
	return cut(string(runes[:longest(runes, func(part string) bool { return t.width(cut(part)) <= width })]))
}

// longest returns how many of the first characters fit. It tries few lengths: each costs a measure.
func longest(text []rune, fits func(string) bool) int {
	return sort.Search(len(text), func(i int) bool { return !fits(string(text[:i+1])) })
}

// draw writes lines under top and returns the bottom of the last one.
func (t *typeface) draw(c *canvas, fill color.Color, x, top float64, lines ...string) float64 {
	metrics := t.faces[0].Metrics()
	ascent, descent := float64(metrics.Ascent)/64, float64(metrics.Descent)/64
	for _, line := range lines {
		// As in CSS: the letters are centered in the height of the line.
		baseline := top + (t.leading-ascent-descent)/2 + ascent
		t.walk(line, func(face font.Face, r rune, offset fixed.Int26_6) {
			pen := font.Drawer{
				Dst: c.img, Src: image.NewUniform(fill), Face: face,
				Dot: fixed.Point26_6{X: toFixed(x) + offset, Y: toFixed(baseline)},
			}
			pen.DrawString(string(r))
		})
		top += t.leading
	}
	return top
}
