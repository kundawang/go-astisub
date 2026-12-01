package astisub

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// http://docs.aegisub.org/latest/ASS_Tags/#drawing
// https://github.com/libass/libass (ass_drawing.c)
//
// The \p override tag switches the text that follows it into vector drawing mode:
// \p0 restores normal text, \pN (N > 0) enables drawing at scale 2^(N-1). The
// drawing text is then a sequence of commands moving a pen around. This package
// supports a restricted subset of those commands: m (move), l (line) and b
// (cubic Bézier). Anything else is reported as an error instead of being kept as
// dialogue text, since a renderer would not display it as text either.

// Maximum ASS drawing scale accepted by this package. libass computes the
// coordinate divisor as 2^(scale-1) in a 32 bit integer, so larger values are
// never meaningful. Values outside 0..SSADrawingMaxScale are reported as an
// invalid scale instead of silently producing nonsense coordinates.
const SSADrawingMaxScale = 32

// SSA drawing errors
var (
	// ErrSSADrawingInvalidCommand is returned when a drawing contains a command
	// this restricted parser does not support (only m, l and b are supported)
	ErrSSADrawingInvalidCommand = errors.New("astisub: invalid ssa drawing command")
	// ErrSSADrawingMissingMove is returned when a drawing does not start with a
	// move command, as renderers require
	ErrSSADrawingMissingMove = errors.New("astisub: ssa drawing does not start with a move")
	// ErrSSADrawingMissingCoordinate is returned when a command is interrupted by
	// another command or by the end of the drawing before all its coordinates
	// have been read
	ErrSSADrawingMissingCoordinate = errors.New("astisub: missing ssa drawing coordinate")
	// ErrSSADrawingUnexpectedCoordinate is returned when a number follows a
	// complete command instead of a new command
	ErrSSADrawingUnexpectedCoordinate = errors.New("astisub: unexpected ssa drawing coordinate")
	// ErrSSADrawingInvalidCoordinate is returned when a coordinate is not a
	// finite number, e.g. NaN, an infinity or an unparseable token
	ErrSSADrawingInvalidCoordinate = errors.New("astisub: invalid ssa drawing coordinate")
	// ErrSSADrawingInvalidScale is returned when a \p argument is not an integer
	// between 0 and SSADrawingMaxScale, or when a drawing is built with a scale
	// outside 1..SSADrawingMaxScale
	ErrSSADrawingInvalidScale = errors.New("astisub: invalid ssa drawing scale")
	// ErrSSADrawingUnclosed is returned when drawing mode is enabled but holds no
	// command, when a drawing contains an unmatched brace, or when a drawing is
	// empty. Such a fragment is not valid path data and is never kept as text.
	ErrSSADrawingUnclosed = errors.New("astisub: unclosed ssa drawing fragment")
)

// SSADrawingCommand is a drawing command supported by this package
type SSADrawingCommand string

// SSA drawing commands
const (
	// SSADrawingCommandMove is the m command: it moves the pen, closing the
	// current shape if there is one
	SSADrawingCommandMove SSADrawingCommand = "m"
	// SSADrawingCommandLine is the l command: it draws a line to the point
	SSADrawingCommandLine SSADrawingCommand = "l"
	// SSADrawingCommandCubicBezier is the b command: it draws a cubic Bézier
	// curve using two control points and an end point
	SSADrawingCommandCubicBezier SSADrawingCommand = "b"
)

// SSADrawingPoint is a point of a drawing, in drawing units. Those are the
// coordinates as written in the ASS file: divide them by ScaleFactor to get the
// coordinates renderers use.
type SSADrawingPoint struct {
	X, Y float64
}

// SSADrawingSegment is one command of a drawing. Move and line commands hold a
// single point, cubic Bézier commands hold their two control points and their
// end point, in that order.
type SSADrawingSegment struct {
	Command SSADrawingCommand
	Points  []SSADrawingPoint
}

