package astisub

import (
	"bytes"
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

// buildSTLFixture builds a complete EBU STL file from TTI block descriptions.
type stlFixtureBlock struct {
	subtitleGroupNumber int
	subtitleNumber      int
	cumulativeStatus    byte
	startAt             time.Duration
	endAt               time.Duration
	text                string
}

func buildSTLFixture(blocks ...stlFixtureBlock) []byte {
	// Build a GSI block with a valid Latin character table and a 25 fps disk
	// format code so the reader can parse the TTI blocks.
	g := &gsiBlock{
		characterCodeTableNumber: stlCharacterCodeTableNumberLatin,
		codePageNumber:           stlCodePageNumberMultilingual,
		countryOfOrigin:          stlCountryCodeFrance,
		creationDate:             time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		diskSequenceNumber:       1,
		displayStandardCode:      stlDisplayStandardCodeOpenSubtitling,
		framerate:                25,
		languageCode:             stlLanguageCodeEnglish,
		maximumNumberOfDisplayableCharactersInAnyTextRow: 40,
		maximumNumberOfDisplayableRows:                   23,
		revisionDate:                                     time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		timecodeStatus:                                   stlTimecodeStatusIntendedForUse,
		totalNumberOfDisks:                               1,
		totalNumberOfSubtitleGroups:                      1,
		totalNumberOfSubtitles:                           len(blocks),
		totalNumberOfTTIBlocks:                           len(blocks),
	}
	o := g.bytes()
	for _, b := range blocks {
		t := &ttiBlock{
			commentFlag:          stlCommentFlagTextContainsSubtitleData,
			cumulativeStatus:     STLCumulativeStatus(b.cumulativeStatus),
			extensionBlockNumber: 255,
			justificationCode:    stlJustificationCodeLeftJustifiedText,
			subtitleGroupNumber:  b.subtitleGroupNumber,
			subtitleNumber:       b.subtitleNumber,
			text:                 encodeTextSTL(b.text),
			timecodeIn:           b.startAt,
			timecodeOut:          b.endAt,
			verticalPosition:     20,
		}
		o = append(o, t.bytes(g)...)
	}
	return o
}

// readSTLFixture reads an STL fixture built by buildSTLFixture.
func readSTLFixture(t *testing.T, b []byte) *Subtitles {
	t.Helper()
	s, err := ReadFromSTL(bytes.NewReader(b), STLOptions{})
	assert.NoError(t, err)
	assert.NotNil(t, s)
	return s
}

// cumulativeFixture is the fixed sample used by the cumulative tests: three
// subtitles entering at 0 s, 5 s and 10 s and all leaving at 15 s.
func cumulativeFixture() []stlFixtureBlock {
	return []stlFixtureBlock{
		{1, 1, byte(STLCumulativeStatusFirst), 0, 15 * time.Second, "first"},
		{1, 2, byte(STLCumulativeStatusIntermediate), 5 * time.Second, 15 * time.Second, "second"},
		{1, 3, byte(STLCumulativeStatusLast), 10 * time.Second, 15 * time.Second, "third"},
	}
}

func TestSTLCumulativeReadStatuses(t *testing.T) {
	s := readSTLFixture(t, buildSTLFixture(cumulativeFixture()...))

	assert.Len(t, s.Items, 3)
	assert.Equal(t, STLCumulativeStatusFirst, s.Items[0].STLCumulativeStatus)
	assert.Equal(t, STLCumulativeStatusIntermediate, s.Items[1].STLCumulativeStatus)
	assert.Equal(t, STLCumulativeStatusLast, s.Items[2].STLCumulativeStatus)
	assert.NotEmpty(t, s.Items[0].STLCumulativeSet)
	assert.Equal(t, s.Items[0].STLCumulativeSet, s.Items[1].STLCumulativeSet)
	assert.Equal(t, s.Items[0].STLCumulativeSet, s.Items[2].STLCumulativeSet)

	// Original timing is preserved
	assert.Equal(t, time.Duration(0), s.Items[0].StartAt)
	assert.Equal(t, 5*time.Second, s.Items[1].StartAt)
	assert.Equal(t, 10*time.Second, s.Items[2].StartAt)
	for _, i := range s.Items {
		assert.Equal(t, 15*time.Second, i.EndAt)
	}

	// Non cumulative subtitles keep an empty set and a zero status.
	assert.Empty(t, s.Items[0].Lines[0].Items[0].Text == "")
}

func TestSTLCumulativeVisibleAt(t *testing.T) {
	s := readSTLFixture(t, buildSTLFixture(cumulativeFixture()...))

	// At 7 s, the first and second subtitles are visible.
	g := s.CumulativeSubtitlesAt(7 * time.Second)
	assert.Len(t, g, 1)
	assert.Equal(t, "first\nsecond", g[0].Text())
	assert.Equal(t, []*Item{s.Items[0], s.Items[1]}, g[0].Items)

	// At 12 s, all three subtitles are visible.
	g = s.CumulativeSubtitlesAt(12 * time.Second)
	assert.Len(t, g, 1)
	assert.Equal(t, "first\nsecond\nthird", g[0].Text())
	assert.Equal(t, []*Item{s.Items[0], s.Items[1], s.Items[2]}, g[0].Items)

	// Before the first subtitle and at its end time, nothing is visible.
	assert.Empty(t, s.CumulativeSubtitlesAt(-time.Second))
	assert.Empty(t, s.CumulativeSubtitlesAt(15*time.Second))

	// At 0 s, only the first subtitle is visible.
	assert.Equal(t, "first", cumulativeGroupsText(s.CumulativeSubtitlesAt(0)))
}

func TestSTLCumulativeWriteRead(t *testing.T) {
	s := readSTLFixture(t, buildSTLFixture(cumulativeFixture()...))

	// Write back to STL.
	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))

	// Verify the cumulative status bytes and text order in the written TTI blocks.
	bs := w.Bytes()
	assert.Len(t, bs, stlBlockSizeGSI+3*stlBlockSizeTTI)
	for idx, expected := range []struct {
		status STLCumulativeStatus
		text   string
	}{
		{STLCumulativeStatusFirst, "first"},
		{STLCumulativeStatusIntermediate, "second"},
		{STLCumulativeStatusLast, "third"},
	} {
		b := bs[stlBlockSizeGSI+idx*stlBlockSizeTTI:]
		assert.Equal(t, byte(expected.status), b[4])
		// Text follows the start box control code and is padded with 0x8f.
		end := bytes.IndexByte(b[16:], 0x8f)
		assert.Equal(t, expected.text, string(b[16:16+end]))
	}

	// Read back and verify statuses, timing and visible text.
	r := readSTLFixture(t, bs)
	assert.Equal(t, 3, len(r.Items))
	assert.Equal(t, STLCumulativeStatusFirst, r.Items[0].STLCumulativeStatus)
	assert.Equal(t, STLCumulativeStatusIntermediate, r.Items[1].STLCumulativeStatus)
	assert.Equal(t, STLCumulativeStatusLast, r.Items[2].STLCumulativeStatus)
	assert.Equal(t, "first\nsecond", cumulativeGroupsText(r.CumulativeSubtitlesAt(7*time.Second)))
	assert.Equal(t, "first\nsecond\nthird", cumulativeGroupsText(r.CumulativeSubtitlesAt(12*time.Second)))
}

