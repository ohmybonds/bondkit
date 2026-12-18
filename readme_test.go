package bondkit_test

import (
	"os"
	"strings"
	"testing"
)

func TestREADMEExample(t *testing.T) {
	for _, tc := range []struct {
		source, entry string
	}{
		{"cashflow/example_test.go", "ExampleCalculate_quickStart"},
		{"example_test.go", "Example"},
	} {
		t.Run(tc.entry, func(t *testing.T) {
			program, output := readRunnableExample(t, tc.source, tc.entry)
			for _, name := range []string{"README.md", "README.ru.md"} {
				t.Run(name, func(t *testing.T) {
					readme := readExampleText(t, name)
					if !strings.Contains(readme, "```go\n"+program+"```") {
						t.Errorf("Go example differs from %s", tc.entry)
					}
					if !strings.Contains(readme, "```text\n"+output+"```") {
						t.Errorf("documented output differs from %s", tc.entry)
					}
				})
			}
		})
	}
}

func readRunnableExample(t *testing.T, name, entry string) (program, output string) {
	t.Helper()
	source := readExampleText(t, name)
	header, example, ok := strings.Cut(source, "\nfunc "+entry+"() {")
	if !ok {
		t.Fatalf("%s has no %s function", name, entry)
	}
	body, expected, ok := strings.Cut(example, "\t// Output:\n")
	if !ok {
		t.Fatalf("%s has no expected output", entry)
	}
	output, _, ok = strings.Cut(expected, "\n}")
	if !ok {
		t.Fatalf("%s has no closing brace after the expected output", entry)
	}
	_, importsAndHelpers, _ := strings.Cut(header, "\n")
	program = "package main\n" + importsAndHelpers + "\nfunc main() {" + body + "}\n"
	return program, strings.ReplaceAll(output, "\t// ", "") + "\n"
}

func readExampleText(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
