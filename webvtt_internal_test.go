package astisub

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseTextWebVTT(t *testing.T) {

	t.Run("When both voice tags are available", func(t *testing.T) {
		testData := `<v Bob>Correct tag</v>`

		s := parseTextWebVTT(testData, &StyleAttributes{})
		assert.Equal(t, "Bob", s.VoiceName)
		assert.Equal(t, 1, len(s.Items))
		assert.Equal(t, "Correct tag", s.Items[0].Text)
	})

	t.Run("When there is no end tag", func(t *testing.T) {
		testData := `<v Bob>Text without end tag`

		s := parseTextWebVTT(testData, &StyleAttributes{})
		assert.Equal(t, "Bob", s.VoiceName)
		assert.Equal(t, 1, len(s.Items))
		assert.Equal(t, "Text without end tag", s.Items[0].Text)
	})

	t.Run("When the end tag is correct", func(t *testing.T) {
		testData := `<v Bob>Incorrect end tag</vi>`

		s := parseTextWebVTT(testData, &StyleAttributes{})
		assert.Equal(t, "Bob", s.VoiceName)
		assert.Equal(t, 1, len(s.Items))
		assert.Equal(t, "Incorrect end tag", s.Items[0].Text)
	})

	t.Run("When inline timestamps are included", func(t *testing.T) {
		testData := `<00:01:01.000>With inline <00:01:02.000>timestamps`

		s := parseTextWebVTT(testData, &StyleAttributes{})
		assert.Equal(t, 2, len(s.Items))
		assert.Equal(t, "With inline ", s.Items[0].Text)
		assert.Equal(t, time.Minute+time.Second, s.Items[0].StartAt)
		assert.Equal(t, "timestamps", s.Items[1].Text)
		assert.Equal(t, time.Minute+2*time.Second, s.Items[1].StartAt)
	})

	t.Run("When inline timestamps together", func(t *testing.T) {
		testData := `<00:01:01.000><00:01:02.000>With timestamp tags together`

		s := parseTextWebVTT(testData, &StyleAttributes{})
		assert.Equal(t, 1, len(s.Items))
		assert.Equal(t, "With timestamp tags together", s.Items[0].Text)
		assert.Equal(t, time.Minute+2*time.Second, s.Items[0].StartAt)
	})

	t.Run("When inline timestamps is at end", func(t *testing.T) {
		testData := `With end timestamp<00:01:02.000>`

		s := parseTextWebVTT(testData, &StyleAttributes{})
		assert.Equal(t, 1, len(s.Items))
		assert.Equal(t, "With end timestamp", s.Items[0].Text)
		assert.Equal(t, time.Duration(0), s.Items[0].StartAt)
	})
}

func TestTimestampMap(t *testing.T) {
	for i, c := range []struct {
		line           string
		expectedOffset time.Duration
		expectError    bool
	}{
		{
			line:           "X-TIMESTAMP-MAP=LOCAL:00:00:00.000,MPEGTS:180000",
			expectedOffset: 2 * time.Second,
		},
		{
			line:           "X-TIMESTAMP-MAP=LOCAL:00:00:00.500,MPEGTS:180000",
			expectedOffset: 1500 * time.Millisecond,
		},
		{
			line:           "X-TIMESTAMP-MAP=LOCAL:00:00:00.000,MPEGTS:135000",
			expectedOffset: 1500 * time.Millisecond,
		},
		{
			line:           "X-TIMESTAMP-MAP=LOCAL:00:00:00.000,MPEGTS:324090000",
			expectedOffset: time.Hour + time.Second,
		},
		{
			line:        "X-TIMESTAMP-MAP=MPEGTS:foo, LOCAL:00:00:00.000",
			expectError: true,
		},
		{
			line:        "X-TIMESTAMP-MAP=MPEGTS:180000,LOCAL:bar",
			expectError: true,
		},
		{
			line:        "X-TIMESTAMP-MAP=MPEGTS:180000,LOCAL",
			expectError: true,
		},
		{
			line:        "X-TIMESTAMP-MAP=MPEGTS,LOCAL:00:00:00.000",
			expectError: true,
		},
	} {
		t.Run(strconv.Itoa(i), func(t *testing.T) {
			timestampMap, err := parseWebVTTTimestampMap(c.line)
			assert.Equal(t, c.expectedOffset, timestampMap.Offset())
			if c.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, c.line, timestampMap.String())
			}
		})
	}
}

func TestCueVoiceSpanRegex(t *testing.T) {
	tests := []struct {
		give string
		want string
	}{
		{
			give: `<v 中文> this is the content</v>`,
			want: `中文`,
		},
		{
			give: `<v 中文> this is the content`,
			want: `中文`,
		},
		{
			give: `<v.abc 中文> this is the content</v>`,
			want: `中文`,
		},
		{
			give: `<v.jp 言語の> this is the content`,
			want: `言語の`,
		},
		{
			give: `<v.ko 언어> this is the content`,
			want: `언어`,
		},
		{
			give: `<v foo bar> this is the content`,
			want: `foo bar`,
		},
		{
			give: `<v هذا عربي> this is the content`,
			want: `هذا عربي`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			results := webVTTRegexpTag.FindStringSubmatch(tt.give)
			assert.True(t, len(results) == 5)
			assert.Equal(t, tt.want, results[4])
		})
	}
}

