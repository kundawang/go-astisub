package astisub_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/asticode/go-astisub"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSSADrawingSample checks the fixed ASS sample: a rectangle made of moves
// and lines, a curve, and the text that follows the drawing once \p0 restores
// it. It verifies the nodes, the scale and the write-back.
func TestSSADrawingSample(t *testing.T) {
	s, err := astisub.OpenFile("./testdata/example-in-drawing.ssa")
	require.NoError(t, err)
	require.Len(t, s.Items, 2)

	// First event: the drawing and the text after \p0
	item := s.Items[0]
	assert.Equal(t, time.Second, item.StartAt)
	assert.Equal(t, 5*time.Second, item.EndAt)
	require.Len(t, item.Lines, 1)

	drawing := item.SSADrawing()
	require.NotNil(t, drawing)
	assert.Equal(t, 1, drawing.Scale)
	assert.Equal(t, float64(1), drawing.ScaleFactor())
	assert.True(t, drawing.Closed)
	require.Len(t, drawing.Segments, 6)

	// The rectangle: a move and three lines
	assert.Equal(t, astisub.SSADrawingSegment{
		Command: astisub.SSADrawingCommandMove,
		Points:  []astisub.SSADrawingPoint{{X: 0, Y: 0}},
	}, drawing.Segments[0])
	assert.Equal(t, astisub.SSADrawingSegment{
		Command: astisub.SSADrawingCommandLine,
		Points:  []astisub.SSADrawingPoint{{X: 200, Y: 0}},
	}, drawing.Segments[1])
	assert.Equal(t, astisub.SSADrawingSegment{
		Command: astisub.SSADrawingCommandLine,
		Points:  []astisub.SSADrawingPoint{{X: 200, Y: 100}},
	}, drawing.Segments[2])
	assert.Equal(t, astisub.SSADrawingSegment{
		Command: astisub.SSADrawingCommandLine,
		Points:  []astisub.SSADrawingPoint{{X: 0, Y: 100}},
	}, drawing.Segments[3])

	// A second contour starting with a move, then its cubic Bézier curve
	assert.Equal(t, astisub.SSADrawingSegment{
		Command: astisub.SSADrawingCommandMove,
		Points:  []astisub.SSADrawingPoint{{X: 0, Y: 50}},
	}, drawing.Segments[4])
	assert.Equal(t, astisub.SSADrawingSegment{
		Command: astisub.SSADrawingCommandCubicBezier,
		Points: []astisub.SSADrawingPoint{
			{X: 50, Y: 0},
			{X: 150, Y: 0},
			{X: 200, Y: 50},
		},
	}, drawing.Segments[5])

	// The text before the drawing, the drawing, and the text after \p0 keep
	// their order, along with the tags attached to each
	require.Len(t, item.Lines[0].Items, 3)
	assert.Equal(t, "Hello ", item.Lines[0].Items[0].Text)
	assert.Nil(t, item.Lines[0].Items[0].InlineStyle)
	assert.Nil(t, item.Lines[0].Items[0].Drawing)
	assert.Equal(t, &astisub.StyleAttributes{SSAEffect: `{\an7\p1}`}, item.Lines[0].Items[1].InlineStyle)
	assert.Equal(t, "", item.Lines[0].Items[1].Text)
	assert.Same(t, drawing, item.Lines[0].Items[1].Drawing)
	assert.Equal(t, &astisub.StyleAttributes{SSAEffect: `{\p0\i1}`}, item.Lines[0].Items[2].InlineStyle)
	assert.Equal(t, "After the drawing", item.Lines[0].Items[2].Text)
	assert.Nil(t, item.Lines[0].Items[2].Drawing)

	// The drawing is not dialogue text
	assert.Equal(t, "Hello After the drawing", item.String())

	// Second event: scale 2, still open at the end of the event
	item = s.Items[1]
	drawing = item.SSADrawing()
	require.NotNil(t, drawing)
	assert.Equal(t, 2, drawing.Scale)
	assert.Equal(t, float64(2), drawing.ScaleFactor())
	assert.False(t, drawing.Closed)
	assert.Equal(t, astisub.SSADrawingPoint{X: 200, Y: 100}, drawing.EffectivePoint(drawing.Segments[2].Points[0]))
}

