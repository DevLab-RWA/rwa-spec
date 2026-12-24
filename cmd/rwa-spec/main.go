// Command rwa-spec checks the test vectors
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"

	rwaspec "github.com/devlab-rwa/rwa-spec"
	"github.com/devlab-rwa/rwa-spec/internal/vectorcheck"
)

const usage = `Usage: rwa-spec vectors verify [--dir DIR]

Recomputes every value in the test vectors. Without --dir it checks the vectors
built into this binary. With --dir it checks the copy in DIR and requires each
file to be identical to the built-in one.

Exit codes: 0 all checks passed, 1 a check failed, 2 wrong usage.
`

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help") {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if len(args) < 2 || args[0] != "vectors" || args[1] != "verify" {
		fmt.Fprint(stderr, usage)
		return 2
	}
	flags := flag.NewFlagSet("rwa-spec vectors verify", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() { fmt.Fprint(stderr, usage) }
	dir := flags.String("dir", "", "")
	if err := flags.Parse(args[2:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() > 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	released, err := fs.Sub(rwaspec.Files, "vectors")
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	vectors := released
	if *dir != "" {
		vectors = os.DirFS(*dir)
	}

	failed := 0
	for _, r := range vectorcheck.Verify(vectors) {
		if *dir != "" && !sameFile(released, vectors, r.File) {
			r.Errs = append(r.Errs, errors.New("differs from the released file"))
		}
		if len(r.Errs) == 0 {
			fmt.Fprintf(stdout, "ok    %s (%d checks)\n", r.File, r.Checks)
			continue
		}
		failed++
		fmt.Fprintf(stdout, "FAIL  %s\n", r.File)
		for _, err := range r.Errs {
			fmt.Fprintf(stdout, "      %v\n", err)
		}
	}
	if failed > 0 {
		fmt.Fprintf(stdout, "%d vector file(s) failed\n", failed)
		return 1
	}
	return 0
}

// sameFile is true for unreadable files, which Verify reports
func sameFile(a, b fs.FS, name string) bool {
	x, errX := fs.ReadFile(a, name)
	y, errY := fs.ReadFile(b, name)
	return errX != nil || errY != nil || bytes.Equal(x, y)
}
