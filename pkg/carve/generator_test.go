package carve

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/sergi/go-diff/diffmatchpatch"
	"gopkg.in/yaml.v3"
)

var (
	update = flag.Bool("update", false, "update golden files instead of testing them")
	plain  = flag.Bool("plain", false, "print the diff in plain-text format")
)

func checkGolden(t testing.TB, generated []byte) {
	t.Helper()
	fileName := filepath.Join("testdata", t.Name()+"/output.go")

	if *update {
		err := os.WriteFile(fileName, generated, 0o644)
		if err != nil {
			t.Fatalf("failed to write golden file: %v", err)
		}
		return
	}

	golden, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatalf("failed to read golden file: %v", err)
	}

	if bytes.Equal(golden, generated) {
		return
	}

	dmp := diffmatchpatch.New()
	diffs := dmp.DiffMain(string(golden), string(generated), false)
	if *plain {
		diffText := dmp.DiffToDelta(diffs)
		t.Errorf("generated file does not match golden file:\n%s", diffText)
	} else {
		diffHtml := dmp.DiffPrettyText(diffs)
		t.Errorf("generated file does not match golden file:\n%s", diffHtml)
	}
}

func TestGenerate(t *testing.T) {
	t.Run("basic", testGenerate)
	t.Run("string", testGenerate)
}

func testGenerate(t *testing.T) {
	t.Helper()

	inputPath, err := filepath.Abs(filepath.Join("testdata", t.Name()+"/input.yaml"))
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	input, err := os.ReadFile(inputPath)
	if err != nil {
		t.Fatalf("failed to read input file: %v", err)
	}

	var config Config
	if err := yaml.Unmarshal(input, &config); err != nil {
		t.Fatalf("failed to unmarshal input: %v", err)
	}

	generated, err := Generate(config)
	if err != nil {
		t.Fatalf("failed to generate: %v", err)
	}

	checkGolden(t, generated)
}
