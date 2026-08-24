package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell010SourceContract(t *testing.T) {
    source, err := os.ReadFile("style.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if s2.url.url == \"\" && s2.url.id == \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if s2.url.url == \"\" || s2.url.id == \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
