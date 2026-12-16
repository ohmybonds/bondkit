package cashflow_test

import (
	"os"
	"strings"
	"testing"
)

func TestREADMEExample(t *testing.T) {
	example := readExampleText(t, "example_test.go")
	program, output, ok := strings.Cut(example, "\t// Output:\n")
	if !ok {
		t.Fatal("ExampleCalculate has no expected output")
	}
	program = strings.NewReplacer(
		"package cashflow_test", "package main",
		"func ExampleCalculate()", "func main()",
	).Replace(program) + "}\n"
	output = strings.TrimSuffix(output, "}\n")
	output = strings.ReplaceAll(output, "\t// ", "")

	for _, name := range []string{"../README.md", "../README.ru.md"} {
		t.Run(name, func(t *testing.T) {
			readme := readExampleText(t, name)
			if !strings.Contains(readme, "```go\n"+program+"```") {
				t.Error("Go example differs from ExampleCalculate")
			}
			if !strings.Contains(readme, "```text\n"+output+"```") {
				t.Error("documented output differs from ExampleCalculate")
			}
		})
	}
}

func readExampleText(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n")
}
