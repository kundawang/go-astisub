package astisub

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/asticode/go-astikit"
	"github.com/stretchr/testify/assert"
)

func TestSTLUnknownDiskFormatCode(t *testing.T) {
	// A GSI block whose disk format code is not recognized used to leave the framerate
	// at 0, which panicked with an integer division by zero when parsing a subsequent
	// TTI block's timecodes. It now falls back to the default framerate of 25.
	b := bytes.Repeat([]byte{0x20}, stlBlockSizeGSI)
	// Valid character code table number (Latin) so parsing reaches timecode handling.
	b[12] = 0x30
	b[13] = 0x30
	copy(b[3:11], []byte("XXXXXXXX")) // unknown disk format code
	in := append(b, make([]byte, stlBlockSizeTTI)...)
	assert.NotPanics(t, func() {
		ReadFromSTL(bytes.NewReader(in), STLOptions{})
	})
}

func TestSTLDuration(t *testing.T) {
	// Default
	d, err := parseDurationSTL("12345678", 100)
	assert.NoError(t, err)
	assert.Equal(t, 12*time.Hour+34*time.Minute+56*time.Second+780*time.Millisecond, d)
	s := formatDurationSTL(d, 100)
	assert.Equal(t, "12345678", s)

	// Bytes
	b := formatDurationSTLBytes(d, 100)
	assert.Equal(t, []byte{0xc, 0x22, 0x38, 0x4e}, b)
	d2 := parseDurationSTLBytes([]byte{0xc, 0x22, 0x38, 0x4e}, 100)
	assert.Equal(t, d, d2)
}

func TestSTLCharacterHandler(t *testing.T) {
	h, err := newSTLCharacterHandler(stlCharacterCodeTableNumberLatin)
	assert.NoError(t, err)
	o := h.decode(0x1f)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x65)
	assert.Equal(t, []byte("e"), o)
	o = h.decode(0xc1)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x65)
	assert.Equal(t, []byte("è"), o)
}

