package twentyfour_test

import (
	"errors"
	"strings"
	"testing"

	. "tsumegolang/internal/twentyfour"
)

var testDeck = NewCardRange(1, 13)

func TestParseCardRange(t *testing.T) {
	testCases := []struct {
		name     string
		spec     string
		min, max int
	}{
		{name: "a single card", spec: "7", min: 7, max: 7},
		{name: "a range", spec: "6-8", min: 6, max: 8},
		{name: "a range of one", spec: "4-4", min: 4, max: 4},
		{name: "the wildcard covers the deck", spec: "*", min: 1, max: 13},
		{name: "two digits", spec: "10-13", min: 10, max: 13},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cards, err := ParseCardRange(tc.spec, testDeck)
			if err != nil {
				t.Fatalf("ParseCardRange(%q) returned %v, want a range", tc.spec, err)
			}

			if cards.Min() != tc.min || cards.Max() != tc.max {
				t.Errorf("ParseCardRange(%q) is %s, want %d-%d", tc.spec, cards, tc.min, tc.max)
			}
		})
	}
}

func TestParseCardRangeErrors(t *testing.T) {
	testCases := []struct {
		name string
		spec string
	}{
		{name: "empty", spec: ""},
		{name: "not a number", spec: "king"},
		{name: "a partial range", spec: "6-"},
		{name: "two dashes", spec: "1-2-3"},
		{name: "zero is below the lowest card", spec: "0"},
		{name: "a range starting at zero", spec: "0-5"},
		{name: "backwards, so it covers nothing", spec: "8-6"},
		{name: "a wildcard inside a range", spec: "1-*"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			cards, err := ParseCardRange(tc.spec, testDeck)
			if err == nil {
				t.Fatalf("ParseCardRange(%q) returned %s, want an error", tc.spec, cards)
			}

			if !errors.Is(err, ErrInvalidCardRange) {
				t.Errorf("ParseCardRange(%q) returned %v, want an ErrInvalidCardRange", tc.spec, err)
			}
		})
	}
}

func TestParseSearchParams(t *testing.T) {
	testCases := []struct {
		name string
		spec string
		want [4][2]int
	}{
		{
			name: "four cards",
			spec: "1 2 3 4",
			want: [4][2]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}},
		},
		{
			name: "ranges and a wildcard",
			spec: "6-8 1 * 4",
			want: [4][2]int{{6, 8}, {1, 1}, {1, 13}, {4, 4}},
		},
		{
			name: "every slot a range",
			spec: "2-4 2-4 2-4 2-4",
			want: [4][2]int{{2, 4}, {2, 4}, {2, 4}, {2, 4}},
		},
		{
			name: "extra spaces are separators like any other",
			spec: "  1   2  3 4 ",
			want: [4][2]int{{1, 1}, {2, 2}, {3, 3}, {4, 4}},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			params, err := ParseSearchParams(tc.spec, testDeck)
			if err != nil {
				t.Fatalf("ParseSearchParams(%q) returned %v, want params", tc.spec, err)
			}

			for i, cards := range params.Ranges {
				if cards.Min() != tc.want[i][0] || cards.Max() != tc.want[i][1] {
					t.Errorf("ParseSearchParams(%q) slot %d is %s, want %d-%d",
						tc.spec, i+1, cards, tc.want[i][0], tc.want[i][1])
				}
			}
		})
	}
}

func TestParseSearchParamsErrors(t *testing.T) {
	testCases := []struct {
		name string
		spec string
	}{
		{name: "empty", spec: ""},
		{name: "three slots", spec: "1 2 3"},
		{name: "five slots", spec: "1 2 3 4 5"},
		{name: "a bad slot", spec: "1 2 3 king"},
		{name: "a backwards range in the last slot", spec: "1 2 3 8-6"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseSearchParams(tc.spec, testDeck); !errors.Is(err, ErrInvalidHandSpec) {
				t.Errorf("ParseSearchParams(%q) returned %v, want an ErrInvalidHandSpec", tc.spec, err)
			}
		})
	}
}

// TestParseSearchParamsErrorNamesTheSlot covers that an error points at the slot that
// caused it, since four slots on one line are otherwise hard to pick apart.
func TestParseSearchParamsErrorNamesTheSlot(t *testing.T) {
	_, err := ParseSearchParams("1 2 king 4", testDeck)
	if err == nil {
		t.Fatal("ParseSearchParams returned no error for a bad slot")
	}

	if !errors.Is(err, ErrInvalidCardRange) {
		t.Errorf("error %v does not unwrap to ErrInvalidCardRange", err)
	}

	for _, want := range []string{"slot 3", `"king"`} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %s", err, want)
		}
	}
}

func TestParseDeck(t *testing.T) {
	deck, err := ParseDeck("1-13")
	if err != nil {
		t.Fatalf("ParseDeck returned %v, want a range", err)
	}
	if deck.Min() != 1 || deck.Max() != 13 {
		t.Errorf("ParseDeck is %s, want 1-13", deck)
	}

	// The deck is what the wildcard stands for, so it cannot be the wildcard itself.
	if _, err := ParseDeck(Wildcard); !errors.Is(err, ErrInvalidCardRange) {
		t.Errorf("ParseDeck(%q) returned %v, want an ErrInvalidCardRange", Wildcard, err)
	}
}
