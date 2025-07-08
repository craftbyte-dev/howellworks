// Package cli is the howellworks command line: each command reads its words and options,
// runs, and writes to the output it is given, so that tests can drive it like a user.
package cli

import (
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/craftbyte-dev/howellworks/version"
)

// Version is the release this build is.
const Version = version.Number

// The exit codes every command uses.
const (
	OK       = 0
	Failed   = 1 // an input could not be read or a result could not be found
	Usage    = 2 // the command line could not be run
	Findings = 3 // the command ran and found something to look at
)

// env is what a command runs with.
type env struct {
	stdin          io.Reader
	stdout, stderr io.Writer
}

// usageError marks an error in how a command was called, which exits with Usage.
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usagef(format string, a ...any) error { return usageError{fmt.Sprintf(format, a...)} }

type command struct {
	summary string
	usage   string
	run     func(e env, words []string) error
}

var commands = map[string]command{}

func register(name string, c command) { commands[name] = c }

// Run runs one command line and returns its exit code.
func Run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	e := env{stdin: stdin, stdout: stdout, stderr: stderr}
	if len(argv) == 0 {
		fmt.Fprint(stderr, overview())
		return Usage
	}
	name, rest := argv[0], argv[1:]
	switch name {
	case "--version", "version":
		fmt.Fprintf(stdout, "howellworks %s\n", Version)
		return OK
	case "help", "--help", "-h":
		return help(e, rest)
	}
	c, ok := commands[name]
	if !ok {
		fmt.Fprintf(stderr, "howellworks: no command %q\n\n%s", name, overview())
		return Usage
	}
	err := c.run(e, rest)
	var ue usageError
	switch {
	case err == nil:
		return OK
	case errors.Is(err, errFindings):
		return Findings
	case errors.As(err, &ue):
		fmt.Fprintf(stderr, "howellworks %s: %s\nusage: %s\n", name, err, c.usage)
		return Usage
	}
	fmt.Fprintf(stderr, "howellworks %s: %s\n", name, err)
	return Failed
}

// errFindings is returned by a command that ran but found something wrong in what it read.
var errFindings = errors.New("findings")

func overview() string {
	var b strings.Builder
	b.WriteString("howellworks: scoring, movements and hand records for duplicate bridge\n\ncommands:\n")
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Fprintf(&b, "  %-10s %s\n", n, commands[n].summary)
	}
	b.WriteString("\nhowellworks help COMMAND shows a command's options, and howellworks help files\n")
	b.WriteString("describes every file it reads.\n")
	return b.String()
}

func help(e env, words []string) int {
	if len(words) == 0 {
		fmt.Fprint(e.stdout, overview())
		return OK
	}
	if words[0] == "files" {
		fmt.Fprint(e.stdout, fileGuide)
		return OK
	}
	c, ok := commands[words[0]]
	if !ok {
		fmt.Fprintf(e.stderr, "howellworks help: no command %q\n", words[0])
		return Usage
	}
	fmt.Fprintf(e.stdout, "%s\n\nusage: %s\n", c.summary, c.usage)
	return OK
}
