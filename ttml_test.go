package astisub_test

import (
	"bytes"
	"io/ioutil"
	"strings"
	"testing"

	"github.com/asticode/go-astikit"

	"github.com/asticode/go-astisub"
	"github.com/stretchr/testify/assert"
)

func TestTTML(t *testing.T) {
	// Open
	s, err := astisub.OpenFile("./testdata/example-in.ttml")
	assert.NoError(t, err)
	assertSubtitleItems(t, s)
	// Metadata
	assert.Equal(t, &astisub.Metadata{Framerate: 25, Language: astisub.LanguageFrench, Title: "Title test", TTMLCopyright: "Copyright test"}, s.Metadata)
	// Styles
	assert.Equal(t, 3, len(s.Styles))
	assert.Equal(t, astisub.Style{ID: "style_0", InlineStyle: &astisub.StyleAttributes{STLColor: astisub.ColorWhite, TTMLColor: astisub.ColorWhite, TTMLExtent: astikit.StrPtr("100% 10%"), TTMLFontFamily: astikit.StrPtr("sansSerif"), TTMLFontStyle: astikit.StrPtr("normal"), TTMLOrigin: astikit.StrPtr("0% 90%"), TTMLTextAlign: astikit.StrPtr("center"), WebVTTAlign: "center", WebVTTLine: "0%", WebVTTLines: 2, WebVTTPosition: &astisub.WebVTTPosition{XPosition: "90%"}, WebVTTRegionAnchor: "0%,100%", WebVTTScroll: "", WebVTTSize: "100%", WebVTTViewportAnchor: "0%,100%", WebVTTWidth: "100%"}, Style: s.Styles["style_2"]}, *s.Styles["style_0"])
	assert.Equal(t, astisub.Style{ID: "style_1", InlineStyle: &astisub.StyleAttributes{STLColor: astisub.ColorWhite, TTMLColor: astisub.ColorWhite, TTMLExtent: astikit.StrPtr("100% 13%"), TTMLFontFamily: astikit.StrPtr("sansSerif"), TTMLFontStyle: astikit.StrPtr("normal"), TTMLOrigin: astikit.StrPtr("0% 87%"), TTMLTextAlign: astikit.StrPtr("center"), WebVTTAlign: "center", WebVTTLine: "0%", WebVTTLines: 2, WebVTTPosition: &astisub.WebVTTPosition{XPosition: "87%"}, WebVTTRegionAnchor: "0%,100%", WebVTTScroll: "", WebVTTSize: "100%", WebVTTViewportAnchor: "0%,100%", WebVTTWidth: "100%"}}, *s.Styles["style_1"])
	assert.Equal(t, astisub.Style{ID: "style_2", InlineStyle: &astisub.StyleAttributes{STLColor: astisub.ColorWhite, TTMLColor: astisub.ColorWhite, TTMLExtent: astikit.StrPtr("100% 20%"), TTMLFontFamily: astikit.StrPtr("sansSerif"), TTMLFontStyle: astikit.StrPtr("normal"), TTMLOrigin: astikit.StrPtr("0% 80%"), TTMLTextAlign: astikit.StrPtr("center"), WebVTTAlign: "center", WebVTTLine: "0%", WebVTTLines: 4, WebVTTPosition: &astisub.WebVTTPosition{XPosition: "80%"}, WebVTTRegionAnchor: "0%,100%", WebVTTScroll: "", WebVTTSize: "100%", WebVTTViewportAnchor: "0%,100%", WebVTTWidth: "100%"}}, *s.Styles["style_2"])
	// Regions
	assert.Equal(t, 3, len(s.Regions))
	assert.Equal(t, astisub.Region{ID: "region_0", Style: s.Styles["style_0"], InlineStyle: &astisub.StyleAttributes{STLColor: astisub.ColorBlue, TTMLColor: astisub.ColorBlue}}, *s.Regions["region_0"])
	assert.Equal(t, astisub.Region{ID: "region_1", Style: s.Styles["style_1"], InlineStyle: &astisub.StyleAttributes{}}, *s.Regions["region_1"])
	assert.Equal(t, astisub.Region{ID: "region_2", Style: s.Styles["style_2"], InlineStyle: &astisub.StyleAttributes{}}, *s.Regions["region_2"])
	// Items
	assert.Equal(t, s.Regions["region_1"], s.Items[0].Region)
	assert.Equal(t, s.Styles["style_1"], s.Items[0].Style)
	assert.Equal(t, &astisub.StyleAttributes{STLColor: astisub.ColorRed, TTMLColor: astisub.ColorRed}, s.Items[0].InlineStyle)
	assert.Equal(t, []astisub.Line{{Items: []astisub.LineItem{{Style: s.Styles["style_1"], InlineStyle: &astisub.StyleAttributes{STLColor: astisub.ColorBlack, TTMLColor: astisub.ColorBlack}, Text: "(deep rumbling)"}}}}, s.Items[0].Lines)
	assert.Equal(t, []astisub.Line{{Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Text: "MAN:"}}}, {Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Text: "How did we "}, {InlineStyle: &astisub.StyleAttributes{STLColor: astisub.ColorGreen, TTMLColor: astisub.ColorGreen}, Style: s.Styles["style_1"], Text: "end up"}, {InlineStyle: &astisub.StyleAttributes{}, Text: " here?"}}}}, s.Items[1].Lines)
	assert.Equal(t, []astisub.Line{{Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Style: s.Styles["style_1"], Text: "This place is horrible."}}}}, s.Items[2].Lines)
	assert.Equal(t, []astisub.Line{{Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Style: s.Styles["style_1"], Text: "Smells like balls."}}}}, s.Items[3].Lines)
	assert.Equal(t, []astisub.Line{{Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Style: s.Styles["style_2"], Text: "We don't belong"}}}, {Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Style: s.Styles["style_1"], Text: "in this shithole."}}}}, s.Items[4].Lines)
	assert.Equal(t, []astisub.Line{{Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Style: s.Styles["style_2"], Text: "(computer playing"}}}, {Items: []astisub.LineItem{{InlineStyle: &astisub.StyleAttributes{}, Style: s.Styles["style_1"], Text: "electronic melody)"}}}}, s.Items[5].Lines)

	// No subtitles to write
	w := &bytes.Buffer{}
	err = astisub.Subtitles{}.WriteToTTML(w)
	assert.EqualError(t, err, astisub.ErrNoSubtitlesToWrite.Error())

	// Write
	c, err := ioutil.ReadFile("./testdata/example-out.ttml")
	assert.NoError(t, err)
	err = s.WriteToTTML(w)
	assert.NoError(t, err)
	assert.Equal(t, string(c), w.String())
}

