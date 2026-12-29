// Command tsnc is the TSN compiler driver.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/TSNLang/TSN/internal/backend"
	_ "github.com/TSNLang/TSN/internal/backend/c"
	"github.com/TSNLang/TSN/internal/driver"
)

const version = "0.1.0"

func usage(w *os.File) {
	fmt.Fprintf(w, `TSN compiler (tsnc) %s

Usage:
  tsnc build [flags] <file.tsn>   Compile a TSN source file
  tsnc backends                   List available code-generation backends
  tsnc version                    Print compiler version
  tsnc help                       Show this help

Build flags:
  -o <path>         Output path (default: input without extension, or .c with --emit)
  -backend <name>   Backend to use (default: c)
  -emit             Emit backend source only (do not build an executable)
`, version)
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		usage(os.Stderr)
		return 1
	}

	switch args[0] {
	case "help", "-h", "--help":
		usage(os.Stdout)
		return 0

	case "version", "--version":
		fmt.Printf("tsnc %s\n", version)
		return 0

	case "backends":
		for _, b := range backend.All() {
			fmt.Printf("%-8s %s\n", b.Name(), b.Description())
		}
		return 0

	case "build":
		fs := flag.NewFlagSet("build", flag.ContinueOnError)
		fs.SetOutput(os.Stderr)
		out := fs.String("o", "", "output path")
		backendName := fs.String("backend", "c", "backend to use")
		emit := fs.Bool("emit", false, "emit backend source only")
		fs.Usage = func() {
			fmt.Fprintln(os.Stderr, "usage: tsnc build [flags] <file.tsn>")
			fs.PrintDefaults()
		}
		// Allow flags before or after the input file.
		var flagArgs, posArgs []string
		raw := args[1:]
		for i := 0; i < len(raw); i++ {
			a := raw[i]
			switch a {
			case "-o", "-backend", "--backend":
				flagArgs = append(flagArgs, a)
				if i+1 < len(raw) {
					i++
					flagArgs = append(flagArgs, raw[i])
				}
			case "-emit", "--emit":
				flagArgs = append(flagArgs, a)
			default:
				if len(a) > 0 && a[0] == '-' {
					flagArgs = append(flagArgs, a)
				} else {
					posArgs = append(posArgs, a)
				}
			}
		}
		if err := fs.Parse(append(flagArgs, posArgs...)); err != nil {
			return 2
		}
		if fs.NArg() != 1 {
			fs.Usage()
			return 2
		}
		produced, err := driver.Run(fs.Arg(0), driver.Options{
			Backend:  *backendName,
			Output:   *out,
			EmitOnly: *emit,
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "tsnc: %s\n", err)
			return 1
		}
		fmt.Println(produced)
		return 0

	default:
		fmt.Fprintf(os.Stderr, "tsnc: unknown command %q\n", args[0])
		usage(os.Stderr)
		return 2
	}
}