// SSADrawing is the structured form of a drawing run: the value N of the \pN
// tag that enabled it and its ordered segments. Closed reports whether a \p0
// restoring normal text followed the run; a drawing still open at the end of its
// event is valid and has Closed set to false.
type SSADrawing struct {
	Scale    int
	Segments []SSADrawingSegment
	Closed   bool
}

// NewSSADrawingMove builds a move segment
func NewSSADrawingMove(x, y float64) SSADrawingSegment {
	return SSADrawingSegment{
		Command: SSADrawingCommandMove,
		Points:  []SSADrawingPoint{{X: x, Y: y}},
	}
}

// NewSSADrawingLine builds a line segment
func NewSSADrawingLine(x, y float64) SSADrawingSegment {
	return SSADrawingSegment{
		Command: SSADrawingCommandLine,
		Points:  []SSADrawingPoint{{X: x, Y: y}},
	}
}

// NewSSADrawingCubicBezier builds a cubic Bézier segment from its two control
// points and its end point
func NewSSADrawingCubicBezier(x1, y1, x2, y2, x3, y3 float64) SSADrawingSegment {
	return SSADrawingSegment{
		Command: SSADrawingCommandCubicBezier,
		Points: []SSADrawingPoint{
			{X: x1, Y: y1},
			{X: x2, Y: y2},
			{X: x3, Y: y3},
		},
	}
}

// ssaDrawingCommandArity returns the number of points a supported command takes
func ssaDrawingCommandArity(c SSADrawingCommand) int {
	switch c {
	case SSADrawingCommandMove, SSADrawingCommandLine:
		return 1
	case SSADrawingCommandCubicBezier:
		return 3
	}
	return 0
}

// ssaDrawingCoordinateIsFinite reports whether a coordinate can be written back
func ssaDrawingCoordinateIsFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// SSADrawingScaleFactor returns the divisor renderers apply to the drawing
// coordinates for a \p argument, i.e. 2^(scale-1). It reports false when the
// scale is not a valid drawing scale.
func SSADrawingScaleFactor(scale int) (float64, bool) {
	if scale < 1 || scale > SSADrawingMaxScale {
		return 0, false
	}
	return math.Ldexp(1, scale-1), true
}

// ScaleFactor returns the divisor renderers apply to this drawing's
// coordinates, i.e. 2^(Scale-1).
func (d SSADrawing) ScaleFactor() float64 {
	f, _ := SSADrawingScaleFactor(d.Scale)
	return f
}

// EffectivePoint converts a point in drawing units to the coordinates renderers
// use for this drawing's scale.
func (d SSADrawing) EffectivePoint(p SSADrawingPoint) SSADrawingPoint {
	f := d.ScaleFactor()
	if f == 0 {
		return p
	}
	return SSADrawingPoint{X: p.X / f, Y: p.Y / f}
}

// Validate reports whether the drawing can be written as an ASS drawing run. A
// valid drawing has a positive scale, at least one segment, starts with a move
// and gives every command the exact number of finite coordinates it takes.
func (d SSADrawing) Validate() error {
	if f, ok := SSADrawingScaleFactor(d.Scale); !ok || f == 0 {
		return fmt.Errorf("%w: %d", ErrSSADrawingInvalidScale, d.Scale)
	}
	if len(d.Segments) == 0 {
		return fmt.Errorf("%w: no segment", ErrSSADrawingUnclosed)
	}
	for idx, segment := range d.Segments {
		arity := ssaDrawingCommandArity(segment.Command)
		if arity == 0 {
			return fmt.Errorf("%w: %q", ErrSSADrawingInvalidCommand, string(segment.Command))
		}
		if idx == 0 && segment.Command != SSADrawingCommandMove {
			return fmt.Errorf("%w: %q", ErrSSADrawingMissingMove, string(segment.Command))
		}
		if len(segment.Points) < arity {
			return fmt.Errorf("%w: %q needs %d points, got %d", ErrSSADrawingMissingCoordinate, string(segment.Command), arity, len(segment.Points))
		}
		if len(segment.Points) > arity {
			return fmt.Errorf("%w: %q takes %d points, got %d", ErrSSADrawingUnexpectedCoordinate, string(segment.Command), arity, len(segment.Points))
		}
		for _, point := range segment.Points {
			if !ssaDrawingCoordinateIsFinite(point.X) || !ssaDrawingCoordinateIsFinite(point.Y) {
				return fmt.Errorf("%w: (%v,%v)", ErrSSADrawingInvalidCoordinate, point.X, point.Y)
			}
		}
	}
	return nil
}