func TestTTMLBreakLines(t *testing.T) {
	// Open
	s, err := astisub.OpenFile("./testdata/example-in-breaklines.ttml")
	assert.NoError(t, err)

	// Write
	w := &bytes.Buffer{}
	err = s.WriteToTTML(w)
	assert.NoError(t, err)

	c, err := ioutil.ReadFile("./testdata/example-out-breaklines.ttml")
	assert.NoError(t, err)

	assert.Equal(t, strings.TrimSpace(string(c)), strings.TrimSpace(w.String()))
}

func TestWriteToTTMLWithIndentOption(t *testing.T) {
	// Open
	s, err := astisub.OpenFile("./testdata/example-in.ttml")
	assert.NoError(t, err)

	// Write
	w := &bytes.Buffer{}

	err = s.WriteToTTML(w, astisub.WriteToTTMLWithIndentOption(""))
	assert.NoError(t, err)

	c, err := ioutil.ReadFile("./testdata/example-out-no-indent.ttml")
	assert.NoError(t, err)

	assert.Equal(t, strings.TrimSpace(string(c)), strings.TrimSpace(w.String()))
}

func TestTTMLMergeStyleAttributes(t *testing.T) {
	// Open
	s, err := astisub.OpenFile("./testdata/example-in-merging-style.ttml")
	assert.NoError(t, err)
	// Styles
	assert.Equal(t, 4, len(s.Items))
	assert.Equal(t, s.Items[0].Region.ID, "region_0")
	assert.Equal(t, s.Items[0].Style.ID, "style_1")
	assert.Equal(t, s.Items[0].InlineStyle.TTMLColor, astisub.ColorRed)
	assert.Equal(t, s.Items[1].Region.ID, "region_1")
	assert.Equal(t, s.Items[1].Style.ID, "style_0")
	assert.Equal(t, s.Items[1].Lines[0].Items[0].Style.ID, "style_1")
	assert.Equal(t, s.Items[2].Region.ID, "region_2")
	assert.Equal(t, s.Items[2].Style.ID, "style_0")
	assert.Equal(t, s.Items[3].InlineStyle.TTMLColor, astisub.ColorBlue)
}

