package opt

import (
	"reflect"
	"testing"
)

func TestParserParsesShortAndLongOptions(t *testing.T) {
	parser := New()
	var output, name string
	var verbose bool
	parser.StringVar(&output, "o", "output", "out.bin")
	parser.StringVar(&name, "", "name", "")
	parser.BoolSwitch(&verbose, "v", "verbose")

	if err := parser.Parse([]string{"-v", "-o", "dist", "--name=demo", "a.txt", "b.txt"}); err != nil {
		t.Fatal(err)
	}
	if !verbose || output != "dist" || name != "demo" {
		t.Fatalf("verbose=%v output=%q name=%q", verbose, output, name)
	}
	if got := parser.Args(); !reflect.DeepEqual(got, []string{"a.txt", "b.txt"}) {
		t.Fatalf("args = %v", got)
	}
}

func TestParserKeepsOptionsAfterArguments(t *testing.T) {
	parser := New()
	var force bool
	parser.BoolSwitch(&force, "f", "force")

	if err := parser.Parse([]string{"file.txt", "--force"}); err != nil {
		t.Fatal(err)
	}
	if !force {
		t.Fatal("force was not set")
	}
	if got := parser.Args(); !reflect.DeepEqual(got, []string{"file.txt"}) {
		t.Fatalf("args = %v", got)
	}
}

func TestParsersShareNoState(t *testing.T) {
	first := New()
	second := New()
	var firstValue, secondValue string
	first.StringVar(&firstValue, "", "value", "first")
	second.StringVar(&secondValue, "", "value", "second")

	if err := first.Parse([]string{"--value", "one"}); err != nil {
		t.Fatal(err)
	}
	if err := second.Parse([]string{"--value", "two"}); err != nil {
		t.Fatal(err)
	}
	if firstValue != "one" || secondValue != "two" {
		t.Fatalf("first=%q second=%q", firstValue, secondValue)
	}
}

func TestParserCanBeReused(t *testing.T) {
	parser := New()
	var port string
	parser.StringVar(&port, "p", "port", "80")

	for _, test := range []struct {
		args []string
		want string
	}{
		{[]string{"--port", "8080"}, "8080"},
		{[]string{"--port=8081", "rest"}, "8081"},
	} {
		if err := parser.Parse(test.args); err != nil {
			t.Fatal(err)
		}
		if port != test.want {
			t.Fatalf("port = %q, want %q", port, test.want)
		}
	}
}

func TestParserReportsErrors(t *testing.T) {
	parser := New()
	var value string
	parser.StringVar(&value, "", "value", "")

	for _, args := range [][]string{
		{"--unknown"},
		{"-x"},
		{"--value"},
	} {
		if err := parser.Parse(args); err == nil {
			t.Fatalf("Parse(%v) succeeded", args)
		}
	}
}

func TestBoolFuncRunsAfterScan(t *testing.T) {
	parser := New()
	var called bool
	parser.BoolFunc("", "help", func() { called = true })
	if err := parser.Parse([]string{"--help"}); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("callback did not run")
	}
}

func TestParseLine(t *testing.T) {
	for _, test := range []struct {
		line string
		want []string
	}{
		{`create "my world" --version 1.21`, []string{"create", "my world", "--version", "1.21"}},
		{`new 'a b' c`, []string{"new", "a b", "c"}},
		{`run a\ b`, []string{"run", "a b"}},
		{"a\tb", []string{"a", "b"}},
		{``, nil},
	} {
		if got := ParseLine(test.line); !reflect.DeepEqual(got, test.want) {
			t.Fatalf("ParseLine(%q) = %v, want %v", test.line, got, test.want)
		}
	}
}
