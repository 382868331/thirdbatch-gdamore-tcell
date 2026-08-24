package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskDiagnosisTcell020SourceContract(t *testing.T) {
    source, err := os.ReadFile("input.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if timeout := ip.waitDuration(); timeout > 0 && time.Since(ip.keyTime) > timeout {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if timeout := ip.waitDuration(); timeout >= 0 && time.Since(ip.keyTime) > timeout {") {
        t.Fatalf("mutated source contract is still present")
    }
}