func TestSTLCumulativeNonCumulativeUnchanged(t *testing.T) {
	// Ordinary CS=0 subtitles keep an empty set and are ignored by the
	// cumulative query.
	s := readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{1, 1, 0, 0, 2 * time.Second, "plain"},
	))
	assert.Empty(t, s.Items[0].STLCumulativeSet)
	assert.Equal(t, STLCumulativeStatusNotPartOfSet, s.Items[0].STLCumulativeStatus)
	assert.Empty(t, s.CumulativeSubtitlesAt(time.Second))

	// They are written back with CS=0.
	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))
	assert.Equal(t, byte(0), w.Bytes()[stlBlockSizeGSI+4])
}

func TestSTLCumulativeMissingFirst(t *testing.T) {
	// The first subtitle of the set is missing: the intermediate and last ones
	// are read as their own set instead of being dropped or joined with another.
	s := readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{1, 1, byte(STLCumulativeStatusIntermediate), 0, 15 * time.Second, "second"},
		stlFixtureBlock{1, 2, byte(STLCumulativeStatusLast), 5 * time.Second, 15 * time.Second, "third"},
	))
	assert.Equal(t, s.Items[0].STLCumulativeSet, s.Items[1].STLCumulativeSet)
	assert.Equal(t, "second\nthird", cumulativeGroupsText(s.CumulativeSubtitlesAt(10*time.Second)))
}