func TestSTLCharacterHandlerUmlaut(t *testing.T) {
	h, err := newSTLCharacterHandler(stlCharacterCodeTableNumberLatin)
	assert.NoError(t, err)

	o := h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x61)
	assert.Equal(t, []byte("ä"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x41)
	assert.Equal(t, []byte("Ä"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x6f)
	assert.Equal(t, []byte("ö"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x4f)
	assert.Equal(t, []byte("Ö"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x75)
	assert.Equal(t, []byte("ü"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x55)
	assert.Equal(t, []byte("Ü"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x65)
	assert.Equal(t, []byte("ë"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x45)
	assert.Equal(t, []byte("Ë"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x69)
	assert.Equal(t, []byte("ï"), o)

	o = h.decode(0xc8)
	assert.Equal(t, []byte(nil), o)
	o = h.decode(0x49)
	assert.Equal(t, []byte("Ï"), o)
}

func TestSTLStyler(t *testing.T) {
	// Parse spacing attributes
	s := newSTLStyler()
	s.parseSpacingAttribute(0x80)
	assert.Equal(t, stlStyler{italics: astikit.BoolPtr(true)}, *s)
	s.parseSpacingAttribute(0x81)
	assert.Equal(t, stlStyler{italics: astikit.BoolPtr(false)}, *s)
	s = newSTLStyler()
	s.parseSpacingAttribute(0x82)
	assert.Equal(t, stlStyler{underline: astikit.BoolPtr(true)}, *s)
	s.parseSpacingAttribute(0x83)
	assert.Equal(t, stlStyler{underline: astikit.BoolPtr(false)}, *s)
	s = newSTLStyler()
	s.parseSpacingAttribute(0x84)
	assert.Equal(t, stlStyler{boxing: astikit.BoolPtr(true)}, *s)
	s.parseSpacingAttribute(0x85)
	assert.Equal(t, stlStyler{boxing: astikit.BoolPtr(false)}, *s)

	// Has been set
	s = newSTLStyler()
	assert.False(t, s.hasBeenSet())
	s.boxing = astikit.BoolPtr(true)
	assert.True(t, s.hasBeenSet())
	s = newSTLStyler()
	s.italics = astikit.BoolPtr(true)
	assert.True(t, s.hasBeenSet())
	s = newSTLStyler()
	s.underline = astikit.BoolPtr(true)
	assert.True(t, s.hasBeenSet())

	// Has changed
	s = newSTLStyler()
	sa := &StyleAttributes{}
	assert.False(t, s.hasChanged(sa))
	s.boxing = astikit.BoolPtr(true)
	assert.True(t, s.hasChanged(sa))
	sa.STLBoxing = s.boxing
	assert.False(t, s.hasChanged(sa))
	s.italics = astikit.BoolPtr(true)
	assert.True(t, s.hasChanged(sa))
	sa.STLItalics = s.italics
	assert.False(t, s.hasChanged(sa))
	s.underline = astikit.BoolPtr(true)
	assert.True(t, s.hasChanged(sa))
	sa.STLUnderline = s.underline
	assert.False(t, s.hasChanged(sa))

	// Update
	s = newSTLStyler()
	sa = &StyleAttributes{}
	s.update(sa)
	assert.Equal(t, StyleAttributes{}, *sa)
	s.boxing = astikit.BoolPtr(true)
	s.update(sa)
	assert.Equal(t, StyleAttributes{STLBoxing: s.boxing}, *sa)
	s.italics = astikit.BoolPtr(true)
	s.update(sa)
	assert.Equal(t, StyleAttributes{STLBoxing: s.boxing, STLItalics: s.italics}, *sa)
	s.underline = astikit.BoolPtr(true)
	s.update(sa)
	assert.Equal(t, StyleAttributes{STLBoxing: s.boxing, STLItalics: s.italics, STLUnderline: s.underline}, *sa)
}

// stlBlockBytes builds a raw TTI block for tests
func stlBlockBytes(t *testing.T, g *gsiBlock, sn, ebn int, text []byte) []byte {
	t.Helper()
	b := &ttiBlock{
		commentFlag:          stlCommentFlagTextContainsSubtitleData,
		cumulativeStatus:     stlCumulativeStatusSubtitleNotPartOfACumulativeSet,
		extensionBlockNumber: ebn,
		justificationCode:    stlJustificationCodeLeftJustifiedText,
		subtitleNumber:       sn,
		text:                 text,
		verticalPosition:     20,
	}
	return b.bytes(g)
}

// stlGSIBytes builds a raw GSI block with explicit totals for tests
func stlGSIBytes(totalTTI, totalSubtitles int) []byte {
	b := bytes.Repeat([]byte{0x20}, stlBlockSizeGSI)
	bs := make([]byte, 4)
	binary.BigEndian.PutUint32(bs, stlCodePageNumberMultilingual)
	copy(b[0:3], bs[1:])
	copy(b[3:11], []byte("STL25.01"))
	b[11] = '0'
	binary.BigEndian.PutUint16(bs, stlCharacterCodeTableNumberLatin)
	copy(b[12:14], bs[:2])
	copy(b[238:243], fmt.Sprintf("%05d", totalTTI))
	copy(b[243:248], fmt.Sprintf("%05d", totalSubtitles))
	return b
}

func TestSTLSplitText(t *testing.T) {
	// Short text is kept in a single chunk
	assert.Equal(t, [][]byte{[]byte("hello")}, splitSTLText([]byte("hello")))
	assert.Equal(t, [][]byte{nil}, splitSTLText(nil))

	// Exact fit stays in a single chunk
	in := bytes.Repeat([]byte("a"), stlTextSize)
	assert.Equal(t, [][]byte{in}, splitSTLText(in))

	// One byte over splits into two chunks
	in = bytes.Repeat([]byte("a"), stlTextSize+1)
	chunks := splitSTLText(in)
	assert.Len(t, chunks, 2)
	assert.Len(t, chunks[0], stlTextSize)
	assert.Len(t, chunks[1], 1)
	assert.Equal(t, in, append(append([]byte{}, chunks[0]...), chunks[1]...))

	// A diacritic is never separated from its base character
	in = append(bytes.Repeat([]byte("a"), stlTextSize-1), 0xc8, 'a')
	chunks = splitSTLText(in)
	assert.Len(t, chunks, 2)
	assert.Len(t, chunks[0], stlTextSize-1)
	assert.Equal(t, []byte{0xc8, 'a'}, chunks[1])
}

func TestSTLMultipleTTIBlocksRoundTrip(t *testing.T) {
	// Build subtitles whose text exceeds the 112 byte text field
	s := NewSubtitles()
	s.Metadata = &Metadata{Framerate: 25, STLDisplayStandardCode: stlDisplayStandardCodeOpenSubtitling}
	long := strings.Repeat("abcdefghij", 30)
	var items []*Item
	for i := 0; i < 3; i++ {
		items = append(items, &Item{
			EndAt:   time.Duration(i+2) * time.Second,
			Lines:   []Line{{Items: []LineItem{{Text: long}}}},
			StartAt: time.Duration(i+1) * time.Second,
		})
	}
	s.Items = items

	// Write
	var w = &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))
	b := w.Bytes()

	// Each subtitle needs 3 blocks
	var expectedBlocks = 3 * 3
	assert.Len(t, b, stlBlockSizeGSI+expectedBlocks*stlBlockSizeTTI)
	assert.Equal(t, "00009", string(b[238:243]), "GSI total number of TTI blocks")
	assert.Equal(t, "00003", string(b[243:248]), "GSI total number of subtitles")

	// Check the extension block numbering of the first subtitle
	assert.Equal(t, byte(0), b[stlBlockSizeGSI+3], "first block EBN")
	assert.Equal(t, byte(1), b[stlBlockSizeGSI+stlBlockSizeTTI+3], "second block EBN")
	assert.Equal(t, byte(0xff), b[stlBlockSizeGSI+2*stlBlockSizeTTI+3], "last block EBN")

	// Read back
	s2, err := ReadFromSTL(bytes.NewReader(b), STLOptions{})
	assert.NoError(t, err)
	assert.Len(t, s2.Items, 3)
	for i, item := range s2.Items {
		assert.Equal(t, time.Duration(i+1)*time.Second, item.StartAt)
		assert.Equal(t, time.Duration(i+2)*time.Second, item.EndAt)
		assert.Equal(t, 20, item.InlineStyle.STLPosition.VerticalPosition, "position comes from the first block")
		var text []string
		for _, l := range item.Lines {
			for _, li := range l.Items {
				text = append(text, li.Text)
			}
		}
		assert.Equal(t, long, strings.Join(text, " "))
	}
}

func TestSTLMultipleTTIBlocksDiacritics(t *testing.T) {
	// A diacritic straddling the split boundary must not be separated from its base
	// character when encoded, split, written and read back.
	var text = strings.Repeat("a", stlTextSize-1) + "éüöä"
	s := NewSubtitles()
	s.Metadata = &Metadata{Framerate: 25, STLDisplayStandardCode: stlDisplayStandardCodeOpenSubtitling}
	s.Items = []*Item{{EndAt: 2 * time.Second, Lines: []Line{{Items: []LineItem{{Text: text}}}}, StartAt: time.Second}}

	var w = &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))

	s2, err := ReadFromSTL(bytes.NewReader(w.Bytes()), STLOptions{})
	assert.NoError(t, err)
	assert.Len(t, s2.Items, 1)
	assert.Equal(t, text, s2.Items[0].Lines[0].Items[0].Text)
}

func TestSTLSingleTTIBlockUnchanged(t *testing.T) {
	// A subtitle that fits in one block keeps a single block flagged 0xff
	s := NewSubtitles()
	s.Metadata = &Metadata{Framerate: 25, STLDisplayStandardCode: stlDisplayStandardCodeOpenSubtitling}
	s.Items = []*Item{{EndAt: 2 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "short"}}}}, StartAt: time.Second}}

	var w = &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))
	assert.Len(t, w.Bytes(), stlBlockSizeGSI+stlBlockSizeTTI)
	assert.Equal(t, byte(0xff), w.Bytes()[stlBlockSizeGSI+3])
}

