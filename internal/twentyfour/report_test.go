package twentyfour_test

import (
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	. "tsumegolang/internal/twentyfour"
)

// reportFor searches the given specs and gathers them, the way the command does.
func reportFor(t *testing.T, specs ...string) Report {
	t.Helper()

	params := make([]SearchParams, 0, len(specs))
	for _, spec := range specs {
		p, err := ParseSearchParams(spec, testDeck)
		if err != nil {
			t.Fatalf("ParseSearchParams(%q) returned %v", spec, err)
		}

		params = append(params, p)
	}

	return NewReport(specs, testDeck, SearchHands(params...))
}

func TestNewReport(t *testing.T) {
	report := reportFor(t, "1 1 4 6")

	if report.Target != Target {
		t.Errorf("report target is %d, want %d", report.Target, Target)
	}
	if report.Deck != testDeck.String() {
		t.Errorf("report deck is %q, want %q", report.Deck, testDeck.String())
	}
	if !slices.Equal(report.Searched, []string{"1 1 4 6"}) {
		t.Errorf("report searched %v, want the spec it was given", report.Searched)
	}
	if report.HandCount != 1 || report.SolvableCount != 1 {
		t.Errorf("report counts are %d hands and %d solvable, want 1 and 1",
			report.HandCount, report.SolvableCount)
	}

	if len(report.Hands) != 1 {
		t.Fatalf("report holds %d hands, want 1", len(report.Hands))
	}

	hand := report.Hands[0]
	if !slices.Equal(hand.Cards, []int{1, 1, 4, 6}) {
		t.Errorf("hand cards are %v, want [1 1 4 6]", hand.Cards)
	}
	if hand.Count != len(hand.Solutions) {
		t.Errorf("hand count is %d but it lists %d solutions", hand.Count, len(hand.Solutions))
	}
	if !slices.Contains(hand.Solutions, "1*1*4*6") {
		t.Errorf("solutions %v do not include 1*1*4*6", hand.Solutions)
	}
}

// TestNewReportCollapsesReorderings covers that a hand appears once with its cards in
// order, however many orderings of it the ranges happened to generate.
func TestNewReportCollapsesReorderings(t *testing.T) {
	// 1-2 in the first two slots generates {1 1 4 6}, {1 2 4 6}, {2 1 4 6} and
	// {2 2 4 6}: four hands, three distinct sets of cards.
	report := reportFor(t, "1-2 1-2 4 6")

	want := [][]int{
		{1, 1, 4, 6},
		{1, 2, 4, 6},
		{2, 2, 4, 6},
	}

	if report.HandCount != len(want) {
		t.Fatalf("report holds %d hands, want %d", report.HandCount, len(want))
	}

	for i, hand := range report.Hands {
		if !slices.Equal(hand.Cards, want[i]) {
			t.Errorf("hand %d is %v, want %v", i, hand.Cards, want[i])
		}
	}
}

// TestNewReportSortsHands covers that two runs over the same ranges write the same
// file, whatever order the hands were generated or merged in.
func TestNewReportSortsHands(t *testing.T) {
	report := reportFor(t, "1-3 1-3 4 6")

	cards := make([][]int, 0, len(report.Hands))
	for _, hand := range report.Hands {
		cards = append(cards, hand.Cards)
	}

	if !slices.IsSortedFunc(cards, slices.Compare) {
		t.Errorf("hands came out as %v, want them in card order", cards)
	}

	// Reaching the same hands by a different route has to produce the same entries:
	// {3 3 4 6} is already covered by the wider spec, so searching it first only
	// changes the order the hands are generated and merged in.
	merged := reportFor(t, "3 3 4 6", "1-3 1-3 4 6")
	if !slices.EqualFunc(report.Hands, merged.Hands, func(a, b HandReport) bool {
		return slices.Equal(a.Cards, b.Cards) && slices.Equal(a.Solutions, b.Solutions)
	}) {
		t.Errorf("merging the same hands in another order gave %d entries, want the %d of a single search",
			len(merged.Hands), len(report.Hands))
	}
}

// TestNewReportIncludesUnsolvableHands covers that a hand reaching nothing is still
// reported, so the file can be asked which hands are impossible.
func TestNewReportIncludesUnsolvableHands(t *testing.T) {
	report := reportFor(t, "1 1 1 1")

	if report.HandCount != 1 {
		t.Fatalf("report holds %d hands, want 1", report.HandCount)
	}
	if report.SolvableCount != 0 {
		t.Errorf("report counts %d solvable hands, want 0", report.SolvableCount)
	}

	hand := report.Hands[0]
	if hand.Count != 0 || len(hand.Solutions) != 0 {
		t.Errorf("hand %v reports %d solutions (%v), want none",
			hand.Cards, hand.Count, hand.Solutions)
	}
}

// TestNewReportDedupesRenderedSolutions covers that no hand lists the same text twice.
// Minimal parentheses are not injective — (1*4*6)/1 and 1*4*(6/1) are different trees
// with different canonical keys that render alike — so de-duplicating by key alone
// leaves visible duplicates in the file.
func TestNewReportDedupesRenderedSolutions(t *testing.T) {
	report := reportFor(t, "1 1 4 6")

	for _, hand := range report.Hands {
		seen := make(map[string]bool, len(hand.Solutions))
		for _, solution := range hand.Solutions {
			if seen[solution] {
				t.Errorf("hand %v lists %q more than once", hand.Cards, solution)
			}
			seen[solution] = true
		}

		if hand.Count != len(seen) {
			t.Errorf("hand %v counts %d solutions but lists %d distinct ones",
				hand.Cards, hand.Count, len(seen))
		}
	}
}

func TestReportYAML(t *testing.T) {
	report := reportFor(t, "1 1 4 6")

	document, err := report.YAML()
	if err != nil {
		t.Fatalf("YAML returned %v", err)
	}

	text := string(document)

	// Cards stay on one line, so a hand reads as a hand.
	if !strings.Contains(text, "cards: [1, 1, 4, 6]") {
		t.Errorf("document does not hold a flow-style cards line:\n%s", firstLines(text, 12))
	}

	// Two-space indent, not the four yaml.v3 writes by default.
	if !strings.Contains(text, "\nsearched:\n  - 1 1 4 6\n") {
		t.Errorf("document is not two-space indented:\n%s", firstLines(text, 12))
	}

	var round Report
	if err := yaml.Unmarshal(document, &round); err != nil {
		t.Fatalf("the document does not parse back: %v", err)
	}

	if round.Target != report.Target || round.HandCount != report.HandCount {
		t.Errorf("round trip gave target %d and %d hands, want %d and %d",
			round.Target, round.HandCount, report.Target, report.HandCount)
	}
	if !slices.Equal(round.Hands[0].Solutions, report.Hands[0].Solutions) {
		t.Errorf("round trip changed the solutions of %v", round.Hands[0].Cards)
	}
}

// TestReportYAMLEmptySearch covers that an empty search is still a readable document:
// an empty list rather than a null.
func TestReportYAMLEmptySearch(t *testing.T) {
	report := NewReport(nil, testDeck, SearchHands())

	document, err := report.YAML()
	if err != nil {
		t.Fatalf("YAML returned %v", err)
	}

	text := string(document)
	for _, want := range []string{"hands: []", "searched: []", "hand_count: 0"} {
		if !strings.Contains(text, want) {
			t.Errorf("document does not hold %q:\n%s", want, text)
		}
	}
}

func firstLines(text string, n int) string {
	lines := strings.SplitN(text, "\n", n+1)
	if len(lines) > n {
		lines = lines[:n]
	}

	return strings.Join(lines, "\n")
}