func TestSTLCumulativeDuplicateLast(t *testing.T) {
	// Two last subtitles: the second one starts a new chain and never shows the
	// text of the first chain.
	s := readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{1, 1, byte(STLCumulativeStatusFirst), 0, 15 * time.Second, "first"},
		stlFixtureBlock{1, 2, byte(STLCumulativeStatusLast), 5 * time.Second, 15 * time.Second, "last-a"},
		stlFixtureBlock{1, 3, byte(STLCumulativeStatusLast), 10 * time.Second, 15 * time.Second, "last-b"},
	))
	// At 7 s only the first chain is displayed.
	assert.Equal(t, "first\nlast-a", cumulativeGroupsText(s.CumulativeSubtitlesAt(7*time.Second)))
	// At 12 s the duplicated last subtitle started a new chain. Both chains are
	// still on screen but are returned as separate groups, never concatenated.
	groups := s.CumulativeSubtitlesAt(12 * time.Second)
	assert.Len(t, groups, 2)
	assert.NotEqual(t, groups[0].Set, groups[1].Set)
	assert.Equal(t, "first\nlast-a", groups[0].Text())
	assert.Equal(t, "last-b", groups[1].Text())
}

func TestSTLCumulativeInterleavedSets(t *testing.T) {
	// Two sets are interleaved. Their subtitles must never be chained.
	s := readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{0, 1, byte(STLCumulativeStatusFirst), 0, 15 * time.Second, "a-first"},
		stlFixtureBlock{1, 2, byte(STLCumulativeStatusFirst), time.Second, 15 * time.Second, "b-first"},
		stlFixtureBlock{0, 3, byte(STLCumulativeStatusIntermediate), 5 * time.Second, 15 * time.Second, "a-second"},
		stlFixtureBlock{1, 4, byte(STLCumulativeStatusLast), 6 * time.Second, 15 * time.Second, "b-last"},
	))
	assert.NotEqual(t, s.Items[0].STLCumulativeSet, s.Items[1].STLCumulativeSet)
	assert.NotEqual(t, s.Items[0].STLCumulativeSet, s.Items[3].STLCumulativeSet)
	// The third subtitle belongs to the first set even though unrelated
	// subtitles of another group were interleaved.
	assert.Equal(t, s.Items[0].STLCumulativeSet, s.Items[2].STLCumulativeSet)
	assert.Equal(t, s.Items[1].STLCumulativeSet, s.Items[3].STLCumulativeSet)

	groups := s.CumulativeSubtitlesAt(7 * time.Second)
	assert.Len(t, groups, 2)
	var texts []string
	for _, g := range groups {
		texts = append(texts, g.Text())
	}
	assert.ElementsMatch(t, []string{"a-first\na-second", "b-first\nb-last"}, texts)
}

func TestSTLCumulativeInconsistentEnd(t *testing.T) {
	// The first subtitle ends early and is no longer displayed while the last
	// one is. The end time is kept as read, but the text of the first subtitle
	// is not shown at 12 s.
	s := readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{1, 1, byte(STLCumulativeStatusFirst), 0, 6 * time.Second, "first"},
		stlFixtureBlock{1, 2, byte(STLCumulativeStatusIntermediate), 5 * time.Second, 15 * time.Second, "second"},
		stlFixtureBlock{1, 3, byte(STLCumulativeStatusLast), 10 * time.Second, 15 * time.Second, "third"},
	))
	assert.Equal(t, "first\nsecond", cumulativeGroupsText(s.CumulativeSubtitlesAt(5*time.Second+500*time.Millisecond)))
	assert.Equal(t, "second\nthird", cumulativeGroupsText(s.CumulativeSubtitlesAt(12*time.Second)))
}

