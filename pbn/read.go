// Package pbn reads and writes Portable Bridge Notation, the file format dealing machines,
// scoring programs and hand records share.
package pbn

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
)

// SyntaxError is a problem in a PBN file, with the line and column it was found at.
type SyntaxError struct {
	Line, Col int
	Msg       string
}

func (e *SyntaxError) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Line, e.Col, e.Msg)
}

// Tag is one tag pair, with the lines of its section if it has one, as the Auction and Play
// tags and the tables do.
type Tag struct {
	Name    string
	Value   string
	Section []string
	Line    int
}

// Game is one board of a PBN file: its tags in the order the file gave them.
type Game struct {
	Tags []Tag
}

// Get is a tag's value, or "" when the game has no such tag.
func (g Game) Get(name string) string {
	if t := g.find(name); t != nil {
		return t.Value
	}
	return ""
}

// Has reports whether the game has the tag at all.
func (g Game) Has(name string) bool { return g.find(name) != nil }

// Section is the lines that follow a tag.
func (g Game) Section(name string) []string {
	if t := g.find(name); t != nil {
		return t.Section
	}
	return nil
}

func (g *Game) find(name string) *Tag {
	for i := range g.Tags {
		if g.Tags[i].Name == name {
			return &g.Tags[i]
		}
	}
	return nil
}

// Set gives a tag a value, adding it at the end if the game does not have it yet.
func (g *Game) Set(name, value string) {
	if t := g.find(name); t != nil {
		t.Value = value
		return
	}
	g.Tags = append(g.Tags, Tag{Name: name, Value: value})
}

// Read parses every game in a PBN file. Games are separated by blank lines; lines starting
// with % are directives or comments; text in braces or after a semicolon is commentary and
// is skipped. A value of "#" repeats the value the previous game gave the same tag.
func Read(r io.Reader) ([]Game, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	var games []Game
	var cur *Game
	var prev map[string]string
	inComment := false
	commentLine := 0
	lineNo := 0
	finish := func() {
		if cur == nil {
			return
		}
		next := map[string]string{}
		for _, t := range cur.Tags {
			next[t.Name] = t.Value
		}
		prev = next
		games = append(games, *cur)
		cur = nil
	}
	for sc.Scan() {
		lineNo++
		line := strings.TrimRight(sc.Text(), " \t\r")
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		if inComment {
			end := strings.IndexByte(line, '}')
			if end < 0 {
				continue
			}
			inComment = false
			line = line[end+1:]
			if strings.TrimSpace(line) == "" {
				// the rest of a line that closes commentary is not a gap between games
				continue
			}
		}
		if strings.HasPrefix(line, "%") {
			continue
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			finish()
			continue
		}
		if trimmed[0] == '{' {
			if !strings.Contains(trimmed, "}") {
				inComment, commentLine = true, lineNo
			}
			continue
		}
		if trimmed[0] == ';' {
			continue
		}
		if trimmed[0] != '[' {
			if cur == nil || len(cur.Tags) == 0 {
				return nil, &SyntaxError{Line: lineNo, Col: 1, Msg: "text before the first tag"}
			}
			last := &cur.Tags[len(cur.Tags)-1]
			last.Section = append(last.Section, trimmed)
			continue
		}
		tag, err := parseTag(line, lineNo)
		if err != nil {
			return nil, err
		}
		if tag.Value == "#" {
			v, ok := prev[tag.Name]
			if !ok {
				return nil, &SyntaxError{Line: lineNo, Col: 1, Msg: fmt.Sprintf("%s repeats a value no earlier game gave", tag.Name)}
			}
			tag.Value = v
		}
		if cur == nil {
			cur = &Game{}
		}
		if first := cur.find(tag.Name); first != nil {
			return nil, &SyntaxError{Line: lineNo, Col: 2, Msg: fmt.Sprintf("tag %s given again, first on line %d", tag.Name, first.Line)}
		}
		cur.Tags = append(cur.Tags, tag)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if inComment {
		return nil, &SyntaxError{Line: commentLine, Col: 1, Msg: "commentary never closed"}
	}
	finish()
	return games, nil
}

// parseTag reads a line of the form [Name "value"]; the value may hold \" and \\.
func parseTag(line string, lineNo int) (Tag, error) {
	col := strings.IndexByte(line, '[') + 1
	fail := func(at int, msg string) (Tag, error) {
		return Tag{}, &SyntaxError{Line: lineNo, Col: at + 1, Msg: msg}
	}
	i := col
	for i < len(line) && line[i] == ' ' {
		i++
	}
	start := i
	for i < len(line) && (isNameByte(line[i])) {
		i++
	}
	if i == start {
		return fail(i, "a tag needs a name")
	}
	name := line[start:i]
	for i < len(line) && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != '"' {
		return fail(i, fmt.Sprintf("tag %s: want a quoted value", name))
	}
	i++
	var b strings.Builder
	for {
		if i >= len(line) {
			return fail(i, fmt.Sprintf("tag %s: value never closed", name))
		}
		c := line[i]
		if c == '\\' && i+1 < len(line) && (line[i+1] == '"' || line[i+1] == '\\') {
			b.WriteByte(line[i+1])
			i += 2
			continue
		}
		if c == '"' {
			i++
			break
		}
		b.WriteByte(c)
		i++
	}
	for i < len(line) && line[i] == ' ' {
		i++
	}
	if i >= len(line) || line[i] != ']' {
		return fail(i, fmt.Sprintf("tag %s: want ] after the value", name))
	}
	return Tag{Name: name, Value: b.String(), Line: lineNo}, nil
}

func isNameByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
}

// Board reads the board number, dealer, vulnerability and deal from a game's tags. The
// dealer and vulnerability default to the ones the board number gives.
func (g Game) Board() (bridge.Board, error) {
	t := g.find("Board")
	if t == nil {
		return bridge.Board{}, fmt.Errorf("game has no Board tag")
	}
	n, err := strconv.Atoi(strings.TrimSpace(t.Value))
	if err != nil || n < 1 {
		return bridge.Board{}, &SyntaxError{Line: t.Line, Col: 1, Msg: fmt.Sprintf("board %q is not a number from 1 up", t.Value)}
	}
	b := bridge.NewBoard(n, bridge.Deal{})
	if t := g.find("Dealer"); t != nil && t.Value != "" {
		seat, err := bridge.ParseSeat(t.Value)
		if err != nil {
			return bridge.Board{}, &SyntaxError{Line: t.Line, Col: 1, Msg: err.Error()}
		}
		b.Dealer = seat
	}
	if t := g.find("Vulnerable"); t != nil && t.Value != "" {
		v, err := bridge.ParseVulnerability(t.Value)
		if err != nil {
			return bridge.Board{}, &SyntaxError{Line: t.Line, Col: 1, Msg: err.Error()}
		}
		b.Vulnerability = v
	}
	if t := g.find("Deal"); t != nil && t.Value != "" {
		d, err := bridge.ParseDeal(t.Value)
		if err != nil {
			return bridge.Board{}, &SyntaxError{Line: t.Line, Col: 1, Msg: err.Error()}
		}
		b.Deal = d
	}
	return b, nil
}
