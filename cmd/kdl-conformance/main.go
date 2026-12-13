// Command kdl-conformance checks kdly against the official KDL fixture suite.
package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/pmezard/go-difflib/difflib"

	"github.com/dector/kdly"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: kdl-conformance <path to tests/test_cases>")
		os.Exit(2)
	}
	failed, err := run(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(2)
	}
	if failed > 0 {
		os.Exit(1)
	}
}

func run(suite string) (int, error) {
	entries, err := os.ReadDir(filepath.Join(suite, "input"))
	if err != nil {
		return 0, err
	}
	expectedDir := filepath.Join(suite, "expected_kdl")
	if info, err := os.Stat(expectedDir); err != nil {
		return 0, err
	} else if !info.IsDir() {
		return 0, fmt.Errorf("%s is not a directory", expectedDir)
	}

	type failure struct {
		message string
		diff    string
	}
	var failures []failure
	total := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".kdl") {
			continue
		}
		total++
		if diff, err := checkCase(suite, name); err != nil {
			message := fmt.Sprintf("%s: %s", name, err)
			failures = append(failures, failure{message, diff})
			fmt.Printf("FAIL %s\n", message)
		} else {
			fmt.Printf("PASS %s\n", name)
		}
	}
	if total == 0 {
		return 0, fmt.Errorf("no .kdl fixtures found in %s", filepath.Join(suite, "input"))
	}

	fmt.Printf("\nTests Total: %d\nPassed: %d\nFailed: %d\n\nFailed tests:\n", total, total-len(failures), len(failures))
	for _, failure := range failures {
		fmt.Printf("- %s\n", failure.message)
		if failure.diff != "" {
			fmt.Printf("%s\n", failure.diff)
		}
	}
	if len(failures) == 0 {
		fmt.Println("None")
	}
	return len(failures), nil
}

func checkCase(suite, name string) (string, error) {
	input, err := os.ReadFile(filepath.Join(suite, "input", name))
	if err != nil {
		return "", err
	}

	actual, parseErr := kdly.NewParser().WithNoComments().Parse(string(input))
	if strings.HasSuffix(name, "_fail.kdl") {
		if parseErr == nil {
			diff := unifiedDiff("parse error\n", formatNodes(normalizeNodes(actual.Nodes)))
			return diff, fmt.Errorf("parser accepted invalid input")
		}
		return "", nil
	}

	expected, err := os.ReadFile(filepath.Join(suite, "expected_kdl", name))
	if err != nil {
		return "", err
	}
	if parseErr != nil {
		diff := unifiedDiff(string(expected), fmt.Sprintf("parse error: %v\n", parseErr))
		return diff, fmt.Errorf("parser rejected valid input: %w", parseErr)
	}

	want, err := kdly.NewParser().WithNoComments().Parse(string(expected))
	if err != nil {
		return "", fmt.Errorf("parser rejected the expected fixture: %w", err)
	}
	actualNodes, expectedNodes := normalizeNodes(actual.Nodes), normalizeNodes(want.Nodes)
	if !reflect.DeepEqual(actualNodes, expectedNodes) {
		diff := unifiedDiff(formatNodes(expectedNodes), formatNodes(actualNodes))
		return diff, fmt.Errorf("parsed document differs from expected fixture")
	}
	return "", nil
}

func formatNodes(nodes []kdly.Node) string {
	text, err := json.MarshalIndent(nodes, "", "  ")
	if err != nil {
		return fmt.Sprintf("%#v\n", nodes)
	}
	return string(text) + "\n"
}

func unifiedDiff(expected, actual string) string {
	// The diff is written to an in-memory buffer, so it cannot return a write error.
	diff, _ := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{
		A:        difflib.SplitLines(expected),
		B:        difflib.SplitLines(actual),
		FromFile: "expected",
		ToFile:   "actual",
		Context:  3,
	})
	return diff
}

// The suite ignores property order, empty child blocks, and numeric spelling.
func normalizeNodes(nodes []kdly.Node) []kdly.Node {
	if len(nodes) == 0 {
		return nil
	}
	for i := range nodes {
		node := &nodes[i]
		if len(node.Arguments) == 0 {
			node.Arguments = nil
		}
		for j := range node.Arguments {
			normalizeValue(&node.Arguments[j])
		}
		if len(node.Properties) == 0 {
			node.Properties = nil
		}
		slices.SortFunc(node.Properties, func(a, b kdly.Property) int {
			return strings.Compare(a.Key, b.Key)
		})
		for j := range node.Properties {
			normalizeValue(&node.Properties[j].Value)
		}
		node.Children = normalizeNodes(node.Children)
	}
	return nodes
}

func normalizeValue(value *kdly.Value) {
	if value.Type != kdly.ValueTypeNumber {
		return
	}
	value.OriginalBase = kdly.NumberBaseDecimal
	// Non-decimal literals have already been converted to decimal by the parser.
	// Use exact arithmetic to compare decimal and scientific notation.
	if number, ok := new(big.Rat).SetString(strings.ReplaceAll(value.Value, "_", "")); ok {
		value.Value = number.RatString()
	}
}
