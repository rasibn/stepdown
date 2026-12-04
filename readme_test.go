package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

func TestReadmeExamples(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}

	for i, example := range goBlocks(string(readme)) {
		t.Run(fmt.Sprintf("example %d", i+1), func(t *testing.T) {
			got := lint(t, example)
			want := expectedReports(example)
			if !slices.Equal(got, want) {
				t.Errorf("reports:\n%q\nwant:\n%q\nexample:\n%s", got, want, example)
			}
		})
	}
}

var goBlock = regexp.MustCompile("(?s)```go\n(.*?)```")

func goBlocks(markdown string) []string {
	var blocks []string
	for _, match := range goBlock.FindAllStringSubmatch(markdown, -1) {
		blocks = append(blocks, match[1])
	}
	return blocks
}

func lint(t *testing.T, source string) []string {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example\n\ngo 1.26\n")
	writeFile(t, filepath.Join(dir, "example.go"), source)

	pkgs, err := packages.Load(&packages.Config{Mode: packages.LoadAllSyntax, Dir: dir}, ".")
	if err != nil {
		t.Fatal(err)
	}
	if packages.PrintErrors(pkgs) > 0 {
		t.Fatalf("example does not compile:\n%s", source)
	}

	graph, err := checker.Analyze([]*analysis.Analyzer{Analyzer}, pkgs, nil)
	if err != nil {
		t.Fatal(err)
	}

	var reports []string
	for action := range graph.All() {
		for _, diagnostic := range action.Diagnostics {
			reports = append(reports, diagnostic.Message)
		}
	}
	return reports
}

func writeFile(t *testing.T, path, content string) {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func expectedReports(source string) []string {
	var reports []string
	for _, line := range strings.Split(source, "\n") {
		if message, ok := strings.CutPrefix(strings.TrimSpace(line), "// ✗ "); ok {
			reports = append(reports, message)
		}
	}
	return reports
}