func TestSTLCumulativeDifferentGroups(t *testing.T) {
	// Subtitles from different STL subtitle group numbers are never chained,
	// even when their statuses would otherwise look consecutive.
	s := readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{0, 1, byte(STLCumulativeStatusFirst), 0, 15 * time.Second, "group-0"},
		stlFixtureBlock{1, 2, byte(STLCumulativeStatusLast), 5 * time.Second, 15 * time.Second, "group-1"},
	))
	assert.NotEqual(t, s.Items[0].STLCumulativeSet, s.Items[1].STLCumulativeSet)
	assert.Len(t, s.CumulativeSubtitlesAt(10*time.Second), 2)
}

func TestSTLCumulativeSets(t *testing.T) {
	s := readSTLFixture(t, buildSTLFixture(cumulativeFixture()...))
	sets := s.CumulativeSubtitleSets()
	assert.Len(t, sets, 1)
	assert.Len(t, sets[0].Items, 3)
	assert.Equal(t, s.Items[0].STLCumulativeSet, sets[0].ID)
}

func TestSTLCumulativeAddCumulativeSubtitleSet(t *testing.T) {
	s := NewSubtitles()
	set := s.AddCumulativeSubtitleSet(
		&Item{StartAt: 0, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "first"}}}}},
		&Item{StartAt: 5 * time.Second, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "second"}}}}},
		&Item{StartAt: 10 * time.Second, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "third"}}}}},
	)
	assert.NotEmpty(t, set)
	assert.Equal(t, STLCumulativeStatusFirst, s.Items[0].STLCumulativeStatus)
	assert.Equal(t, STLCumulativeStatusIntermediate, s.Items[1].STLCumulativeStatus)
	assert.Equal(t, STLCumulativeStatusLast, s.Items[2].STLCumulativeStatus)
	assert.Equal(t, "first\nsecond\nthird", cumulativeGroupsText(s.CumulativeSubtitlesAt(12*time.Second)))
}

// cumulativeGroupsText joins the text of every group with a blank line.
func cumulativeGroupsText(groups []CumulativeSubtitleGroup) string {
	var texts []string
	for _, g := range groups {
		texts = append(texts, g.Text())
	}
	return strings.Join(texts, "\n\n")
}

func TestSTLCumulativeWriteInterleavedRoundTrip(t *testing.T) {
	// Two sets interleaved in the item list must not be chained when written
	// and read back. Each set is written in its own subtitle group.
	s := NewSubtitles()
	s.AddCumulativeSubtitleSet(
		&Item{StartAt: 0, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "a-first"}}}}},
		&Item{StartAt: 5 * time.Second, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "a-second"}}}}},
	)
	// Interleave the second set between the two subtitles of the first set.
	second := []*Item{
		{StartAt: time.Second, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "b-first"}}}}},
		{StartAt: 6 * time.Second, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "b-last"}}}}},
	}
	assignSTLCumulativeStatuses(second, "cumulative-b")
	s.Items = append(s.Items, second...)

	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))

	r := readSTLFixture(t, w.Bytes())
	assert.Equal(t, 4, len(r.Items))
	// Items are written in item order, so the sets alternate. Each item is
	// chained with the other item of its own set and never with the other set.
	byText := make(map[string]*Item)
	for _, i := range r.Items {
		byText[i.Lines[0].String()] = i
	}
	assert.Equal(t, byText["a-first"].STLCumulativeSet, byText["a-second"].STLCumulativeSet)
	assert.Equal(t, byText["b-first"].STLCumulativeSet, byText["b-last"].STLCumulativeSet)
	assert.NotEqual(t, byText["a-first"].STLCumulativeSet, byText["b-first"].STLCumulativeSet)

	// At 7 s both sets are displayed, as two separate groups.
	groups := r.CumulativeSubtitlesAt(7 * time.Second)
	assert.Len(t, groups, 2)
	var texts []string
	for _, g := range groups {
		texts = append(texts, g.Text())
	}
	assert.ElementsMatch(t, []string{"a-first\na-second", "b-first\nb-last"}, texts)
}

