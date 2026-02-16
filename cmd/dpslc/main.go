package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/RainingComputers/deepslate/pkg/transpilers/dupher"
)

func run() error {
	flag.Parse()

	if flag.NArg() != 1 {
		return fmt.Errorf("usage: %s <source-file>", os.Args[0])
	}

	sourceFile := flag.Arg(0)

	if !strings.HasSuffix(sourceFile, ".ds.go") {
		return fmt.Errorf("source file must have .ds.go extension")
	}

	sourceBytes, err := os.ReadFile(sourceFile)
	if err != nil {
		return err
	}

	source := string(sourceBytes)

	tokens := dupher.Tokenize(source)

	ast, err := dupher.Parse(tokens, source)
	if err != nil {
		return err
	}

	dir := filepath.Dir(sourceFile)
	base := filepath.Base(sourceFile)
	destFile := filepath.Join(dir, strings.TrimSuffix(base, ".ds.go")+".go")

	output, err := dupher.Transpile(*ast, source, dir)
	if err != nil {
		return err
	}

	err = os.WriteFile(destFile, []byte(output), 0644)
	if err != nil {
		return err
	}

	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "dpslc: %v\n", err)
		os.Exit(1)
	}
}
