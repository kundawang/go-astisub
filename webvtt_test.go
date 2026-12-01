package astisub_test

import (
	"bytes"
	"io/ioutil"
	"strings"
	"testing"
	"time"

	"github.com/asticode/go-astikit"
	"github.com/asticode/go-astisub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWebVTT(t *testing.T) {
	// Open
	s, err := astisub.OpenFile("./testdata/example-in.vtt")
	assert.NoError(t, err)
	assertSubtitleItems(t, s)
	// Comments
	assert.Equal(t, []string{"this a nice example", "of a VTT"}, s.Items[0].Comments)
	assert.Equal(t, []string{"This a comment inside the VTT", "and this is the second line"}, s.Items[1].Comments)
	// Regions
	assert.Equal(t, 2, len(s.Regions))
	assert.Equal(t, astisub.Region{ID: "fred", InlineStyle: &astisub.StyleAttributes{WebVTTLines: 3, WebVTTRegionAnchor: "0%,100%", WebVTTScroll: "up", WebVTTViewportAnchor: "10%,90%", WebVTTWidth: "40%"}}, *s.Regions["fred"])
	assert.Equal(t, astisub.Region{ID: "bill", InlineStyle: &astisub.StyleAttributes{WebVTTLines: 3, WebVTTRegionAnchor: "100%,100%", WebVTTScroll: "up", WebVTTViewportAnchor: "90%,90%", WebVTTWidth: "40%"}}, *s.Regions["bill"])
	assert.Equal(t, s.Regions["bill"], s.Items[0].Region)
	assert.Equal(t, s.Regions["fred"], s.Items[1].Region)
	// Styles
	expected := astisub.StyleAttributes{
		WebVTTAlign:    "left",
		WebVTTPosition: &astisub.WebVTTPosition{XPosition: "10%", Alignment: "line-left"},
		WebVTTSize:     "35%",
	}
	// propagateWebVTTAttributes() sets these based on WebVTT attributes
	expected.TTMLTextAlign = astikit.StrPtr("left") // From WebVTTAlign since "start" is not a valid position alignment
	expected.TTMLOrigin = astikit.StrPtr("10% 80%") // From position: 10% X, 80% Y (default when no line specified)
	expected.TTMLExtent = astikit.StrPtr("35% 10%") // From size: 35% width, 10% height (default when no line specified)
	assert.Equal(t, expected, *s.Items[1].InlineStyle)

	// No subtitles to write
	w := &bytes.Buffer{}
	err = astisub.Subtitles{}.WriteToWebVTT(w)
	assert.EqualError(t, err, astisub.ErrNoSubtitlesToWrite.Error())

	// Write
	c, err := ioutil.ReadFile("./testdata/example-out.vtt")
	assert.NoError(t, err)
	err = s.WriteToWebVTT(w)
	assert.NoError(t, err)
	assert.Equal(t, string(c), w.String())
}

func TestBroken1WebVTT(t *testing.T) {
	// Open bad, broken WebVTT file
	_, err := astisub.OpenFile("./testdata/broken-1-in.vtt")
	assert.Nil(t, err)
}

func TestNonUTF8WebVTT(t *testing.T) {
	_, err := astisub.OpenFile("./testdata/example-in-non-utf8.vtt")
	assert.Error(t, err)
}