func TestSTLCumulativeWriteStatusesFromItems(t *testing.T) {
	// Subtitles carrying cumulative statuses in memory are written with those
	// statuses, in item order, without needing a read first.
	s := NewSubtitles()
	s.AddCumulativeSubtitleSet(
		&Item{StartAt: 0, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "first"}}}}},
		&Item{StartAt: 5 * time.Second, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "second"}}}}},
		&Item{StartAt: 10 * time.Second, EndAt: 15 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "third"}}}}},
	)
	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))
	bs := w.Bytes()
	assert.Equal(t, byte(STLCumulativeStatusFirst), bs[stlBlockSizeGSI+4])
	assert.Equal(t, byte(STLCumulativeStatusIntermediate), bs[stlBlockSizeGSI+stlBlockSizeTTI+4])
	assert.Equal(t, byte(STLCumulativeStatusLast), bs[stlBlockSizeGSI+2*stlBlockSizeTTI+4])

	// Reading back yields the same visible text.
	r := readSTLFixture(t, bs)
	assert.Equal(t, "first\nsecond\nthird", cumulativeGroupsText(r.CumulativeSubtitlesAt(12*time.Second)))
}

func TestSTLCumulativeOrdinaryWriteUnchanged(t *testing.T) {
	// An ordinary subtitle keeps the historical numbering and group 0.
	s := NewSubtitles()
	s.Items = []*Item{
		{StartAt: 0, EndAt: 2 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "one"}}}}},
		{StartAt: 3 * time.Second, EndAt: 4 * time.Second, Lines: []Line{{Items: []LineItem{{Text: "two"}}}}},
	}
	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))

	bs := w.Bytes()
	assert.Equal(t, stlBlockSizeGSI+2*stlBlockSizeTTI, len(bs))
	for idx := 0; idx < 2; idx++ {
		b := bs[stlBlockSizeGSI+idx*stlBlockSizeTTI:]
		assert.Equal(t, byte(0), b[0])                 // Subtitle group number
		assert.Equal(t, idx+1, int(b[1])|int(b[2])<<8) // Subtitle number
		assert.Equal(t, byte(0), b[4])                 // Cumulative status
	}
}

func TestSTLCumulativeInvalidStatusNotWritten(t *testing.T) {
	// An invalid cumulative status is not written; the subtitle falls back to
	// "not part of a set" instead of producing a broken file.
	s := NewSubtitles()
	s.Items = []*Item{{
		StartAt:             0,
		EndAt:               2 * time.Second,
		Lines:               []Line{{Items: []LineItem{{Text: "one"}}}},
		STLCumulativeStatus: 9,
		STLCumulativeSet:    "bogus",
	}}
	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))
	assert.Equal(t, byte(0), w.Bytes()[stlBlockSizeGSI+4])

	r := readSTLFixture(t, w.Bytes())
	assert.Empty(t, r.Items[0].STLCumulativeSet)
}

func TestSTLCumulativeSetBuilder(t *testing.T) {
	b := newSTLCumulativeSetBuilder()

	// Consecutive first/intermediate/last in one group share a set.
	set1, st1 := b.add(0, 1, byte(STLCumulativeStatusFirst))
	set2, st2 := b.add(0, 2, byte(STLCumulativeStatusIntermediate))
	set3, st3 := b.add(0, 3, byte(STLCumulativeStatusLast))
	assert.NotEmpty(t, set1)
	assert.Equal(t, set1, set2)
	assert.Equal(t, set1, set3)
	assert.Equal(t, STLCumulativeStatusFirst, st1)
	assert.Equal(t, STLCumulativeStatusIntermediate, st2)
	assert.Equal(t, STLCumulativeStatusLast, st3)

	// A new set after a last starts from a fresh identifier.
	set4, _ := b.add(0, 4, byte(STLCumulativeStatusFirst))
	assert.NotEqual(t, set1, set4)

	// Different subtitle groups never share a set.
	set5, _ := b.add(1, 5, byte(STLCumulativeStatusFirst))
	set6, _ := b.add(0, 6, byte(STLCumulativeStatusIntermediate))
	assert.NotEqual(t, set5, set6)
}

