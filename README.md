# howellworks

Scoring and movements for duplicate bridge.

A club scorer has the same jobs every session: lay out a movement for however many pairs
turn up, print the guide cards, deal the boards, take in the travellers, matchpoint them,
and pin up the results with the hand records. howellworks does all of that from plain text
files, and adds the teams side: matches scored room against room, victory points and the
Swiss draw.

## What it does

- **Movements**: Mitchells for any number of tables, with the skip for an even number and
  an arrow switch to give one winner; Howells for any even number of pairs, sharing boards
  where no other layout exists; a missing pair as a sit out. Every movement is checked for
  clashes and repeated meetings, and its comparisons between pairs are counted.
- **Guide cards** for every table and every pair.
- **Travellers** in a plain text format, checked against the movement for missing,
  doubled and misplaced results and against the scoring table for wrong scores.
- **Pairs scoring** by matchpoints with Neuberg factoring for boards played fewer times,
  artificial scores such as A60/40, or by IMPs, either cross IMPs or against a Butler
  datum. Rankings per field or overall, personal score cards and frequency sheets.
- **Teams**: a match from its open and closed rooms, victory points on the WBF continuous
  scale, Swiss standings and a draw that never repeats a match.
- **Dealing** from a seed, to order on points, shape, losers and controls, or by deal
  number, written as PBN.
- **Hand records**: diagrams, hand evaluation, the double dummy table of a deal and its
  par, read from or written to PBN.
- **Output** as text, CSV, JSON or a web page.

## Building

howellworks needs Go 1.23 or later and nothing else.

    go build ./cmd/howellworks
    go test ./...

## Using it

    howellworks movement --mitchell 5 --boards 3 --cards all
    howellworks movement --howell 8 --rounds 7 --boards 3 --cards pairs
    howellworks deal --seed 20250617 --boards 1-15 --out boards.pbn
    howellworks session --mitchell 5 --boards 3 --names names.txt travellers.txt
    howellworks session --mitchell 5 --boards 3 --imps butler travellers.txt
    howellworks session --mitchell 5 --boards 3 --format html --pbn boards.pbn travellers.txt
    howellworks session --mitchell 5 --boards 3 --card 3NS --frequencies travellers.txt
    howellworks solve --write records.pbn boards.pbn
    howellworks match --home Harrogate --away Ripon match.txt
    howellworks swiss swiss.txt
    howellworks score 4SX E -2 --board 2
    howellworks imps 170 620
    howellworks vp --boards 16 25

`howellworks help COMMAND` lists a command's options and `howellworks help files`
describes every file it reads. Commands exit with 0 when all is
well, 1 when an input cannot be read, 2 for a command line that cannot be run and 3 when
they found something to look at, such as a traveller the movement does not expect.

## Travellers

One line for each time a board was played: the board, the north south and east west pair
numbers, the contract and declarer, the opening lead (or a dash) and the result. A score at
the end is checked against the scoring table.

    # board  ns  ew  contract  declarer  lead  result  score
    1  1 1  4S N HK =   420
    1  2 3  4S N -  +1
    2  1 3  3NTX E S5 -3
    3  2 5  pass
    4  3 1  A60/40

After an arrow switch, an east west pair sitting north south is written with its field:
`7 2EW 1NS 2H W - =`.

## Examples

`examples/club-night` is a five table Mitchell of fifteen boards with its hands, travellers
and pair names. `examples/teams` has a sixteen board match and three rounds of a Swiss, and
`examples/dealing` a spec for practice hands. CI runs every command over them.

## Accuracy

Scores follow the duplicate scoring table of the Laws, IMPs the standard scale and victory
points the WBF 2013 formula to two decimals. The double dummy solver is an exact search,
checked against plain minimax on thousands of random endings; whole deals take from a few
seconds to a few minutes, and a search can be given a limit on positions visited and
remembered.
