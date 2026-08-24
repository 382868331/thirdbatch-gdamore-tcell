package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell006SourceContract(t *testing.T) {
    source, err := os.ReadFile("style.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if id = stripOSCControlsIfNeeded(id); id != \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if id = stripOSCControlsIfNeeded(id); id == \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
