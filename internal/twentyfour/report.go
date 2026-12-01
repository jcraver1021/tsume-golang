package twentyfour

import (
	"bytes"
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"
)

// Report is the record of a search, in the shape it is written out in.
type Report struct {
	Target        int          `yaml:"target"`
	Deck          string       `yaml:"deck"`
	Searched      []string     `yaml:"searched"`
	HandCount     int          `yaml:"hand_count"`
	SolvableCount int          `yaml:"solvable_count"`
	Hands         []HandReport `yaml:"hands"`
}

// HandReport is one hand and every distinct way it reaches the target.
type HandReport struct {
	Cards     []int    `yaml:"cards,flow"`
	Count     int      `yaml:"count"`
	Solutions []string `yaml:"solutions"`
}

// NewReport gathers a search into a report.
func NewReport(specs []string, deck CardRange, result SearchResult) Report {
	report := Report{
		Target:   Target,
		Deck:     deck.String(),
		Searched: slices.Clone(specs),
		Hands:    []HandReport{},
	}
	if report.Searched == nil {
		report.Searched = []string{}
	}

	seen := make(map[Hand]bool, result.Len())

	for hand := range result.Hands() {
		cards := hand
		slices.Sort(cards[:])

		if seen[cards] {
			continue
		}
		seen[cards] = true

		solutions, _ := result.Solutions(hand)

		rendered := make([]string, 0, len(solutions))
		for _, solution := range solutions {
			rendered = append(rendered, solution.Expr.String())
		}

		// Two solutions that differ structurally can still render as one string, so
		// sort and compact the rendered strings before counting them.
		slices.Sort(rendered)
		rendered = slices.Compact(rendered)

		report.Hands = append(report.Hands, HandReport{
			Cards:     slices.Clone(cards[:]),
			Count:     len(rendered),
			Solutions: rendered,
		})

		if len(rendered) > 0 {
			report.SolvableCount++
		}
	}

	slices.SortFunc(report.Hands, func(a, b HandReport) int {
		return slices.Compare(a.Cards, b.Cards)
	})

	report.HandCount = len(report.Hands)

	return report
}

// YAML renders the report, two-space indented rather than the four spaces yaml.v3
// writes by default.
func (r Report) YAML() ([]byte, error) {
	var out bytes.Buffer

	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)

	if err := encoder.Encode(r); err != nil {
		return nil, fmt.Errorf("encoding the report: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return nil, fmt.Errorf("closing the report: %w", err)
	}

	return out.Bytes(), nil
}
