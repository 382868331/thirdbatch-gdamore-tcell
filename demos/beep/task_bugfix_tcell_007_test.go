package main

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell007SourceContract(t *testing.T) {
    source, err := os.ReadFile("beep.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "case <-time.After(time.Second):") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "case <=-time.After(time.Second):") {
        t.Fatalf("mutated source contract is still present")
    }
}