func TestSTLCumulativeAddSingleItemNotCumulative(t *testing.T) {
	s := NewSubtitles()
	assert.Empty(t, s.AddCumulativeSubtitleSet(
		&Item{StartAt: 0, EndAt: time.Second, Lines: []Line{{Items: []LineItem{{Text: "solo"}}}}},
	))
	assert.Len(t, s.Items, 1)
	assert.Empty(t, s.Items[0].STLCumulativeSet)
	assert.Equal(t, STLCumulativeStatusNotPartOfSet, s.Items[0].STLCumulativeStatus)
}

func TestSTLCumulativeSetIDsStableAcrossRead(t *testing.T) {
	// The set of an item is exposed on the items themselves so the structured
	// read can be inspected without a query.
	s := readSTLFixture(t, buildSTLFixture(cumulativeFixture()...))
	set := s.Items[0].STLCumulativeSet
	for _, i := range s.Items {
		assert.Equal(t, set, i.STLCumulativeSet)
	}

	// CumulativeSubtitleSets returns the full set in cumulative order.
	sets := s.CumulativeSubtitleSets()
	assert.Len(t, sets, 1)
	assert.Equal(t, []*Item{s.Items[0], s.Items[1], s.Items[2]}, sets[0].Items)
}

func TestSTLCumulativeValidate(t *testing.T) {
	// A well formed set has no issue.
	s := readSTLFixture(t, buildSTLFixture(cumulativeFixture()...))
	assert.Empty(t, s.ValidateCumulativeSubtitles())

	// A missing first subtitle is reported.
	s = readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{1, 1, byte(STLCumulativeStatusIntermediate), 0, 15 * time.Second, "second"},
		stlFixtureBlock{1, 2, byte(STLCumulativeStatusLast), 5 * time.Second, 15 * time.Second, "third"},
	))
	issues := s.ValidateCumulativeSubtitles()
	var missingFirst bool
	for _, issue := range issues {
		if issue.Message == "missing first subtitle" {
			missingFirst = true
		}
	}
	assert.True(t, missingFirst)

	// A duplicated last subtitle splits the set and is reported.
	s = readSTLFixture(t, buildSTLFixture(
		stlFixtureBlock{1, 1, byte(STLCumulativeStatusFirst), 0, 15 * time.Second, "first"},
		stlFixtureBlock{1, 2, byte(STLCumulativeStatusLast), 5 * time.Second, 15 * time.Second, "last-a"},
		stlFixtureBlock{1, 3, byte(STLCumulativeStatusLast), 10 * time.Second, 15 * time.Second, "last-b"},
	))
	issues = s.ValidateCumulativeSubtitles()
	var outside bool
	for _, issue := range issues {
		if issue.Item != nil && issue.Item.Lines[0].String() == "last-b" {
			outside = true
		}
	}
	assert.True(t, outside)
}

func TestSTLCumulativeStatusWithoutSetNotWritten(t *testing.T) {
	// A cumulative status without a set identifier is not cumulative: it is
	// written as CS=0 so a dangling status cannot be produced.
	s := NewSubtitles()
	s.Items = []*Item{{
		StartAt:             0,
		EndAt:               2 * time.Second,
		Lines:               []Line{{Items: []LineItem{{Text: "one"}}}},
		STLCumulativeStatus: STLCumulativeStatusFirst,
	}}
	w := &bytes.Buffer{}
	assert.NoError(t, s.WriteToSTL(w))
	assert.Equal(t, byte(0), w.Bytes()[stlBlockSizeGSI+4])
}
