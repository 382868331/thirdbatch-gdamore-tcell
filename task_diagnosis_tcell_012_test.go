package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisTcell012SourceContract(t *testing.T) {
    source, err := os.ReadFile("key.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if ev.mod&ModAlt != 0 && ev.mod&(modLAlt|modRAlt) == 0 {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if ev.mod&ModAlt == 0 && ev.mod&(modLAlt|modRAlt) == 0 {") {
        t.Fatalf("mutated source contract is still present")
    }
}