func TestLineWebVTTBytes(t *testing.T) {
	require.Equal(t, "<t1>1 <t2>2</t2> 3</t1>\n", string(Line{Items: []LineItem{
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "t1"},
			}},
			Text: "1 ",
		},
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "t1"},
				{Name: "t2"},
			}},
			Text: "2",
		},
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "t1"},
			}},
			Text: " 3",
		},
	}}.webVTTBytes()))
}

func TestWebVTTAdjacentColoredSegments(t *testing.T) {
	// Adjacent <c.red> and <c.blue> segments must not be merged: the first
	// segment is closed and the second one opened with its own classes.
	require.Equal(t, "<c.red>Red</c><c.blue>Blue</c>\n", string(Line{Items: []LineItem{
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "c", Classes: []string{"red"}},
			}},
			Text: "Red",
		},
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "c", Classes: []string{"blue"}},
			}},
			Text: "Blue",
		},
	}}.webVTTBytes()))
}

func TestWebVTTSharedOuterTagContinuity(t *testing.T) {
	// Two adjacent colored segments under the same bold outer tag: <b> stays
	// open across both segments, only the inner color tag is switched.
	require.Equal(t, "<b><c.red>red</c><c.blue>blue</c></b>\n", string(Line{Items: []LineItem{
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "b"},
				{Name: "c", Classes: []string{"red"}},
			}},
			Text: "red",
		},
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "b"},
				{Name: "c", Classes: []string{"blue"}},
			}},
			Text: "blue",
		},
	}}.webVTTBytes()))
}

func TestWebVTTTagStackAnnotationChange(t *testing.T) {
	// Same tag name but a different annotation must close/reopen the segment.
	require.Equal(t, "<lang en>one</lang><lang fr>two</lang>\n", string(Line{Items: []LineItem{
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "lang", Annotation: "en"},
			}},
			Text: "one",
		},
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "lang", Annotation: "fr"},
			}},
			Text: "two",
		},
	}}.webVTTBytes()))
}

func TestWebVTTEndTagBalanceWithEmptyAndBrokenSegments(t *testing.T) {
	// An empty segment must not produce invalid closing tags or shift the
	// nesting of the surrounding styled segments.
	require.Equal(t, "<b><c.red>a</c></b><b><c.blue>c</c></b>\n", string(Line{Items: []LineItem{
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "b"},
				{Name: "c", Classes: []string{"red"}},
			}},
			Text: "a",
		},
		{
			InlineStyle: &StyleAttributes{},
			Text:        "",
		},
		{
			InlineStyle: &StyleAttributes{WebVTTTags: []WebVTTTag{
				{Name: "b"},
				{Name: "c", Classes: []string{"blue"}},
			}},
			Text: "c",
		},
	}}.webVTTBytes()))

	// A nil inline style (e.g. an item built without tags) must not panic and
	// must simply emit the text on its own.
	require.Equal(t, "plain\n", string(Line{Items: []LineItem{
		{Text: "plain"},
	}}.webVTTBytes()))

	// Broken markup with unclosed tags must still parse and serialize without
	// emitting unmatched closing tags: every emitted end tag closes a tag that
	// was actually opened.
	s := parseTextWebVTT(`<c.red><i>broken <c.blue>nested`, &StyleAttributes{})
	var buf []byte
	for idx := range s.Items {
		var previous, next *LineItem
		if idx > 0 {
			previous = &s.Items[idx-1]
		}
		if idx < len(s.Items)-1 {
			next = &s.Items[idx+1]
		}
		buf = append(buf, s.Items[idx].webVTTBytes(previous, next)...)
	}
	out := string(buf)
	assert.Equal(t, "<c.red><i>broken <c.blue>nested</c></i></c>", out)
	assert.Equal(t, strings.Count(out, "<"), strings.Count(out, ">"))
	assert.Equal(t, strings.Count(out, "</"), countOpeningTags(out))
}

// countOpeningTags counts WebVTT start tags in s, i.e. '<' not followed by '/'
// or a digit (inline timestamps such as <00:01:01.000> are not tags).
func countOpeningTags(s string) int {
	var n int
	for {
		idx := strings.Index(s, "<")
		if idx < 0 {
			return n
		}
		if idx+1 < len(s) && s[idx+1] != '/' && !(s[idx+1] >= '0' && s[idx+1] <= '9') {
			n++
		}
		s = s[idx+1:]
	}
}

func TestWebVTTCommonTagPrefix(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b []WebVTTTag
		want int
	}{
		{
			name: "identical stacks",
			a:    []WebVTTTag{{Name: "b"}, {Name: "c", Classes: []string{"red"}}},
			b:    []WebVTTTag{{Name: "b"}, {Name: "c", Classes: []string{"red"}}},
			want: 2,
		},
		{
			name: "same outer tag, different classes",
			a:    []WebVTTTag{{Name: "b"}, {Name: "c", Classes: []string{"red"}}},
			b:    []WebVTTTag{{Name: "b"}, {Name: "c", Classes: []string{"blue"}}},
			want: 1,
		},
		{
			name: "different annotation",
			a:    []WebVTTTag{{Name: "lang", Annotation: "en"}},
			b:    []WebVTTTag{{Name: "lang", Annotation: "fr"}},
			want: 0,
		},
		{
			name: "different class count",
			a:    []WebVTTTag{{Name: "c", Classes: []string{"yellow", "bg_blue"}}},
			b:    []WebVTTTag{{Name: "c", Classes: []string{"yellow"}}},
			want: 0,
		},
		{
			name: "one empty stack",
			a:    []WebVTTTag{{Name: "b"}},
			b:    nil,
			want: 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, webVTTCommonTagPrefix(tc.a, tc.b))
		})
	}
}
