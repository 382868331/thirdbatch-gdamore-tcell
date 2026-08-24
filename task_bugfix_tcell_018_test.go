package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell018SourceContract(t *testing.T) {
    source, err := os.ReadFile("tscreen.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "t.haveKittyKbd = t.forcedKbd == KittyKeyboard") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "t.haveKittyKbd = t.forcedKbd != KittyKeyboard") {
        t.Fatalf("mutated source contract is still present")
    }
}
