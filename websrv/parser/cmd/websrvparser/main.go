// Command websrvparser generates request or response Transform methods.
//
// Annotate the struct and run go generate:
//
//	//go:generate websrvparser
//	type BindRequest struct { ... }
//
// A struct that embeds a response type from response.go gets a response
// Transform method. Every other struct gets a request Transform method.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/samuelsih/golib/websrv/parser"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "websrvparser: usage: //go:generate websrvparser")
		os.Exit(2)
	}

	goFile := os.Getenv("GOFILE")
	if goFile == "" {
		fmt.Fprintln(os.Stderr, "websrvparser: GOFILE is missing")
		os.Exit(2)
	}

	goLine, err := strconv.Atoi(os.Getenv("GOLINE"))
	if err != nil || goLine <= 0 {
		fmt.Fprintln(os.Stderr, "websrvparser: GOLINE is missing or invalid")
		os.Exit(2)
	}

	annotated, err := parser.ForAnnotatedStruct(goFile, goLine)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := annotated.WriteGeneratedFunction(annotated.Funcs()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
