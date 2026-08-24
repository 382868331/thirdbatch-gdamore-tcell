package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell013SourceContract(t *testing.T) {
    source, err := os.ReadFile("tscreen.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if t.ncolor == 0 && !t.noColor {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if t.ncolor == 0 || !t.noColor {") {
        t.Fatalf("mutated source contract is still present")
    }
}