func TestWebVTTWithVoiceName(t *testing.T) {
	testData := `WEBVTT

	NOTE this a example with voicename

	1
	00:02:34.000 --> 00:02:35.000
	<v.first.local Roger Bingham>I'm the fist speaker

	2
	00:02:34.000 --> 00:02:35.000
	<v Bingham>I'm the second speaker

	3
	00:00:04.000 --> 00:00:08.000
	<v Lee>What are you doing here?</v>

	4
	00:00:04.000 --> 00:00:08.000
	<v Bob>Incorrect tag?</vi>`

	s, err := astisub.ReadFromWebVTT(strings.NewReader(testData))
	assert.NoError(t, err)

	assert.Len(t, s.Items, 4)
	assert.Equal(t, "Roger Bingham", s.Items[0].Lines[0].VoiceName)
	assert.Equal(t, "Bingham", s.Items[1].Lines[0].VoiceName)
	assert.Equal(t, "Lee", s.Items[2].Lines[0].VoiceName)
	assert.Equal(t, "Bob", s.Items[3].Lines[0].VoiceName)

	b := &bytes.Buffer{}
	err = s.WriteToWebVTT(b)
	assert.NoError(t, err)
	assert.Equal(t, `WEBVTT

NOTE this a example with voicename

1
00:02:34.000 --> 00:02:35.000
<v Roger Bingham>I'm the fist speaker

2
00:02:34.000 --> 00:02:35.000
<v Bingham>I'm the second speaker

3
00:00:04.000 --> 00:00:08.000
<v Lee>What are you doing here?

4
00:00:04.000 --> 00:00:08.000
<v Bob>Incorrect tag?
`, b.String())
}

func TestWebVTTWithTimestampMap(t *testing.T) {
	testData := `WEBVTT
	X-TIMESTAMP-MAP=MPEGTS:180000, LOCAL:00:00:00.000

	00:00.933 --> 00:02.366
	♪ ♪

	00:02.400 --> 00:03.633
	Evening.`

	s, err := astisub.ReadFromWebVTT(strings.NewReader(testData))
	assert.NoError(t, err)

	assert.Len(t, s.Items, 2)

	assert.Equal(t, s.Items[0].StartAt.Milliseconds(), int64(933))
	assert.Equal(t, s.Items[0].EndAt.Milliseconds(), int64(2366))
	assert.Equal(t, s.Items[1].StartAt.Milliseconds(), int64(2400))
	assert.Equal(t, s.Items[1].EndAt.Milliseconds(), int64(3633))
	assert.Equal(t, s.Metadata.WebVTTTimestampMap.Offset(), time.Duration(time.Second*2))

	b := &bytes.Buffer{}
	err = s.WriteToWebVTT(b)
	assert.NoError(t, err)
	assert.Equal(t, `WEBVTT
X-TIMESTAMP-MAP=LOCAL:00:00:00.000,MPEGTS:180000

1
00:00:00.933 --> 00:00:02.366
♪ ♪

2
00:00:02.400 --> 00:00:03.633
Evening.
`, b.String())
}

func TestWebVTTTags(t *testing.T) {
	testData := `WEBVTT

	00:01:00.000 --> 00:02:00.000
	<u><i>Italic with underline text</i></u> some extra

	00:02:00.000 --> 00:03:00.000
	<lang en>English here</lang> <c.yellow.bg_blue>Yellow text on blue background</c>

	00:03:00.000 --> 00:04:00.000
	<v Joe><c.red><i>Joe's words are red in italic</i></c>

	00:04:00.000 --> 00:05:00.000
	<customed_tag.class1.class2>Text here</customed_tag>

	00:05:00.000 --> 00:06:00.000
	<v Joe>Joe says something</v> <v Bob>Bob says something</v>

	00:06:00.000 --> 00:07:00.000
	Text with a <00:06:30.000>timestamp in the middle

	00:08:00.000 --> 00:09:00.000
	<i>Test with multi line italics
	Terminated on the next line</i>
	
	00:09:00.000 --> 00:10:00.000
	<i>Unterminated styles
	
	00:10:00.000 --> 00:11:00.000
	Do no fall to the next item
	
	00:12:00.000 --> 00:13:00.000
	<i>x</i>^3 * <i>x</i> = 100`

	s, err := astisub.ReadFromWebVTT(strings.NewReader(testData))
	require.NoError(t, err)

	require.Len(t, s.Items, 10)

	b := &bytes.Buffer{}
	err = s.WriteToWebVTT(b)
	require.NoError(t, err)
	require.Equal(t, `WEBVTT

1
00:01:00.000 --> 00:02:00.000
<u><i>Italic with underline text</i></u> some extra

2
00:02:00.000 --> 00:03:00.000
<lang en>English here</lang> <c.yellow.bg_blue>Yellow text on blue background</c>

3
00:03:00.000 --> 00:04:00.000
<v Joe><c.red><i>Joe's words are red in italic</i></c>

4
00:04:00.000 --> 00:05:00.000
<customed_tag.class1.class2>Text here</customed_tag>

5
00:05:00.000 --> 00:06:00.000
<v Joe>Joe says something Bob says something

6
00:06:00.000 --> 00:07:00.000
Text with a <00:06:30.000>timestamp in the middle

7
00:08:00.000 --> 00:09:00.000
<i>Test with multi line italics</i>
<i>Terminated on the next line</i>

8
00:09:00.000 --> 00:10:00.000
<i>Unterminated styles</i>

9
00:10:00.000 --> 00:11:00.000
Do no fall to the next item

10
00:12:00.000 --> 00:13:00.000
<i>x</i>^3 * <i>x</i> = 100
`, b.String())
}