// ttmlMultiStyleDocument is a document exercising ordered multi-style
// references: a color style and a bold style are combined in both orders,
// including a conflicting color property and a chained style.
const ttmlMultiStyleDocument = `
<tt xmlns="http://www.w3.org/ns/ttml" xmlns:tts="http://www.w3.org/ns/ttml#styling" xml:lang="en">
    <head>
        <styling>
            <style xml:id="redText" tts:color="red" tts:fontFamily="sansSerif"/>
            <style xml:id="blueText" tts:color="blue"/>
            <style xml:id="boldText" tts:fontWeight="bold" tts:fontSize="200%"/>
            <style xml:id="boldChain" style="boldText" tts:fontStyle="italic"/>
        </styling>
        <layout>
            <region xml:id="bottom" style="redText boldText" tts:textAlign="center"/>
        </layout>
    </head>
    <body>
        <div>
            <p begin="00:00:01.000" end="00:00:02.000" style="redText boldText" region="bottom">
                <span>red then bold</span>
            </p>
            <p begin="00:00:02.000" end="00:00:03.000" style="boldText redText">
                <span>bold then red</span>
            </p>
            <p begin="00:00:03.000" end="00:00:04.000">
                <span style="redText blueText">conflict red first</span>
                <span style="blueText redText">conflict blue first</span>
            </p>
            <p begin="00:00:04.000" end="00:00:05.000" style="boldChain" tts:color="green">
                <span>chained inline</span>
            </p>
            <p begin="00:00:05.000" end="00:00:06.000" style="redText redText">
                <span>duplicate</span>
            </p>
            <p begin="00:00:06.000" end="00:00:07.000">
                <span>plain</span>
            </p>
        </div>
    </body>
</tt>`

func TestTTMLMultiStyleReferences(t *testing.T) {
	// Parse
	s, err := astisub.ReadFromTTML(strings.NewReader(ttmlMultiStyleDocument))
	assert.NoError(t, err)

	// Styles are parsed as standalone definitions
	assert.Equal(t, 4, len(s.Styles))
	assert.Equal(t, "boldText", s.Styles["boldChain"].Style.ID)

	// The region carries both references, in order
	assert.Equal(t, []string{"redText", "boldText"}, styleIDs(s.Regions["bottom"].Styles))
	regionAttrs, err := s.Regions["bottom"].EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorRed, regionAttrs.TTMLColor)
	assert.Equal(t, "bold", *regionAttrs.TTMLFontWeight)
	assert.Equal(t, "center", *regionAttrs.TTMLTextAlign)

	// Item 0: style="redText boldText" — red color and bold weight both apply,
	// and the primary Style pointer stays the first reference for compatibility.
	item0 := s.Items[0]
	assert.Equal(t, "redText", item0.Style.ID)
	assert.Equal(t, []string{"redText", "boldText"}, styleIDs(item0.Styles))
	attrs0, err := item0.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorRed, attrs0.TTMLColor)
	assert.Equal(t, "bold", *attrs0.TTMLFontWeight)
	assert.Equal(t, "200%", *attrs0.TTMLFontSize)
	assert.Equal(t, "sansSerif", *attrs0.TTMLFontFamily)

	// Item 1: reverse order style="boldText redText" — disjoint properties still
	// resolve the same way; the first reference is the primary pointer.
	item1 := s.Items[1]
	assert.Equal(t, "boldText", item1.Style.ID)
	assert.Equal(t, []string{"boldText", "redText"}, styleIDs(item1.Styles))
	attrs1, err := item1.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorRed, attrs1.TTMLColor)
	assert.Equal(t, "bold", *attrs1.TTMLFontWeight)

	// Item 2: conflicting color on spans — the first reference wins on a shared
	// property (TTML evaluates references in the specified order).
	spans := s.Items[2].Lines[0].Items
	assert.Equal(t, []string{"redText", "blueText"}, styleIDs(spans[0].Styles))
	span0Attrs, err := spans[0].EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorRed, span0Attrs.TTMLColor)
	assert.Equal(t, []string{"blueText", "redText"}, styleIDs(spans[1].Styles))
	span1Attrs, err := spans[1].EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorBlue, span1Attrs.TTMLColor)

	// Item 3: chained style (boldChain -> boldText) plus an inline color.
	// The chain contributes bold weight/italic style; the inline color wins.
	item3 := s.Items[3]
	assert.Equal(t, "boldChain", item3.Style.ID)
	attrs3, err := item3.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorGreen, attrs3.TTMLColor)
	assert.Equal(t, "bold", *attrs3.TTMLFontWeight)
	assert.Equal(t, "italic", *attrs3.TTMLFontStyle)

	// Item 4: a duplicated reference resolves deterministically to one color.
	item4 := s.Items[4]
	assert.Equal(t, []string{"redText", "redText"}, styleIDs(item4.Styles))
	attrs4, err := item4.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorRed, attrs4.TTMLColor)

	// Item 5: no style at all stays supported and resolves to empty attributes.
	item5 := s.Items[5]
	assert.Nil(t, item5.Style)
	assert.Nil(t, item5.Styles)
	attrs5, err := item5.EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Nil(t, attrs5.TTMLColor)
	assert.Nil(t, attrs5.TTMLFontWeight)
}

