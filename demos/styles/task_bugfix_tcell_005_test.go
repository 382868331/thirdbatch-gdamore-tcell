package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell005SourceContract(t *testing.T) {
    source, err := os.ReadFile("styles.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "row++") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "row--") {
        t.Fatalf("mutated source contract is still present")
    }
}