func TestSTLReadExtensionBlockErrors(t *testing.T) {
	g := &gsiBlock{framerate: 25, displayStandardCode: stlDisplayStandardCodeOpenSubtitling, maximumNumberOfDisplayableRows: 23}

	// Helpers to build streams
	stream := func(totalTTI, totalSubtitles int, blocks ...[]byte) []byte {
		o := stlGSIBytes(totalTTI, totalSubtitles)
		for _, b := range blocks {
			o = append(o, b...)
		}
		return o
	}
	read := func(in []byte) (*Subtitles, error) {
		return ReadFromSTL(bytes.NewReader(in), STLOptions{})
	}

	// Duplicate extension block number
	in := stream(2, 1,
		stlBlockBytes(t, g, 1, 0, []byte("a")),
		stlBlockBytes(t, g, 1, 0, []byte("b")),
	)
	_, err := read(in)
	assert.True(t, errors.Is(err, ErrSTLDuplicateExtensionBlockNumber), "got %v", err)

	// Missing last block
	in = stream(2, 1,
		stlBlockBytes(t, g, 1, 0, []byte("a")),
		stlBlockBytes(t, g, 1, 1, []byte("b")),
	)
	_, err = read(in)
	assert.True(t, errors.Is(err, ErrSTLMissingLastExtensionBlock), "got %v", err)

	// Truncated TTI block
	in = stream(1, 1, stlBlockBytes(t, g, 1, 0xff, []byte("a")))
	in = in[:len(in)-1]
	_, err = read(in)
	assert.True(t, errors.Is(err, ErrSTLTruncatedTTIBlock), "got %v", err)

	// Total number of TTI blocks mismatch
	in = stream(5, 1, stlBlockBytes(t, g, 1, 0xff, []byte("a")))
	_, err = read(in)
	assert.True(t, errors.Is(err, ErrSTLInvalidTotalNumberOfTTIBlocks), "got %v", err)

	// Total number of subtitles mismatch
	in = stream(1, 5, stlBlockBytes(t, g, 1, 0xff, []byte("a")))
	_, err = read(in)
	assert.True(t, errors.Is(err, ErrSTLInvalidTotalNumberOfSubtitles), "got %v", err)

	// Duplicate subtitle number: subtitle 1 reappears after subtitle 2
	in = stream(3, 2,
		stlBlockBytes(t, g, 1, 0xff, []byte("a")),
		stlBlockBytes(t, g, 2, 0xff, []byte("b")),
		stlBlockBytes(t, g, 1, 0xff, []byte("c")),
	)
	_, err = read(in)
	assert.True(t, errors.Is(err, ErrSTLDuplicateSubtitle), "got %v", err)

	// A second block sharing the 0xff number of the same subtitle is a duplicate
	// extension block number, not a duplicate subtitle.
	in = stream(2, 1,
		stlBlockBytes(t, g, 1, 0xff, []byte("a")),
		stlBlockBytes(t, g, 1, 0xff, []byte("b")),
	)
	_, err = read(in)
	assert.True(t, errors.Is(err, ErrSTLDuplicateExtensionBlockNumber), "got %v", err)

	// Reserved extension block number
	in = stream(1, 1, stlBlockBytes(t, g, 1, 0xf0, []byte("a")))
	_, err = read(in)
	assert.True(t, errors.Is(err, ErrSTLInvalidExtensionBlockNumber), "got %v", err)

	// A non-zero first extension block number is accepted; ordering by EBN still
	// gives the intended text.
	in = stream(2, 1,
		stlBlockBytes(t, g, 1, 1, []byte("a")),
		stlBlockBytes(t, g, 1, 0xff, []byte("b")),
	)
	s, err := read(in)
	assert.NoError(t, err)
	assert.Equal(t, "ab", s.Items[0].Lines[0].String())

	// Blocks stored out of order are concatenated in extension block number order
	in = stream(3, 1,
		stlBlockBytes(t, g, 1, 1, []byte("b")),
		stlBlockBytes(t, g, 1, 0, []byte("a")),
		stlBlockBytes(t, g, 1, 0xff, []byte("c")),
	)
	s, err = read(in)
	assert.NoError(t, err)
	assert.Equal(t, "abc", s.Items[0].Lines[0].String())
}

