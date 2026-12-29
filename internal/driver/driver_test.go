package driver

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/TSNLang/TSN/internal/backend/c"
)

const validSrc = `
function main(): i32 {
    println(42);
    return 0;
}
`

func TestRunEmitOnly(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "sample.tsn")
	if err := os.WriteFile(input, []byte(validSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	outPath := filepath.Join(dir, "sample.c")
	produced, err := Run(input, Options{Backend: "c", Output: outPath, EmitOnly: true})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	if produced != outPath {
		t.Fatalf("produced = %q, want %q", produced, outPath)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("reading emitted C: %v", err)
	}
	if !strings.Contains(string(data), "int main(void)") {
		t.Fatalf("emitted C missing main wrapper:\n%s", data)
	}
}

func TestRunDefaultEmitExtension(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "sample.tsn")
	if err := os.WriteFile(input, []byte(validSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	produced, err := Run(input, Options{Backend: "c", EmitOnly: true})
	if err != nil {
		t.Fatalf("Run failed: %v", err)
	}
	want := filepath.Join(dir, "sample.c")
	if produced != want {
		t.Fatalf("produced = %q, want %q", produced, want)
	}
}

func TestRunUnknownBackend(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "sample.tsn")
	if err := os.WriteFile(input, []byte(validSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Run(input, Options{Backend: "nope", EmitOnly: true})
	if err == nil || !strings.Contains(err.Error(), "unknown backend") {
		t.Fatalf("expected unknown backend error, got %v", err)
	}
}

func TestRunDiagnosticFormat(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "bad.tsn")
	bad := "function main(): i32 {\n    let x: i32 = true;\n    return 0;\n}\n"
	if err := os.WriteFile(input, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := Run(input, Options{Backend: "c", EmitOnly: true})
	if err == nil {
		t.Fatal("expected compile error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "bad.tsn:2:") || !strings.Contains(msg, "error:") {
		t.Fatalf("unexpected diagnostic format: %s", msg)
	}
}
