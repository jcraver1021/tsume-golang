package twentyfour

import (
	"fmt"
	"strconv"
	"strings"
)

const Wildcard = "*"

// ParseCardRange reads one slot of a hand specification: a single card (7), an
// inclusive range (6-8), or the wildcard (*), which covers the whole deck.
func ParseCardRange(spec string, deck CardRange) (CardRange, error) {
	if spec == Wildcard {
		return deck, nil
	}

	bounds := strings.Split(spec, "-")
	if len(bounds) > 2 {
		return CardRange{}, fmt.Errorf("%w: %q has more than one dash", ErrInvalidCardRange, spec)
	}

	min, err := parseCard(spec, bounds[0])
	if err != nil {
		return CardRange{}, err
	}

	max := min
	if len(bounds) == 2 {
		if max, err = parseCard(spec, bounds[1]); err != nil {
			return CardRange{}, err
		}
	}

	if min > max {
		return CardRange{}, fmt.Errorf("%w: %q covers no cards", ErrInvalidCardRange, spec)
	}

	return NewCardRange(min, max), nil
}

// parseCard reads one bound
func parseCard(spec, bound string) (int, error) {
	card, err := strconv.Atoi(bound)
	if err != nil {
		return 0, fmt.Errorf("%w: %q is not a number or %s", ErrInvalidCardRange, spec, Wildcard)
	}
	if card < 1 {
		return 0, fmt.Errorf("%w: %q is below the lowest card, 1", ErrInvalidCardRange, spec)
	}

	return card, nil
}

// ParseSearchParams reads a whole hand specification
func ParseSearchParams(spec string, deck CardRange) (SearchParams, error) {
	slots := strings.Fields(spec)
	if len(slots) != len(HandRange{}) {
		return SearchParams{}, fmt.Errorf("%w: %q has %d slots, want %d",
			ErrInvalidHandSpec, spec, len(slots), len(HandRange{}))
	}

	var ranges HandRange
	for i, slot := range slots {
		cards, err := ParseCardRange(slot, deck)
		if err != nil {
			return SearchParams{}, fmt.Errorf("%w: slot %d of %q: %w", ErrInvalidHandSpec, i+1, spec, err)
		}

		ranges[i] = cards
	}

	return SearchParams{Ranges: ranges}, nil
}

// ParseDeck reads the deck's own bounds.
func ParseDeck(spec string) (CardRange, error) {
	if spec == Wildcard {
		return CardRange{}, fmt.Errorf("%w: %s has nothing to stand for in the deck itself",
			ErrInvalidCardRange, Wildcard)
	}

	return ParseCardRange(spec, CardRange{})
}