func TestSTLReadExtensionBlockTextAndTiming(t *testing.T) {
	g := &gsiBlock{framerate: 25, displayStandardCode: stlDisplayStandardCodeOpenSubtitling, maximumNumberOfDisplayableRows: 23}

	// Two blocks forming one subtitle. Timing, group and position are taken from the
	// first block only.
	first := stlBlockBytes(t, g, 1, 0, []byte("hello "))
	second := stlBlockBytes(t, g, 1, 0xff, []byte("world"))
	first[13] = 7 // vertical position
	in := stlGSIBytes(2, 1)
	in = append(in, first...)
	in = append(in, second...)

	s, err := ReadFromSTL(bytes.NewReader(in), STLOptions{})
	assert.NoError(t, err)
	assert.Len(t, s.Items, 1)
	assert.Equal(t, "hello world", s.Items[0].Lines[0].Items[0].Text)
	assert.Equal(t, 7, s.Items[0].InlineStyle.STLPosition.VerticalPosition)
}

func TestSTLTooManyExtensionBlocks(t *testing.T) {
	// A subtitle needing more than 241 blocks is rejected with a clear error.
	var maxBlocks = extensionBlockNumberMax + 2
	var text = strings.Repeat("a", maxBlocks*stlTextSize+1)
	i := &Item{EndAt: 2 * time.Second, Lines: []Line{{Items: []LineItem{{Text: text}}}}, StartAt: time.Second}
	_, err := newTTIBlocks(i, 1, stlDisplayStandardCodeOpenSubtitling)
	assert.True(t, errors.Is(err, ErrSTLTooManyExtensionBlocks), "got %v", err)

	// The largest fitting text fills exactly the maximum number of blocks.
	text = strings.Repeat("a", maxBlocks*stlTextSize)
	i = &Item{EndAt: 2 * time.Second, Lines: []Line{{Items: []LineItem{{Text: text}}}}, StartAt: time.Second}
	blocks, err := newTTIBlocks(i, 1, stlDisplayStandardCodeOpenSubtitling)
	assert.NoError(t, err)
	assert.Len(t, blocks, maxBlocks)
	assert.Equal(t, 0, blocks[0].extensionBlockNumber)
	assert.Equal(t, extensionBlockNumberMax, blocks[len(blocks)-2].extensionBlockNumber)
	assert.Equal(t, extensionBlockNumberLast, blocks[len(blocks)-1].extensionBlockNumber)
}

