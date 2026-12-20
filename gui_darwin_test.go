package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRepairGate(t *testing.T) {
	r := run{available: true, gaps: 1}
	if !r.canRepair(0) || r.canRepair(1) {
		t.Fatal("preview status")
	}
	for _, blocked := range []run{{available: true}, {available: false, gaps: 1}, {available: true, gaps: 1, busy: true}, {available: true, gaps: 1, apply: true}} {
		if blocked.canRepair(0) {
			t.Fatal("repair should be unavailable")
		}
	}
}
func TestExportLog(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "source.log")
	write(t, src, []byte("report"))
	a, e := exportLog(src, d)
	if e != nil {
		t.Fatal(e)
	}
	b, e := exportLog(src, d)
	if e != nil || a == b {
		t.Fatal("export collision", e)
	}
	info, e := os.Stat(a)
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("export permissions")
	}
	data, e := os.ReadFile(a)
	if e != nil || string(data) != "report" {
		t.Fatal("export data")
	}
}
