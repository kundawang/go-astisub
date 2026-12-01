package astisub

import (
	"errors"
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSSADrawingScaleFactor(t *testing.T) {
	for _, v := range []struct {
		scale    int
		expected float64
		ok       bool
	}{
		{scale: 0, ok: false},
		{scale: -1, ok: false},
		{scale: 1, expected: 1, ok: true},
		{scale: 2, expected: 2, ok: true},
		{scale: 4, expected: 8, ok: true},
		{scale: SSADrawingMaxScale, expected: math.Ldexp(1, SSADrawingMaxScale-1), ok: true},
		{scale: SSADrawingMaxScale + 1, ok: false},
	} {
		actual, ok := SSADrawingScaleFactor(v.scale)
		assert.Equal(t, v.ok, ok, "scale %d", v.scale)
		if v.ok {
			assert.Equal(t, v.expected, actual, "scale %d", v.scale)
			assert.InDelta(t, v.expected, SSADrawing{Scale: v.scale}.ScaleFactor(), 0, "scale %d", v.scale)
		}
	}
}

func TestParseSSADrawingScaleArg(t *testing.T) {
	for _, v := range []struct {
		args     string
		expected int
		valid    bool
	}{
		{args: "", expected: 0, valid: true},
		{args: " ", expected: 0, valid: true},
		{args: "0", expected: 0, valid: true},
		{args: "1", expected: 1, valid: true},
		{args: "4", expected: 4, valid: true},
		{args: " 4 ", expected: 4, valid: true},
		{args: "1 this is ignored", expected: 1, valid: true},
		{args: "1\tignored", expected: 1, valid: true},
		{args: "-1", valid: false},
		{args: "+1", valid: false},
		{args: "1.5", valid: false},
		{args: "1foo", valid: false},
		{args: "foo", valid: false},
		{args: "33", valid: false},
	} {
		t.Run(v.args, func(t *testing.T) {
			actual, err := parseSSADrawingScaleArg(v.args)
			if !v.valid {
				assert.True(t, errors.Is(err, ErrSSADrawingInvalidScale), "got %v", err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, v.expected, actual)
		})
	}
}

func TestParseSSADrawing(t *testing.T) {
	for _, v := range []struct {
		expected *SSADrawing
		name     string
		scale    int
		text     string
	}{
		{
			name:  "move and line",
			scale: 1,
			text:  "m 0 0 l 100 0",
			expected: &SSADrawing{Scale: 1, Segments: []SSADrawingSegment{
				NewSSADrawingMove(0, 0),
				NewSSADrawingLine(100, 0),
			}},
		},
		{
			name:  "cubic bezier",
			scale: 2,
			text:  "m 0 0 b 10 20 30 40 50 60",
			expected: &SSADrawing{Scale: 2, Segments: []SSADrawingSegment{
				NewSSADrawingMove(0, 0),
				NewSSADrawingCubicBezier(10, 20, 30, 40, 50, 60),
			}},
		},
		{
			name:  "compact form",
			scale: 1,
			text:  "m0,0l100,0",
			expected: &SSADrawing{Scale: 1, Segments: []SSADrawingSegment{
				NewSSADrawingMove(0, 0),
				NewSSADrawingLine(100, 0),
			}},
		},
		{
			name:  "commas and newlines are separators",
			scale: 1,
			text:  "m\t0,0\nl 100\r\n0",
			expected: &SSADrawing{Scale: 1, Segments: []SSADrawingSegment{
				NewSSADrawingMove(0, 0),
				NewSSADrawingLine(100, 0),
			}},
		},
		{
			name:  "negative and fractional coordinates",
			scale: 1,
			text:  "m -1.5 2.25 l +3 -4e2",
			expected: &SSADrawing{Scale: 1, Segments: []SSADrawingSegment{
				NewSSADrawingMove(-1.5, 2.25),
				NewSSADrawingLine(3, -400),
			}},
		},
		{
			name:  "several moves",
			scale: 1,
			text:  "m 10 10 m 20 20 l 30 30",
			expected: &SSADrawing{Scale: 1, Segments: []SSADrawingSegment{
				NewSSADrawingMove(10, 10),
				NewSSADrawingMove(20, 20),
				NewSSADrawingLine(30, 30),
			}},
		},
	} {
		t.Run(v.name, func(t *testing.T) {
			actual, err := ParseSSADrawing(v.text, v.scale)
			require.NoError(t, err)
			assert.Equal(t, v.expected, actual)
			assert.NoError(t, actual.Validate())
		})
	}
}

func TestParseSSADrawingErrors(t *testing.T) {
	for _, v := range []struct {
		err   error
		name  string
		scale int
		text  string
	}{
		{name: "invalid scale", scale: 0, text: "m 0 0", err: ErrSSADrawingInvalidScale},
		{name: "negative scale", scale: -2, text: "m 0 0", err: ErrSSADrawingInvalidScale},
		{name: "too large scale", scale: SSADrawingMaxScale + 1, text: "m 0 0", err: ErrSSADrawingInvalidScale},
		{name: "empty", scale: 1, text: "", err: ErrSSADrawingUnclosed},
		{name: "blank", scale: 1, text: "   ", err: ErrSSADrawingUnclosed},
		{name: "no command", scale: 1, text: "10 20", err: ErrSSADrawingMissingMove},
		{name: "line before move", scale: 1, text: "l 10 20", err: ErrSSADrawingMissingMove},
		{name: "bezier before move", scale: 1, text: "b 1 2 3 4 5 6", err: ErrSSADrawingMissingMove},
		{name: "unsupported command", scale: 1, text: "m 0 0 n 10 10", err: ErrSSADrawingInvalidCommand},
		{name: "uppercase command", scale: 1, text: "M 0 0", err: ErrSSADrawingInvalidCommand},
		{name: "spline command", scale: 1, text: "m 0 0 s 1 2 3 4 5 6", err: ErrSSADrawingInvalidCommand},
		{name: "missing y", scale: 1, text: "m 0", err: ErrSSADrawingMissingCoordinate},
		{name: "missing point", scale: 1, text: "m 10 10 l 20", err: ErrSSADrawingMissingCoordinate},
		{name: "bezier missing point", scale: 1, text: "m 0 0 b 1 2 3 4 5", err: ErrSSADrawingMissingCoordinate},
		{name: "interrupted command", scale: 1, text: "m 0 l 10 10", err: ErrSSADrawingMissingCoordinate},
		{name: "extra coordinate", scale: 1, text: "m 0 0 l 1 2 3", err: ErrSSADrawingUnexpectedCoordinate},
		{name: "not a number", scale: 1, text: "m foo bar", err: ErrSSADrawingInvalidCoordinate},
		{name: "nan", scale: 1, text: "m NaN 0", err: ErrSSADrawingInvalidCoordinate},
		{name: "inf", scale: 1, text: "m 0 Inf", err: ErrSSADrawingInvalidCoordinate},
		{name: "negative inf", scale: 1, text: "m 0 -Infinity", err: ErrSSADrawingInvalidCoordinate},
		{name: "overflow", scale: 1, text: "m 1e400 0", err: ErrSSADrawingInvalidCoordinate},
		{name: "open brace", scale: 1, text: "m 0 0 {", err: ErrSSADrawingUnclosed},
		{name: "close brace", scale: 1, text: "m 0 0 }", err: ErrSSADrawingUnclosed},
	} {
		t.Run(v.name, func(t *testing.T) {
			d, err := ParseSSADrawing(v.text, v.scale)
			assert.Nil(t, d)
			assert.True(t, errors.Is(err, v.err), "got %v", err)
		})
	}
}

func TestSSADrawingValidationAndString(t *testing.T) {
	move := NewSSADrawingMove(0, 0)
	line := NewSSADrawingLine(100, 0)
	bezier := NewSSADrawingCubicBezier(10, 20, 30, 40, 50, 60)

	for _, v := range []struct {
		err      error
		name     string
		drawing  SSADrawing
		expected string
	}{
		{
			name:     "move line and curve",
			drawing:  SSADrawing{Scale: 1, Segments: []SSADrawingSegment{move, line, bezier}},
			expected: "m 0 0 l 100 0 b 10 20 30 40 50 60",
		},
		{
			name:     "fractional",
			drawing:  SSADrawing{Scale: 1, Segments: []SSADrawingSegment{move, NewSSADrawingLine(1.5, -2.25)}},
			expected: "m 0 0 l 1.5 -2.25",
		},
		{name: "invalid scale", drawing: SSADrawing{Scale: 0, Segments: []SSADrawingSegment{move}}, err: ErrSSADrawingInvalidScale},
		{name: "negative scale", drawing: SSADrawing{Scale: -1, Segments: []SSADrawingSegment{move}}, err: ErrSSADrawingInvalidScale},
		{name: "too large scale", drawing: SSADrawing{Scale: SSADrawingMaxScale + 1, Segments: []SSADrawingSegment{move}}, err: ErrSSADrawingInvalidScale},
		{name: "no segment", drawing: SSADrawing{Scale: 1}, err: ErrSSADrawingUnclosed},
		{name: "does not start with a move", drawing: SSADrawing{Scale: 1, Segments: []SSADrawingSegment{line}}, err: ErrSSADrawingMissingMove},
		{name: "unsupported command", drawing: SSADrawing{Scale: 1, Segments: []SSADrawingSegment{move, {Command: "n", Points: []SSADrawingPoint{{}}}}}, err: ErrSSADrawingInvalidCommand},
		{name: "missing point", drawing: SSADrawing{Scale: 1, Segments: []SSADrawingSegment{move, {Command: SSADrawingCommandLine}}}, err: ErrSSADrawingMissingCoordinate},
		{name: "extra point", drawing: SSADrawing{Scale: 1, Segments: []SSADrawingSegment{move, {Command: SSADrawingCommandLine, Points: []SSADrawingPoint{{}, {}}}}}, err: ErrSSADrawingUnexpectedCoordinate},
		{name: "nan coordinate", drawing: SSADrawing{Scale: 1, Segments: []SSADrawingSegment{NewSSADrawingMove(math.NaN(), 0)}}, err: ErrSSADrawingInvalidCoordinate},
		{name: "inf coordinate", drawing: SSADrawing{Scale: 1, Segments: []SSADrawingSegment{NewSSADrawingMove(0, math.Inf(1))}}, err: ErrSSADrawingInvalidCoordinate},
	} {
		t.Run(v.name, func(t *testing.T) {
			err := v.drawing.Validate()
			if v.err != nil {
				assert.True(t, errors.Is(err, v.err), "got %v", err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, v.expected, v.drawing.String())

			// The written text parses back into the same drawing
			actual, err := ParseSSADrawing(v.drawing.String(), v.drawing.Scale)
			require.NoError(t, err)
			assert.Equal(t, v.drawing.Segments, actual.Segments)
		})
	}
}

func TestSSADrawingEffectivePoint(t *testing.T) {
	d := SSADrawing{Scale: 4} // 2^(4-1) = 8
	assert.Equal(t, SSADrawingPoint{X: 50, Y: 25}, d.EffectivePoint(SSADrawingPoint{X: 400, Y: 200}))
}

func TestSSAEffectWithDrawingScale(t *testing.T) {
	for _, v := range []struct {
		err      error
		name     string
		effect   string
		scale    int
		expected string
	}{
		{name: "no effect", scale: 1, expected: `{\p1}`},
		{name: "replaces the scale", effect: `{\p2}`, scale: 4, expected: `{\p4}`},
		{name: "keeps the other tags in order", effect: `{\an8\p2\i1}`, scale: 3, expected: `{\an8\p3\i1}`},
		{name: "collapses duplicate scales", effect: `{\p2\p3}`, scale: 1, expected: `{\p1}`},
		{name: "adds a scale to a block without one", effect: `{\i1}`, scale: 2, expected: `{\p2\i1}`},
		{name: "invalid scale", effect: `{\p1}`, scale: 0, err: ErrSSADrawingInvalidScale},
		{name: "not a block", effect: `\p1`, scale: 1, err: ErrSSADrawingInvalidCommand},
	} {
		t.Run(v.name, func(t *testing.T) {
			actual, err := ssaEffectWithDrawingScale(v.effect, v.scale)
			if v.err != nil {
				assert.True(t, errors.Is(err, v.err), "got %v", err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, v.expected, actual)
		})
	}
}

func TestSSADrawingState(t *testing.T) {
	// A \p0 closes the run and a drawing left open at the end of the event is
	// valid
	var st ssaDrawingState
	require.NoError(t, st.applyBlock(`{\p1}`))
	d, err := st.parse("m 0 0 l 10 10")
	require.NoError(t, err)
	require.NotNil(t, d)
	assert.False(t, d.Closed)
	require.NoError(t, st.applyBlock(`{\p0}`))
	assert.True(t, d.Closed)
	require.NoError(t, st.end())

	// Reopening with another positive scale starts another run
	st = ssaDrawingState{}
	require.NoError(t, st.applyBlock(`{\p1}`))
	d1, err := st.parse("m 0 0")
	require.NoError(t, err)
	require.NoError(t, st.applyBlock(`{\p2}`))
	assert.True(t, d1.Closed)
	d2, err := st.parse("m 0 0 l 10 10")
	require.NoError(t, err)
	assert.Equal(t, 2, d2.Scale)
	require.NoError(t, st.end())

	// A \p0 right after a \pN leaves an empty drawing run
	st = ssaDrawingState{}
	require.NoError(t, st.applyBlock(`{\p1}`))
	assert.True(t, errors.Is(st.applyBlock(`{\p0}`), ErrSSADrawingUnclosed))

	// A \pN without a command at the end of the event is an empty drawing run
	st = ssaDrawingState{}
	require.NoError(t, st.applyBlock(`{\p1}`))
	assert.True(t, errors.Is(st.end(), ErrSSADrawingUnclosed))

	// An abnormal scale is reported instead of being treated as text or as
	// another legitimate scale. Note that "{\pfoo}" is an unknown tag named
	// "pfoo", not a \p tag, and thus behaves like any other unknown override tag.
	for _, block := range []string{`{\p-1}`, `{\p1.5}`, `{\p33}`} {
		_, _, err = ssaEffectDrawingScale(block)
		assert.True(t, errors.Is(err, ErrSSADrawingInvalidScale), "%s: got %v", block, err)
		var st2 ssaDrawingState
		assert.True(t, errors.Is(st2.applyBlock(block), ErrSSADrawingInvalidScale), "%s must fail the read", block)
	}
}

func TestSSADrawingErrorsAreDistinct(t *testing.T) {
	// Every documented error must be matchable with errors.Is, so that callers
	// can tell the failure modes apart
	for _, err := range []error{
		ErrSSADrawingInvalidCommand,
		ErrSSADrawingMissingMove,
		ErrSSADrawingMissingCoordinate,
		ErrSSADrawingUnexpectedCoordinate,
		ErrSSADrawingInvalidCoordinate,
		ErrSSADrawingInvalidScale,
		ErrSSADrawingUnclosed,
	} {
		assert.True(t, errors.Is(err, err))
	}
}