func TestSTLInvalidSubtitleNumber(t *testing.T) {
	i := &Item{EndAt: 2 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "a"}}}}, StartAt: time.Second}
	_, err := newTTIBlocks(i, 0x10000, stlDisplayStandardCodeOpenSubtitling)
	assert.True(t, errors.Is(err, ErrSTLInvalidSubtitleNumber), "got %v", err)
}

func TestSTLWriteTotalsMixed(t *testing.T) {
	// Subtitles with one and several blocks are counted correctly in the GSI block.
	long := strings.Repeat("a", 3*stlTextSize)
	s := NewSubtitles()
	s.Metadata = &Metadata{Framerate: 25, STLDisplayStandardCode: stlDisplayStandardCodeOpenSubtitling}
	s.Items = []*Item{
		{EndAt: time.Second, Lines: []Line{{Items: []LineItem{{Text: "one"}}}}, StartAt: 0},
		{EndAt: 3 * time.Second, Lines: []Line{{Items: []LineItem{{Text: long}}}}, StartAt: 2 * time.Second},
		{EndAt: 5 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "two"}}}}, StartAt: 4 * time.Second},
	}

	var w = &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))
	b := w.Bytes()

	// The long subtitle needs exactly 3 blocks, so 1 + 3 + 1 = 5 total.
	assert.Equal(t, "00005", string(b[238:243]), "GSI total number of TTI blocks")
	assert.Equal(t, "00003", string(b[243:248]), "GSI total number of subtitles")
	assert.Len(t, b, stlBlockSizeGSI+5*stlBlockSizeTTI)
}
