// Command oasparser generates request binding methods.
//
// Annotate the request struct and run go generate:
//
//	//go:generate oasparser
//	type BindRequest struct { ... }
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/samuelsih/golib/oas/parser"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "oasparser: usage: //go:generate oasparser")
		os.Exit(2)
	}

	goFile := os.Getenv("GOFILE")
	if goFile == "" {
		fmt.Fprintln(os.Stderr, "oasparser: GOFILE is missing")
		os.Exit(2)
	}

	goLine, err := strconv.Atoi(os.Getenv("GOLINE"))
	if err != nil || goLine <= 0 {
		fmt.Fprintln(os.Stderr, "oasparser: GOLINE is missing or invalid")
		os.Exit(2)
	}

	request, err := parser.ForAnnotatedStruct(goFile, goLine)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err := request.WriteGeneratedFunction(request.RequestFuncs()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
