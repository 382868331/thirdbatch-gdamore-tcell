package tcell

import (
    "os"
    "strings"
    "testing"
)

func TestTaskBugfixTcell015SourceContract(t *testing.T) {
    source, err := os.ReadFile("tscreen.go")
    if err != nil {
        t.Fatalf("read source: %v", err)
    }
    if !strings.Contains(string(source), "if !t.compat.clipboardReadUnsupported && t.setClipboard != \"\" {") {
        t.Fatalf("expected source contract is missing")
    }
    if strings.Contains(string(source), "if !t.compat.clipboardReadUnsupported && t.setClipboard == \"\" {") {
        t.Fatalf("mutated source contract is still present")
    }
}