func TestWebVTTAdjacentSegmentStylesRoundTrip(t *testing.T) {
	// Fixed sample: two adjacent colored segments and colored segments sharing
	// a bold outer tag. The classes of each segment must survive the
	// write/read cycle instead of being merged into a single segment.
	testData := `WEBVTT

00:01:00.000 --> 00:02:00.000
<c.red>Red</c><c.blue>Blue</c>

00:02:00.000 --> 00:03:00.000
<b><c.red>Red bold</c></b> plain <b><c.blue>Blue bold</c></b>
`
	s, err := astisub.ReadFromWebVTT(strings.NewReader(testData))
	require.NoError(t, err)
	require.Len(t, s.Items, 2)

	// Check the parsed tag stacks before writing
	firstLine := s.Items[0].Lines[0]
	require.Len(t, firstLine.Items, 2)
	assert.Equal(t, "Red", firstLine.Items[0].Text)
	require.NotNil(t, firstLine.Items[0].InlineStyle)
	assert.Equal(t, []string{"red"}, firstLine.Items[0].InlineStyle.WebVTTTags[0].Classes)
	assert.Equal(t, "Blue", firstLine.Items[1].Text)
	require.NotNil(t, firstLine.Items[1].InlineStyle)
	assert.Equal(t, []string{"blue"}, firstLine.Items[1].InlineStyle.WebVTTTags[0].Classes)

	secondLine := s.Items[1].Lines[0]
	require.Len(t, secondLine.Items, 3)
	require.NotNil(t, secondLine.Items[0].InlineStyle)
	require.Len(t, secondLine.Items[0].InlineStyle.WebVTTTags, 2)
	assert.Equal(t, "b", secondLine.Items[0].InlineStyle.WebVTTTags[0].Name)
	assert.Equal(t, "c", secondLine.Items[0].InlineStyle.WebVTTTags[1].Name)
	assert.Equal(t, []string{"red"}, secondLine.Items[0].InlineStyle.WebVTTTags[1].Classes)
	require.NotNil(t, secondLine.Items[2].InlineStyle)
	assert.Equal(t, []string{"blue"}, secondLine.Items[2].InlineStyle.WebVTTTags[1].Classes)

	// Write and check the exact serialization: red and blue segments are
	// distinct, and the bold outer tag stays open around both bold segments.
	b := &bytes.Buffer{}
	require.NoError(t, s.WriteToWebVTT(b))
	assert.Equal(t, `WEBVTT

1
00:01:00.000 --> 00:02:00.000
<c.red>Red</c><c.blue>Blue</c>

2
00:02:00.000 --> 00:03:00.000
<b><c.red>Red bold</c></b> plain <b><c.blue>Blue bold</c></b>
`, b.String())

	// Read the output back and verify every text keeps its class names
	r, err := astisub.ReadFromWebVTT(bytes.NewReader(b.Bytes()))
	require.NoError(t, err)
	require.Len(t, r.Items, 2)

	type expectedItem struct {
		text    string
		tagName string
		classes []string
	}
	expected := [][]expectedItem{
		{
			{text: "Red", tagName: "c", classes: []string{"red"}},
			{text: "Blue", tagName: "c", classes: []string{"blue"}},
		},
		{
			{text: "Red bold", tagName: "c", classes: []string{"red"}},
			{text: " plain "},
			{text: "Blue bold", tagName: "c", classes: []string{"blue"}},
		},
	}
	for i, want := range expected {
		got := r.Items[i].Lines[0].Items
		require.Len(t, got, len(want), "item %d", i+1)
		for j, w := range want {
			assert.Equal(t, w.text, got[j].Text, "item %d segment %d", i+1, j)
			if w.tagName == "" {
				assert.True(t, got[j].InlineStyle == nil || len(got[j].InlineStyle.WebVTTTags) == 0)
				continue
			}
			require.NotNil(t, got[j].InlineStyle, "item %d segment %d", i+1, j)
			var colorTag *astisub.WebVTTTag
			for k := range got[j].InlineStyle.WebVTTTags {
				if got[j].InlineStyle.WebVTTTags[k].Name == w.tagName {
					tag := got[j].InlineStyle.WebVTTTags[k]
					colorTag = &tag
				}
			}
			require.NotNil(t, colorTag, "item %d segment %d missing %s tag", i+1, j, w.tagName)
			assert.Equal(t, w.classes, colorTag.Classes, "item %d segment %d", i+1, j)
		}
	}

	// The shared bold outer tag must be present on both bold segments
	for _, j := range []int{0, 2} {
		require.NotNil(t, r.Items[1].Lines[0].Items[j].InlineStyle)
		tags := r.Items[1].Lines[0].Items[j].InlineStyle.WebVTTTags
		require.NotEmpty(t, tags)
		assert.Equal(t, "b", tags[0].Name)
	}
}

