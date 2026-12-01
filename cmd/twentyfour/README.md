# Twentyfour — solution search for the 24 game

Searches ranges of four-card hands for every distinct way to reach 24, and writes
what it finds as YAML.

```bash
go run ./cmd/twentyfour -hand "6-8 1 * 4" -hand "2-4 2-4 2-4 2-4" -out solutions.yaml
```

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `-hand` | — | hand to search; repeat to search more. Required |
| `-deck` | `1-13` | bounds of the deck, which `*` in a hand stands for |
| `-out` | `solutions.yaml` | file to write the report to, or `-` for standard output |

## Hand specifications

A hand is four slots separated by spaces. Each slot is one of:

| Slot | Covers |
| --- | --- |
| `7` | the card 7 |
| `6-8` | 6, 7 or 8 |
| `*` | every card in the deck |

So `6-8 1 * 4` covers 39 hands, 36 of them distinct once reorderings collapse, and
`2-4 2-4 2-4 2-4` covers 81 hands and 15 distinct ones.

Repeating `-hand` searches the union, and a hand covered by more than one of them is
searched once. Hands that are reorderings of one another reach the same solutions, so
they collapse into a single entry with its cards in order: `6-8 1 * 4` and
`* 1 6-8 4` produce the same report.

A specification that covers nothing is rejected rather than searched, so a typo such
as `8-6` or `king` fails before any work starts.

## Output

```yaml
target: 24
deck: 1-13
searched:
  - 1-2 1-2 4 6
hand_count: 3
solvable_count: 3
hands:
  - cards: [1, 1, 4, 6]
    count: 6
    solutions:
      - (1-1+4)*6
      - 1*1*4*6
      - 1-1+4*6
      - 1/(1/(4*6))
      - 4*(1-1+6)
      - 4/(1*1)*6
```

Every searched hand appears, including hands that reach nothing, so the file says
which hands are impossible rather than leaving them to be noticed as missing:

```bash
yq '.hands[] | select(.count == 0) | .cards' solutions.yaml
```

Other questions the shape is meant to answer:

```bash
# hands with only one way to reach 24
yq '.hands[] | select(.count == 1)' solutions.yaml

# hands containing a 13
yq '.hands[] | select(.cards | contains([13])) | .cards' solutions.yaml

# every solution that divides
yq '.hands[].solutions[] | select(test("/"))' solutions.yaml
```

## Cost

A hand takes about 4 ms to solve, and only distinct sets of cards are solved: `*` in
all four slots is 28,561 hands but 1,820 sets, so about 8 seconds.
