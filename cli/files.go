package cli

// fileGuide describes every file howellworks reads, as "howellworks help files" shows it.
const fileGuide = `Files howellworks reads

Every file is plain text. Blank lines and lines starting with # are skipped, so a file can
carry its own notes. "-" in place of a file name reads standard input.

TRAVELLERS (session)
  One line for each time a board was played:
    board  ns  ew  contract  declarer  lead  result  [score]
    7      3   5   4S        N         HK    +1      650
  The lead may be "-". The result is "=", "+1", "-2" or the tricks taken. A score, when
  given, must be the one the contract earns on that board's vulnerability. A passed board
  is "7 3 5 pass" and an artificial score "7 3 5 A60/40", percentages to north south and
  east west. In a Mitchell the two numbers are a north south and an east west pair; after
  an arrow switch the pair sitting north south is written with its field, as "2EW".

NAMES (session --names)
  A pair and its players' names on each line:
    3NS Ayres and Brook
    5   Carter and Moss          (a Howell pair)

DEALING SPEC (deal --spec)
  One seat to a line, then its conditions separated by commas:
    north: hcp 15-17, balanced
    south: hearts 5+, hcp 8-
    east: shape 4-4-4-1, controls 3+, losers 7-
  Ranges are "15-17", "5+" or "8-". A deal is shuffled until every seat fits.

MATCH (match)
  One board to a line, the open room and the closed room separated by a bar:
    1  4S N =     |  4S N -1
    7  pass       |  1H S -1
  The home team sits north south in the open room and east west in the closed.

SWISS EVENT (swiss)
  The teams first, in seeding order, then a line for each match played:
    team Harrogate
    team Ripon
    1 Harrogate Ripon 15.00 5.00
    1 York bye
  Team names are single words. A bye scores 12 victory points.

PBN (show, eval, solve, session --pbn)
  Portable Bridge Notation, as dealing machines and other programs write it. The Board,
  Dealer, Vulnerable and Deal tags are read, and an OptimumResultTable when present saves
  solving the deal again. solve --write adds the table, OptimumScore and ParContract.
`
