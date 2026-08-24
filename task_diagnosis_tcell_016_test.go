package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisTcell016SourceContract(t *testing.T) {
    source, err := os.ReadFile("tscreen.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if time.Since(t.startTime) < 50*time.Millisecond {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if time.Since(t.startTime) <= 50*time.Millisecond {") {
        t.Fatalf("mutated source contract is still present")
    }
}