func TestWebVTTParseDuration(t *testing.T) {
	testData := `WEBVTT
	1
	00:00:01.876-->00:0:03.390
	Duration without enclosing space

	2
	00:00:03.391-->00:00:06.567	align:middle
	Duration with tab spaced styles`

	s, err := astisub.ReadFromWebVTT(strings.NewReader(testData))
	require.NoError(t, err)

	require.Len(t, s.Items, 2)
	assert.Equal(t, 1*time.Second+876*time.Millisecond, s.Items[0].StartAt)
	assert.Equal(t, 3*time.Second+390*time.Millisecond, s.Items[0].EndAt)
	assert.Equal(t, "Duration without enclosing space", s.Items[0].Lines[0].String())
	assert.Equal(t, 3*time.Second+391*time.Millisecond, s.Items[1].StartAt)
	assert.Equal(t, 6*time.Second+567*time.Millisecond, s.Items[1].EndAt)
	assert.Equal(t, "Duration with tab spaced styles", s.Items[1].Lines[0].String())
	assert.NotNil(t, s.Items[1].InlineStyle)
	assert.Equal(t, s.Items[1].InlineStyle.WebVTTAlign, "middle")
}

func TestWebVTTMissingEndTimeBoundary(t *testing.T) {
	testData := `WEBVTT

1
00:00:01.000 -->
Some subtitle text`

	_, err := astisub.ReadFromWebVTT(strings.NewReader(testData))
	require.Error(t, err)
	require.Contains(t, err.Error(), "missing webvtt end time boundary")
}

