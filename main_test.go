package main

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"
)

// The expected reports are the `// want` comments in testdata/src/example.
func TestAnalyzer(t *testing.T) {
	analysistest.Run(t, analysistest.TestData(), Analyzer, "example")
}
