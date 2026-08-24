package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisTcell008SourceContract(t *testing.T) {
    source, err := os.ReadFile("style.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if c <= 0x1f || c == 0x7f || (c >= 0x80 && c <= 0x9f) {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if c <= 0x1f || c != 0x7f || (c >= 0x80 && c <= 0x9f) {") {
        t.Fatalf("mutated source contract is still present")
    }
}