func TestWebVTTColorToTTML(t *testing.T) {
	testData := `WEBVTT

1
00:00:01.000 --> 00:00:03.000
<c.red>Red text</c> and <c.blue.bg_yellow>blue text on yellow background</c>

2
00:00:04.000 --> 00:00:06.000
<c.green>Green text</c> with <c.bg_cyan>text on cyan background</c>

3
00:00:07.000 --> 00:00:09.000
Normal text with <c.magenta>magenta</c> and <c.orange>unknown color</c>`

	s, err := astisub.ReadFromWebVTT(strings.NewReader(testData))
	require.NoError(t, err)
	require.Len(t, s.Items, 3)

	// Test item 1: Red text and blue text on yellow background
	item1 := s.Items[0]
	require.Len(t, item1.Lines, 1)
	require.Len(t, item1.Lines[0].Items, 3) // "Red text", " and ", "blue text on yellow background"

	// Check red text
	redItem := item1.Lines[0].Items[0]
	assert.Equal(t, "Red text", redItem.Text)
	require.NotNil(t, redItem.InlineStyle)
	require.NotNil(t, redItem.InlineStyle.TTMLColor)
	assert.Equal(t, astisub.ColorRed, redItem.InlineStyle.TTMLColor)
	assert.Nil(t, redItem.InlineStyle.TTMLBackgroundColor)

	// Check blue text on yellow background
	blueYellowItem := item1.Lines[0].Items[2]
	assert.Equal(t, "blue text on yellow background", blueYellowItem.Text)
	require.NotNil(t, blueYellowItem.InlineStyle)
	require.NotNil(t, blueYellowItem.InlineStyle.TTMLColor)
	require.NotNil(t, blueYellowItem.InlineStyle.TTMLBackgroundColor)
	assert.Equal(t, astisub.ColorBlue, blueYellowItem.InlineStyle.TTMLColor)
	assert.Equal(t, astisub.ColorYellow, blueYellowItem.InlineStyle.TTMLBackgroundColor)

	// Test item 2: Green text and background color only
	item2 := s.Items[1]
	require.Len(t, item2.Lines, 1)
	require.Len(t, item2.Lines[0].Items, 3) // "Green text", " with ", "text on cyan background"

	// Check green text
	greenItem := item2.Lines[0].Items[0]
	assert.Equal(t, "Green text", greenItem.Text)
	require.NotNil(t, greenItem.InlineStyle)
	require.NotNil(t, greenItem.InlineStyle.TTMLColor)
	assert.Equal(t, astisub.ColorGreen, greenItem.InlineStyle.TTMLColor)
	assert.Nil(t, greenItem.InlineStyle.TTMLBackgroundColor)

	// Check text with cyan background only
	cyanBgItem := item2.Lines[0].Items[2]
	assert.Equal(t, "text on cyan background", cyanBgItem.Text)
	require.NotNil(t, cyanBgItem.InlineStyle)
	assert.Nil(t, cyanBgItem.InlineStyle.TTMLColor) // No foreground color specified
	require.NotNil(t, cyanBgItem.InlineStyle.TTMLBackgroundColor)
	assert.Equal(t, astisub.ColorCyan, cyanBgItem.InlineStyle.TTMLBackgroundColor)

	// Test item 3: Known and unknown colors
	item3 := s.Items[2]
	require.Len(t, item3.Lines, 1)
	require.Len(t, item3.Lines[0].Items, 4) // "Normal text with ", "magenta", " and ", "unknown color"

	// Check magenta text (known color)
	magentaItem := item3.Lines[0].Items[1]
	assert.Equal(t, "magenta", magentaItem.Text)
	require.NotNil(t, magentaItem.InlineStyle)
	require.NotNil(t, magentaItem.InlineStyle.TTMLColor)
	assert.Equal(t, astisub.ColorMagenta, magentaItem.InlineStyle.TTMLColor)

	// Check unknown color (should not set TTMLColor because "orange" is not in webVTTColorMap)
	unknownColorItem := item3.Lines[0].Items[3]
	assert.Equal(t, "unknown color", unknownColorItem.Text)
	require.NotNil(t, unknownColorItem.InlineStyle)
	assert.Nil(t, unknownColorItem.InlineStyle.TTMLColor) // Unknown color should not be converted
	assert.Nil(t, unknownColorItem.InlineStyle.TTMLBackgroundColor)
}
