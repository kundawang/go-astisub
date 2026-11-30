package astisub

import (
	"testing"
	"time"

	"github.com/asticode/go-astikit"
	"github.com/stretchr/testify/assert"
)

func TestTTMLDuration(t *testing.T) {
	// Unmarshal hh:mm:ss.mmm format - clock time
	var d = &TTMLInDuration{}
	err := d.UnmarshalText([]byte("12:34:56.789"))
	assert.NoError(t, err)
	assert.Equal(t, 12*time.Hour+34*time.Minute+56*time.Second+789*time.Millisecond, d.duration())

	// Marshal
	b, err := TTMLOutDuration(d.duration()).MarshalText()
	assert.NoError(t, err)
	assert.Equal(t, "12:34:56.789", string(b))

	// Unmarshal hh:mm:ss:fff format
	err = d.UnmarshalText([]byte("12:34:56:2"))
	assert.NoError(t, err)
	assert.Equal(t, 12*time.Hour+34*time.Minute+56*time.Second, d.duration())
	assert.Equal(t, 2, d.frames)

	// Duration
	d.framerate = 8
	assert.Equal(t, 12*time.Hour+34*time.Minute+56*time.Second+250*time.Millisecond, d.duration())

	// Unmarshal offset time
	err = d.UnmarshalText([]byte("123h"))
	assert.Equal(t, 123*time.Hour, d.duration())
	assert.NoError(t, err)

	err = d.UnmarshalText([]byte("123.4h"))
	assert.Equal(t, 123*time.Hour+4*time.Hour/10, d.duration())
	assert.NoError(t, err)

	err = d.UnmarshalText([]byte("123m"))
	assert.Equal(t, 123*time.Minute, d.duration())
	assert.NoError(t, err)

	err = d.UnmarshalText([]byte("123.4m"))
	assert.Equal(t, 123*time.Minute+4*time.Minute/10, d.duration())
	assert.NoError(t, err)

	err = d.UnmarshalText([]byte("123s"))
	assert.Equal(t, 123*time.Second, d.duration())
	assert.NoError(t, err)

	err = d.UnmarshalText([]byte("123.4s"))
	assert.Equal(t, 123*time.Second+4*time.Second/10, d.duration())
	assert.NoError(t, err)

	err = d.UnmarshalText([]byte("123ms"))
	assert.Equal(t, 123*time.Millisecond, d.duration())
	assert.NoError(t, err)

	err = d.UnmarshalText([]byte("123.4ms"))
	assert.Equal(t, 123*time.Millisecond+4*time.Millisecond/10, d.duration())
	assert.NoError(t, err)

	d.framerate = 25
	err = d.UnmarshalText([]byte("100f"))
	assert.Equal(t, 4*time.Second, d.duration())
	assert.NoError(t, err)

	// Tick rate duration
	d.tickrate = 4
	err = d.UnmarshalText([]byte("6t"))
	assert.Equal(t, time.Second+500*time.Millisecond, d.duration())
	assert.NoError(t, err)
}

func TestTTMLStyleIDs(t *testing.T) {
	// No style and a single ID keep their historical shape
	assert.Nil(t, ttmlStyleIDs(""))
	assert.Equal(t, []string{"a"}, ttmlStyleIDs("a"))
	// Multiple IDs are split on any whitespace and ordered
	assert.Equal(t, []string{"a", "b", "c"}, ttmlStyleIDs("  a\t b\n c "))
}

func TestEffectiveStyleAttributesChain(t *testing.T) {
	// base -> middle -> top, each adding or overriding a property
	base := &Style{ID: "base", InlineStyle: &StyleAttributes{
		TTMLColor:      ColorWhite,
		TTMLFontFamily: astikit.StrPtr("monospace"),
	}}
	middle := &Style{ID: "middle", InlineStyle: &StyleAttributes{
		TTMLFontWeight: astikit.StrPtr("bold"),
	}, Style: base}
	top := &Style{ID: "top", InlineStyle: &StyleAttributes{
		TTMLColor: ColorRed,
	}, Style: middle}

	attrs, err := top.EffectiveStyleAttributes()
	assert.NoError(t, err)
	// The nearer style's own color wins; inherited properties still flow down
	assert.Equal(t, ColorRed, attrs.TTMLColor)
	assert.Equal(t, "bold", *attrs.TTMLFontWeight)
	assert.Equal(t, "monospace", *attrs.TTMLFontFamily)
}

func TestEffectiveStyleAttributesOrderedReferences(t *testing.T) {
	red := &Style{ID: "red", InlineStyle: &StyleAttributes{TTMLColor: ColorRed, TTMLFontStyle: astikit.StrPtr("italic")}}
	blueBold := &Style{ID: "blueBold", InlineStyle: &StyleAttributes{TTMLColor: ColorBlue, TTMLFontWeight: astikit.StrPtr("bold")}}

	// First reference wins on the shared color; disjoint properties combine.
	item := &Item{Styles: []*Style{red, blueBold}, Style: red}
	attrs, err := item.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, ColorRed, attrs.TTMLColor)
	assert.Equal(t, "bold", *attrs.TTMLFontWeight)
	assert.Equal(t, "italic", *attrs.TTMLFontStyle)

	// Reversing the order flips the winning color but keeps both properties.
	reversed := &Item{Styles: []*Style{blueBold, red}, Style: blueBold}
	attrs, err = reversed.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, ColorBlue, attrs.TTMLColor)
	assert.Equal(t, "bold", *attrs.TTMLFontWeight)
	assert.Equal(t, "italic", *attrs.TTMLFontStyle)
}

func TestEffectiveStyleAttributesInlineWins(t *testing.T) {
	red := &Style{ID: "red", InlineStyle: &StyleAttributes{TTMLColor: ColorRed}}
	item := &Item{
		Style:       red,
		InlineStyle: &StyleAttributes{TTMLColor: ColorGreen},
	}
	attrs, err := item.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, ColorGreen, attrs.TTMLColor)
}

func TestEffectiveStyleAttributesProgrammaticCycle(t *testing.T) {
	// A cycle built directly on the model (not via the parser) must return an
	// error from resolution rather than recursing forever.
	a := &Style{ID: "a", InlineStyle: &StyleAttributes{TTMLColor: ColorRed}}
	b := &Style{ID: "b", InlineStyle: &StyleAttributes{TTMLColor: ColorBlue}}
	a.Style = b
	b.Style = a

	_, err := a.EffectiveStyleAttributes()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "cyclic style reference")

	// The same cycle reached through an item is reported too.
	_, err = (&Item{Style: a}).EffectiveStyleAttributes()
	assert.Error(t, err)
}

func TestValidateTTMLStyleGraphDiamond(t *testing.T) {
	// A diamond (a references b and c, both referencing d) is acyclic and must
	// be accepted even though d is reached twice.
	d := &Style{ID: "d", InlineStyle: &StyleAttributes{TTMLColor: ColorWhite}}
	b := &Style{ID: "b", Style: d}
	c := &Style{ID: "c", Style: d}
	a := &Style{ID: "a", Styles: []*Style{b, c}, Style: b}
	assert.NoError(t, validateTTMLStyleGraph(map[string]*Style{"a": a, "b": b, "c": c, "d": d}))
}
