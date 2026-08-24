package vt

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell001SourceContract(t *testing.T) {
    source, err := os.ReadFile("mock.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "mb.cells[index+1].W = 0") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "mb.cells[index- 1].W = 0") {
        t.Fatalf("mutated source contract is still present")
    }
}