// TestSSADrawingWriteBack checks that an unmodified sample round-trips
// verbatim, and that edited coordinates and scale are written back while the
// surrounding tags and text stay in order.
func TestSSADrawingWriteBack(t *testing.T) {
	// Unmodified round trip
	s, err := astisub.OpenFile("./testdata/example-in-drawing.ssa")
	require.NoError(t, err)
	w := &bytes.Buffer{}
	require.NoError(t, s.WriteToSSA(w))
	assert.Contains(t, w.String(),
		`Dialogue: 0,00:00:01.00,00:00:05.00,Default,,0,0,0,,Hello {\an7\p1}m 0 0 l 200 0 l 200 100 l 0 100 m 0 50 b 50 0 150 0 200 50{\p0\i1}After the drawing`)
	assert.Contains(t, w.String(),
		`Dialogue: 0,00:00:06.00,00:00:09.00,Default,,0,0,0,,{\p2}m 0 0 l 400 0 l 400 200 l 0 200`)

	// Edit the coordinates of the rectangle and write back
	s, err = astisub.OpenFile("./testdata/example-in-drawing.ssa")
	require.NoError(t, err)
	drawing := s.Items[0].SSADrawing()
	require.NotNil(t, drawing)
	drawing.Segments[1].Points[0] = astisub.SSADrawingPoint{X: 320, Y: 10}
	drawing.Segments[5].Points[2] = astisub.SSADrawingPoint{X: 300, Y: 75}

	w = &bytes.Buffer{}
	require.NoError(t, s.WriteToSSA(w))
	assert.Contains(t, w.String(),
		`Hello {\an7\p1}m 0 0 l 320 10 l 200 100 l 0 100 m 0 50 b 50 0 150 0 300 75{\p0\i1}After the drawing`)

	// The rewritten drawing reads back into the edited nodes
	reread, err := astisub.ReadFromSSA(bytes.NewReader(w.Bytes()))
	require.NoError(t, err)
	drawing = reread.Items[0].SSADrawing()
	require.NotNil(t, drawing)
	assert.Equal(t, astisub.SSADrawingPoint{X: 320, Y: 10}, drawing.Segments[1].Points[0])
	assert.Equal(t, astisub.SSADrawingPoint{X: 300, Y: 75}, drawing.Segments[5].Points[2])
	assert.Equal(t, "Hello After the drawing", reread.Items[0].String())

	// Edit the scale, then append a line: the block is rewritten with the new
	// scale and the drawing uses it
	s, err = astisub.OpenFile("./testdata/example-in-drawing.ssa")
	require.NoError(t, err)
	drawing = s.Items[0].SSADrawing()
	drawing.Scale = 3
	drawing.Segments = append(drawing.Segments, astisub.NewSSADrawingLine(400, 400))
	w = &bytes.Buffer{}
	require.NoError(t, s.WriteToSSA(w))
	assert.Contains(t, w.String(),
		`Hello {\an7\p3}m 0 0 l 200 0 l 200 100 l 0 100 m 0 50 b 50 0 150 0 200 50 l 400 400{\p0\i1}After the drawing`)
}

