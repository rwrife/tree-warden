package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

var version = "dev"

func run(args []string, out, errOut io.Writer) int {
	flags := flag.NewFlagSet("tree-warden", flag.ContinueOnError)
	flags.SetOutput(errOut)
	showVersion := flags.Bool("version", false, "print version")
	flags.BoolVar(showVersion, "v", false, "print version")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(errOut, "unexpected argument: %s\n", flags.Arg(0))
		return 2
	}
	if *showVersion {
		fmt.Fprintf(out, "tree-warden %s\n", version)
		return 0
	}
	fmt.Fprintf(out, "tree-warden %s\n🌲 warden reporting for duty\n", version)
	return 0
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