// String returns the drawing as ASS drawing commands, without the surrounding
// \p override tag, e.g. "m 0 0 l 100 0 b 100 100 200 100 200 0". Invalid
// segments are serialized as-is: call Validate first to reject them.
func (d SSADrawing) String() string {
	var parts []string
	for _, segment := range d.Segments {
		parts = append(parts, string(segment.Command))
		for _, point := range segment.Points {
			parts = append(parts, formatSSADrawingCoordinate(point.X), formatSSADrawingCoordinate(point.Y))
		}
	}
	return strings.Join(parts, " ")
}

// formatSSADrawingCoordinate formats a coordinate without an exponent and
// without a trailing decimal point for integral values, so that writing an
// unmodified drawing keeps the usual ASS spelling.
func formatSSADrawingCoordinate(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

// ParseSSADrawing parses the drawing text following a \pN override tag at scale
// scale. Only the m, l and b commands are supported. Coordinates are kept in
// drawing units. Parsing is strict: an unsupported command, a missing or extra
// coordinate, a non-finite coordinate, an unmatched brace or a drawing without
// any command returns one of the ErrSSADrawing* errors rather than keeping the
// content as text.
func ParseSSADrawing(text string, scale int) (*SSADrawing, error) {
	d, err := ParseSSADrawingAppend(nil, text, scale)
	return d, err
}

// ParseSSADrawingAppend parses text like ParseSSADrawing and appends its
// segments to previous, so that a drawing run split by a line break keeps a
// single path and a continuation may start with a line or a curve. The scale of
// the result is scale.
func ParseSSADrawingAppend(previous *SSADrawing, text string, scale int) (*SSADrawing, error) {
	if f, ok := SSADrawingScaleFactor(scale); !ok || f == 0 {
		return nil, fmt.Errorf("%w: %d", ErrSSADrawingInvalidScale, scale)
	}

	// A run split by a line break continues the previous path: it does not need
	// its own initial move
	var segments []SSADrawingSegment
	if previous != nil && len(previous.Segments) > 0 {
		segments = append(segments, previous.Segments...)
	}
	d := &SSADrawing{Scale: scale, Segments: segments}
	sawn := len(d.Segments)
	scanner := ssaDrawingScanner{s: text}
	for {
		token, err := scanner.next()
		if err != nil {
			return nil, err
		}
		if token.done {
			break
		}
		if !token.command {
			if token.word {
				// A multi-letter word is an unsupported command, e.g. "n" or "s"
				return nil, fmt.Errorf("%w: %q", ErrSSADrawingInvalidCommand, token.text)
			}
			if len(d.Segments) == 0 {
				return nil, fmt.Errorf("%w: %q", ErrSSADrawingMissingMove, token.text)
			}
			return nil, fmt.Errorf("%w: %q", ErrSSADrawingUnexpectedCoordinate, token.text)
		}

		command := SSADrawingCommand(token.text)
		arity := ssaDrawingCommandArity(command)
		if arity == 0 {
			return nil, fmt.Errorf("%w: %q", ErrSSADrawingInvalidCommand, token.text)
		}
		if len(d.Segments) == 0 && command != SSADrawingCommandMove {
			return nil, fmt.Errorf("%w: %q", ErrSSADrawingMissingMove, token.text)
		}

		segment := SSADrawingSegment{Command: command}
		for len(segment.Points) < arity {
			pointToken, err := scanner.next()
			if err != nil {
				return nil, err
			}
			if pointToken.done {
				return nil, fmt.Errorf("%w: %q needs %d coordinates, got %d", ErrSSADrawingMissingCoordinate, token.text, arity*2, len(segment.Points)*2)
			}
			if pointToken.command {
				return nil, fmt.Errorf("%w: %q interrupted by %q", ErrSSADrawingMissingCoordinate, token.text, pointToken.text)
			}
			x, err := parseSSADrawingCoordinate(pointToken.text)
			if err != nil {
				return nil, err
			}
			yToken, err := scanner.next()
			if err != nil {
				return nil, err
			}
			if yToken.done {
				return nil, fmt.Errorf("%w: %q needs %d coordinates, got %d", ErrSSADrawingMissingCoordinate, token.text, arity*2, len(segment.Points)*2+1)
			}
			if yToken.command {
				return nil, fmt.Errorf("%w: %q interrupted by %q", ErrSSADrawingMissingCoordinate, token.text, yToken.text)
			}
			y, err := parseSSADrawingCoordinate(yToken.text)
			if err != nil {
				return nil, err
			}
			segment.Points = append(segment.Points, SSADrawingPoint{X: x, Y: y})
		}
		d.Segments = append(d.Segments, segment)
	}

	// The text must contribute at least one command: a line break inside a
	// drawing is not a command by itself
	if len(d.Segments) == sawn {
		return nil, fmt.Errorf("%w: no command", ErrSSADrawingUnclosed)
	}
	return d, nil
}

// parseSSADrawingCoordinate parses one coordinate and rejects non-finite values
func parseSSADrawingCoordinate(s string) (float64, error) {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !ssaDrawingCoordinateIsFinite(v) {
		return 0, fmt.Errorf("%w: %q", ErrSSADrawingInvalidCoordinate, s)
	}
	return v, nil
}

// ssaDrawingToken is either a command, a word or a number
type ssaDrawingToken struct {
	command bool
	word    bool
	done    bool
	text    string
}

// ssaDrawingScanner splits drawing text into commands and number tokens
type ssaDrawingScanner struct {
	s string
	i int
}

func ssaDrawingIsSeparator(c byte) bool {
	return c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == ','
}

func ssaDrawingIsCommand(c byte) bool {
	return c == 'm' || c == 'l' || c == 'b'
}

func ssaDrawingIsAlpha(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

// next returns the next token, or done when the text is exhausted
func (sc *ssaDrawingScanner) next() (ssaDrawingToken, error) {
	for sc.i < len(sc.s) && ssaDrawingIsSeparator(sc.s[sc.i]) {
		sc.i++
	}
	if sc.i >= len(sc.s) {
		return ssaDrawingToken{done: true}, nil
	}

	c := sc.s[sc.i]
	switch {
	case c == '{' || c == '}':
		return ssaDrawingToken{}, fmt.Errorf("%w: unmatched brace", ErrSSADrawingUnclosed)
	case ssaDrawingIsAlpha(c):
		start := sc.i
		for sc.i < len(sc.s) && ssaDrawingIsAlpha(sc.s[sc.i]) {
			sc.i++
		}
		word := sc.s[start:sc.i]
		// A command is a single supported letter; "m0,0" therefore reads as the
		// command m followed by the number 0. Any other word is a malformed
		// number: a coordinate is expected, not an unknown command, since
		// commands are made of one letter.
		if len(word) == 1 && ssaDrawingIsCommand(word[0]) {
			return ssaDrawingToken{command: true, text: word}, nil
		}
		return ssaDrawingToken{word: true, text: word}, nil
	}

	// Number: stop at a separator, a command letter or a brace so that
	// "m0,0l100,0" is read like "m 0 0 l 100 0". A command letter cannot be part
	// of a number: the only letters strconv.ParseFloat accepts are those of the
	// exponent (e, E) and of the non-finite names, which are handled above.
	start := sc.i
	for sc.i < len(sc.s) && !ssaDrawingIsSeparator(sc.s[sc.i]) && !ssaDrawingIsCommand(sc.s[sc.i]) &&
		sc.s[sc.i] != '{' && sc.s[sc.i] != '}' {
		sc.i++
	}
	return ssaDrawingToken{text: sc.s[start:sc.i]}, nil
}

// parseSSADrawingScaleArg parses the argument of a \p tag. Override blocks drop
// comments, i.e. anything after the leading number is ignored, so only the
// first token matters: {\p1 this is ignored} is a scale of 1. An empty argument
// is treated as \p0, as renderers do. A signed, decimal or abnormally large
// scale is rejected instead of being silently turned into another scale.
func parseSSADrawingScaleArg(args string) (int, error) {
	s := strings.TrimSpace(args)
	if s == "" {
		return 0, nil
	}
	// Require the leading token to be a plain integer: a sign, a decimal point
	// or trailing content without a space is an abnormal scale.
	end := 0
	for end < len(s) && s[end] >= '0' && s[end] <= '9' {
		end++
	}
	if end == 0 {
		return 0, fmt.Errorf("%w: %q", ErrSSADrawingInvalidScale, s)
	}
	if end < len(s) && s[end] != ' ' && s[end] != '\t' {
		return 0, fmt.Errorf("%w: %q", ErrSSADrawingInvalidScale, s)
	}
	v, err := strconv.Atoi(s[:end])
	if err != nil || v > SSADrawingMaxScale {
		return 0, fmt.Errorf("%w: %q", ErrSSADrawingInvalidScale, s)
	}
	return v, nil
}

// ssaEffectDrawingScale returns the last \p value of an override effect. A \p
// tag without an argument is treated as \p0, as renderers do; an abnormal scale
// is an error.
func ssaEffectDrawingScale(effect string) (scale int, ok bool, err error) {
	if strings.TrimSpace(effect) == "" {
		return 0, false, nil
	}
	for _, part := range splitSSAOverrides(effect) {
		for _, tag := range part.tags {
			if tag.name != "p" {
				continue
			}
			if scale, err = parseSSADrawingScaleArg(tag.args); err != nil {
				return 0, false, err
			}
			ok = true
		}
	}
	return
}

// ssaDrawingState tracks the \p mode while one event is parsed. Drawing mode is
// not reset by line breaks, so the state is carried from line to line; only a
// \p0 tag restores normal text.
type ssaDrawingState struct {
	scale    int
	segments int           // segments parsed so far in the current run
	run      []*SSADrawing // drawings of the current run
}

// closeRun marks every drawing of the current run as closed, i.e. as followed by
// a tag that changed the drawing mode
func (st *ssaDrawingState) closeRun() {
	for _, d := range st.run {
		d.Closed = true
	}
	st.run = nil
}

// applyBlock updates the drawing mode with the tags of an override block. Only
// the last \p tag of the block matters. An abnormal scale is reported: renderers
// would either ignore it or produce nonsense coordinates, and this package never
// treats drawing content as dialogue text.
func (st *ssaDrawingState) applyBlock(effect string) error {
	value, found, err := ssaEffectDrawingScale(effect)
	if err != nil {
		return err
	}
	if !found {
		return nil
	}

	switch {
	case value == 0:
		// A \p0 closes the current run. A run without any command is not drawing
		// content, and cannot be dialogue text either.
		if st.scale > 0 && st.segments == 0 {
			return fmt.Errorf("%w: \\p%d with no command", ErrSSADrawingUnclosed, st.scale)
		}
		st.closeRun()
		st.scale, st.segments = 0, 0
	case st.scale == 0 || st.segments == 0:
		// Enabling drawing or changing its scale before any command only changes
		// the scale the following commands use
		st.scale = value
	default:
		// A new \pN, N > 0, starts another drawing run in the same event
		st.closeRun()
		st.segments = 0
		st.scale = value
	}
	return nil
}

// end validates the state once the event has been fully parsed. A drawing run
// still open at the end of the event is valid and keeps Closed set to false.
func (st *ssaDrawingState) end() error {
	if st.scale > 0 && st.segments == 0 {
		return fmt.Errorf("%w: \\p%d with no command", ErrSSADrawingUnclosed, st.scale)
	}
	return nil
}

// parse turns literal text into a drawing when drawing mode is enabled. It
// returns nil when the text is not drawing content. Text split by a line break
// extends the run's latest drawing, so the path stays in one place.
func (st *ssaDrawingState) parse(text string) (*SSADrawing, error) {
	if st.scale == 0 || strings.TrimSpace(text) == "" {
		return nil, nil
	}
	var previous *SSADrawing
	if len(st.run) > 0 {
		previous = st.run[len(st.run)-1]
	}
	var sawn int
	if previous != nil {
		sawn = len(previous.Segments)
	}
	d, err := ParseSSADrawingAppend(previous, text, st.scale)
	if err != nil {
		return nil, err
	}
	st.segments += len(d.Segments) - sawn
	if previous != nil {
		// The extended drawing replaces the previous one in place, so that item
		// pointers already handed out stay valid
		*previous = *d
		return previous, nil
	}
	st.run = append(st.run, d)
	return d, nil
}

// ssaEffectWithDrawingScale returns an override block enabling drawing mode at
// scale. The \p tag keeps the position it had among the other tags, so an
// unmodified event writes its block back byte for byte; a block without a \p
// tag gets one in front of its other tags. Only the last \p tag of a tag
// sequence is kept, since it alone determines the rendering.
func ssaEffectWithDrawingScale(effect string, scale int) (string, error) {
	if _, ok := SSADrawingScaleFactor(scale); !ok {
		return "", fmt.Errorf("%w: %d", ErrSSADrawingInvalidScale, scale)
	}

	var tag = ssaOverrideTag{name: "p", args: strconv.Itoa(scale)}
	if effect == "" {
		return "{\\" + tag.name + tag.args + "}", nil
	}

	// An effect carrying something else than one override block would be
	// corrupted by rewriting it
	if !strings.HasPrefix(effect, "{") || !strings.HasSuffix(effect, "}") {
		return "", fmt.Errorf("%w: drawing effect is not an override block: %q", ErrSSADrawingInvalidCommand, effect)
	}
	parts := splitSSAOverrides(effect)
	if len(parts) != 1 || len(parts[0].tags) == 0 {
		return "", fmt.Errorf("%w: drawing effect is not an override block: %q", ErrSSADrawingInvalidCommand, effect)
	}
	var tags = parts[0].tags

	// Find the last \p tag, the one that determines the scale
	var last = -1
	for idx, t := range tags {
		if t.name == "p" {
			last = idx
		}
	}

	var out strings.Builder
	out.WriteString("{")
	if last < 0 {
		out.WriteString("\\")
		out.WriteString(tag.name)
		out.WriteString(tag.args)
	}
	for idx, t := range tags {
		if t.name == "p" {
			// Drop every earlier \p tag, they have no effect
			if idx != last {
				continue
			}
			out.WriteString("\\")
			out.WriteString(tag.name)
			out.WriteString(tag.args)
			continue
		}
		out.WriteString("\\")
		out.WriteString(t.name)
		out.WriteString(t.args)
	}
	out.WriteString("}")
	return out.String(), nil
}

// SSADrawings returns every structured drawing of the event, in document order
func (i *Item) SSADrawings() (o []*SSADrawing) {
	for _, line := range i.Lines {
		for _, item := range line.Items {
			if item.Drawing == nil {
				continue
			}
			// A drawing continued across a line break is held by several items:
			// report it once, at its first occurrence
			var seen bool
			for _, d := range o {
				if d == item.Drawing {
					seen = true
					break
				}
			}
			if !seen {
				o = append(o, item.Drawing)
			}
		}
	}
	return
}

// SSADrawing returns the first structured drawing of the event, nil when the
// event has none
func (i *Item) SSADrawing() *SSADrawing {
	ds := i.SSADrawings()
	if len(ds) == 0 {
		return nil
	}
	return ds[0]
}