// TestSSADrawingInvalidIsAnError checks that a broken path fails the read
// instead of being kept as dialogue text: invalid commands, missing or
// non-finite coordinates, abnormal scales and unclosed fragments.
func TestSSADrawingInvalidIsAnError(t *testing.T) {
	read := func(text string) (*astisub.Subtitles, error) {
		return astisub.ReadFromSSA(bytes.NewReader([]byte("[Events]\n" +
			"Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n" +
			"Dialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,," + text + "\n")))
	}

	for _, text := range []string{
		`{\p1}m 0 0 n 10 10`,       // invalid command
		`{\p1}m 0 0 s 1 2 3 4 5 6`, // unsupported spline
		`{\p1}m 0`,                 // missing y coordinate
		`{\p1}m 10 10 l 20`,        // missing point
		`{\p1}m 0 0 b 1 2 3 4 5`,   // missing Bézier point
		`{\p1}m 0 l 10 10`,         // command interrupts the coordinates
		`{\p1}m 0 0 l 1 2 3`,       // extra coordinate
		`{\p1}m NaN 0`,             // non-finite coordinate
		`{\p1}m 0 Inf`,             // non-finite coordinate
		`{\p1}m 0 0 {`,             // unmatched brace
		`{\p-1}m 0 0`,              // abnormal scale
		`{\p1.5}m 0 0`,             // abnormal scale
		`{\p99}m 0 0`,              // abnormal scale
		`{\p2}`,                    // drawing mode enabled without commands
		`{\p2}m 0 0{\p2}`,          // second run without any command
		`{\p1}l 10 10`,             // no initial move
		`{\p1}Hello`,               // words where coordinates are expected
	} {
		_, err := read(text)
		assert.Error(t, err, "text %q", text)
	}

	// The matching valid form reads fine
	s, err := read(`{\p1}m 0 0 l 10 10`)
	require.NoError(t, err)
	require.NotNil(t, s.Items[0].SSADrawing())
}

// TestSSADrawingAcrossLines checks that drawing mode survives a line break, as
// renderers keep it until a \p0 restores normal text: the path is continuous
// across the line break, so a continuation may start with a line.
func TestSSADrawingAcrossLines(t *testing.T) {
	s, err := astisub.ReadFromSSA(bytes.NewReader([]byte(`[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,{\p1}m 0 0\Nl 100 100{\p0}text`)))
	require.NoError(t, err)
	require.Len(t, s.Items[0].Lines, 2)
	require.Len(t, s.Items[0].SSADrawings(), 1)

	// The drawing starts on the first line and continues on the second one
	drawing := s.Items[0].Lines[0].Items[0].Drawing
	require.NotNil(t, drawing)
	assert.Equal(t, []astisub.SSADrawingSegment{
		astisub.NewSSADrawingMove(0, 0),
		astisub.NewSSADrawingLine(100, 100),
	}, drawing.Segments)
	assert.True(t, drawing.Closed)

	second := s.Items[0].Lines[1].Items
	require.Len(t, second, 2)
	assert.Same(t, drawing, s.Items[0].Lines[0].Items[0].Drawing)
	assert.Equal(t, "text", second[1].Text)
}

// TestSSADrawingPlainTextUnaffected checks that events without a drawing tag
// are unchanged by the drawing support.
func TestSSADrawingPlainTextUnaffected(t *testing.T) {
	s, err := astisub.ReadFromSSA(bytes.NewReader([]byte(`[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,Hello {\i1}world{\i0}!`)))
	require.NoError(t, err)
	assert.Nil(t, s.Items[0].SSADrawing())
	assert.Empty(t, s.Items[0].SSADrawings())

	w := &bytes.Buffer{}
	require.NoError(t, s.WriteToSSA(w))
	assert.Contains(t, w.String(), `,Hello {\i1}world{\i0}!`)
}

// TestSSADrawingWriteInvalid checks that a drawing made invalid by an edit is
// refused at write time instead of producing a broken ASS file.
func TestSSADrawingWriteInvalid(t *testing.T) {
	s, err := astisub.ReadFromSSA(bytes.NewReader([]byte(`[Events]
Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text
Dialogue: 0,0:00:01.00,0:00:02.00,Default,,0,0,0,,{\p1}m 0 0 l 10 10`)))
	require.NoError(t, err)

	s.Items[0].SSADrawing().Segments = append(s.Items[0].SSADrawing().Segments, astisub.NewSSADrawingMove(0, 0))
	s.Items[0].SSADrawing().Segments[0].Command = astisub.SSADrawingCommandLine
	w := &bytes.Buffer{}
	assert.Error(t, s.WriteToSSA(w))
}
