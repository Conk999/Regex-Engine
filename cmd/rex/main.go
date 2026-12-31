package main

import (
	"fmt"
	"io"
	"os"

	"github.com/Conk999/Regex-Engine/regex"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: rex ast <pattern>")
		return 2
	}

	switch args[0] {
	case "ast":
		if len(args) != 2 {
			fmt.Fprintln(stderr, "usage: rex ast <pattern>")
			return 2
		}
		node, err := regex.Parse(args[1])
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		fmt.Fprintln(stdout, regex.FormatAST(node))
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\nusage: rex ast <pattern>\n", args[0])
		return 2
	}
}
