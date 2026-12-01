package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"tsumegolang/internal/twentyfour"
)

// handSpecs collects a repeatable -hand flag.
type handSpecs []string

func (h *handSpecs) String() string {
	return strings.Join(*h, ", ")
}

func (h *handSpecs) Set(value string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("a hand cannot be empty")
	}

	*h = append(*h, value)

	return nil
}

var (
	flagHands handSpecs
	flagDeck  = flag.String("deck", "1-13", "bounds of the deck, which * in a hand stands for")
	flagOut   = flag.String("out", "solutions.yaml", "file to write the report to, or - for standard output")
)

func init() {
	flag.Var(&flagHands, "hand", "hands to search, as four slots: a card (7), a range (6-8), or * for any card. Repeat to search more")

	flag.Usage = func() {
		out := flag.CommandLine.Output()

		fmt.Fprintf(out, "Usage of %s:\n", os.Args[0])
		flag.PrintDefaults()
		fmt.Fprint(out, `
A hand is four slots separated by spaces, each a card, an inclusive range, or *:

  twentyfour -hand "6-8 1 * 4" -hand "2-4 2-4 2-4 2-4"

Repeating -hand searches the union of the two, and a hand covered by both is
reported once. Hands that are reorderings of one another reach the same solutions,
so they collapse into a single entry with its cards in order.
`)
	}
}

func main() {
	flag.Parse()

	if err := run(); err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func run() error {
	if len(flagHands) == 0 {
		return fmt.Errorf(`no hands to search: pass at least one -hand, such as -hand "6-8 1 * 4"`)
	}

	deck, err := twentyfour.ParseDeck(*flagDeck)
	if err != nil {
		return fmt.Errorf("reading -deck: %w", err)
	}

	// Parsing every hand before searching any means an unrunnable set costs
	// milliseconds rather than a search.
	params := make([]twentyfour.SearchParams, 0, len(flagHands))
	for _, spec := range flagHands {
		p, err := twentyfour.ParseSearchParams(spec, deck)
		if err != nil {
			return fmt.Errorf("reading -hand: %w", err)
		}

		params = append(params, p)
	}

	report := twentyfour.NewReport(flagHands, deck, twentyfour.SearchHands(params...))

	document, err := report.YAML()
	if err != nil {
		return err
	}

	if err := write(*flagOut, document); err != nil {
		return err
	}

	fmt.Fprintf(os.Stderr, "Searched %d hands, %d of which reach %d.\n",
		report.HandCount, report.SolvableCount, report.Target)

	return nil
}

// write sends the report to a file, or to standard output for -out -.
func write(name string, document []byte) error {
	if name == "-" {
		if _, err := os.Stdout.Write(document); err != nil {
			return fmt.Errorf("writing to standard output: %w", err)
		}

		return nil
	}

	if err := os.WriteFile(name, document, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", name, err)
	}

	return nil
}