func TestTTMLMultiStyleReferencesWriteBack(t *testing.T) {
	s, err := astisub.ReadFromTTML(strings.NewReader(ttmlMultiStyleDocument))
	assert.NoError(t, err)

	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToTTML(w))
	out := w.String()

	// Reference order and explicit overrides survive a read/write round-trip.
	assert.Contains(t, out, `region xml:id="bottom" style="redText boldText"`)
	assert.Contains(t, out, `style="redText boldText"`)
	assert.Contains(t, out, `style="boldText redText"`)
	assert.Contains(t, out, `style="redText blueText"`)
	assert.Contains(t, out, `style="blueText redText"`)
	assert.Contains(t, out, `style="redText redText"`)
	assert.Contains(t, out, `<style xml:id="boldChain" style="boldText"`)
	assert.Contains(t, out, `tts:color="#008000"`)

	// The re-read document resolves exactly like the original.
	reparsed, err := astisub.ReadFromTTML(strings.NewReader(out))
	assert.NoError(t, err)
	attrs, err := reparsed.Items[0].EffectiveStyleAttributes()
	assert.NoError(t, err)
	assert.Equal(t, astisub.ColorRed, attrs.TTMLColor)
	assert.Equal(t, "bold", *attrs.TTMLFontWeight)
}

func TestTTMLMultiStyleMissingID(t *testing.T) {
	doc := `
<tt xmlns="http://www.w3.org/ns/ttml" xmlns:tts="http://www.w3.org/ns/ttml#styling" xml:lang="en">
    <head>
        <styling>
            <style xml:id="redText" tts:color="red"/>
        </styling>
    </head>
    <body>
        <div>
            <p begin="00:00:01.000" end="00:00:02.000" style="redText ghost">
                <span>missing</span>
            </p>
        </div>
    </body>
</tt>`
	_, err := astisub.ReadFromTTML(strings.NewReader(doc))
	assert.EqualError(t, err, "astisub: Style ghost requested by subtitle between 1s and 2s doesn't exist")
}

func TestTTMLMultiStyleMissingIDOnStyle(t *testing.T) {
	doc := `
<tt xmlns="http://www.w3.org/ns/ttml" xmlns:tts="http://www.w3.org/ns/ttml#styling" xml:lang="en">
    <head>
        <styling>
            <style xml:id="redText" style="ghost" tts:color="red"/>
        </styling>
    </head>
    <body><div><p begin="00:00:01.000" end="00:00:02.000">x</p></div></body>
</tt>`
	_, err := astisub.ReadFromTTML(strings.NewReader(doc))
	assert.EqualError(t, err, "astisub: Style ghost requested by style redText doesn't exist")
}

func TestTTMLMultiStyleCyclicReference(t *testing.T) {
	// A -> B -> A is a loop and must be reported instead of recursing forever.
	doc := `
<tt xmlns="http://www.w3.org/ns/ttml" xmlns:tts="http://www.w3.org/ns/ttml#styling" xml:lang="en">
    <head>
        <styling>
            <style xml:id="a" style="b" tts:color="red"/>
            <style xml:id="b" style="a" tts:color="blue"/>
        </styling>
    </head>
    <body><div><p begin="00:00:01.000" end="00:00:02.000">x</p></div></body>
</tt>`
	_, err := astisub.ReadFromTTML(strings.NewReader(doc))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "astisub: cyclic style reference detected at style")
}

func TestTTMLMultiStyleSelfReference(t *testing.T) {
	doc := `
<tt xmlns="http://www.w3.org/ns/ttml" xmlns:tts="http://www.w3.org/ns/ttml#styling" xml:lang="en">
    <head>
        <styling>
            <style xml:id="a" style="a" tts:color="red"/>
        </styling>
    </head>
    <body><div><p begin="00:00:01.000" end="00:00:02.000">x</p></div></body>
</tt>`
	_, err := astisub.ReadFromTTML(strings.NewReader(doc))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "astisub: cyclic style reference detected at style")
}

// styleIDs returns the ordered IDs of a list of styles, for assertions on
// reference order.
func styleIDs(styles []*astisub.Style) []string {
	var ids []string
	for _, s := range styles {
		ids = append(ids, s.ID)
	}
	return ids
}
