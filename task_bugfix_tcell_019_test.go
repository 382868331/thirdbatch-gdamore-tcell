package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell019SourceContract(t *testing.T) {
    source, err := os.ReadFile("input.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if ip.advanced && P[0] >= 0x41 && P[0] <= 0x5a {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if ip.advanced || P[0] >= 0x41 && P[0] <= 0x5a {") {
        t.Fatalf("mutated source contract is still present")
    }
}
