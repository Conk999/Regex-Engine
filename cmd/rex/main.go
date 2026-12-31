package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Conk999/Regex-Engine/regex"
)

const usageLine = "usage: rex <match|ast|nfa|dfa|table> ..."

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, usageLine)
		return 2
	}

	switch args[0] {
	case "match":
		return runMatch(args[1:], stdout, stderr)
	case "ast":
		return runFormatCmd("ast", args[1:], stdout, stderr)
	case "nfa":
		return runFormatCmd("nfa", args[1:], stdout, stderr)
	case "dfa":
		return runFormatCmd("dfa", args[1:], stdout, stderr)
	case "table":
		return runTable(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown command %q\n%s\n", args[0], usageLine)
		return 2
	}
}

func runMatch(args []string, stdout, stderr io.Writer) int {
	if len(args) == 3 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) != 2 {
		fmt.Fprintln(stderr, "usage: rex match <pattern> <string>")
		return 2
	}
	re, err := regex.Compile(args[0])
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if re.Match(args[1]) {
		fmt.Fprintln(stdout, "cocok")
		return 0
	}
	fmt.Fprintln(stdout, "tidak cocok")
	return 1
}

func runFormatCmd(cmd string, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	format := fs.String("format", "text", "output format (text or dot)")
	var minimize *bool
	if cmd == "dfa" {
		minimize = fs.Bool("minimize", false, "minimize DFA with Moore's algorithm")
	}
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *format != "text" && *format != "dot" {
		fmt.Fprintf(stderr, "unknown format %q (expected text or dot)\n", *format)
		return 2
	}
	if fs.NArg() != 1 {
		if cmd == "dfa" {
			fmt.Fprintln(stderr, "usage: rex dfa [--minimize] [--format=text|dot] <pattern>")
		} else {
			fmt.Fprintf(stderr, "usage: rex %s [--format=text|dot] <pattern>\n", cmd)
		}
		return 2
	}

	ast, err := regex.Parse(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	switch cmd {
	case "ast":
		if *format == "dot" {
			fmt.Fprintln(stdout, regex.ASTDOT(ast))
		} else {
			fmt.Fprintln(stdout, regex.FormatAST(ast))
		}
	case "nfa":
		nfa := regex.BuildNFA(ast)
		if *format == "dot" {
			fmt.Fprintln(stdout, nfa.DOT())
		} else {
			fmt.Fprintln(stdout, nfa.String())
		}
	case "dfa":
		dfa, err := regex.BuildDFA(regex.BuildNFA(ast))
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		if *minimize {
			dfa = regex.MinimizeDFA(dfa)
		}
		if *format == "dot" {
			fmt.Fprintln(stdout, dfa.DOT())
		} else {
			fmt.Fprintln(stdout, dfa.String())
		}
	}
	return 0
}

func runTable(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("table", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	minimize := fs.Bool("minimize", false, "minimize DFA with Moore's algorithm")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: rex table [--minimize] <pattern>")
		return 2
	}
	ast, err := regex.Parse(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	dfa, err := regex.BuildDFA(regex.BuildNFA(ast))
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if *minimize {
		dfa = regex.MinimizeDFA(dfa)
	}
	fmt.Fprintln(stdout, dfa.Table())
	return 0
}
