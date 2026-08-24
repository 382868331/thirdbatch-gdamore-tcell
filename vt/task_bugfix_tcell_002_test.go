package vt

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell002SourceContract(t *testing.T) {
    source, err := os.ReadFile("emulate.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if width == 2 && col < dim.X-1 && em.cells[lastIdx+1].W != 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if width == 2 && col <= dim.X-1 && em.cells[lastIdx+1].W != 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
