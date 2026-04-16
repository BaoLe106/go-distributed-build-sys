package build

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/lgbao/go-distributed-build-sys/internal/common"
)

func TestComputeActionIDChangesOnSourceMutation(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "a.cc")
	if err := os.WriteFile(src, []byte("int a=1;"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	target := common.Target{
		Name:    "a",
		Sources: []string{"a.cc"},
		Command: "g++",
		Args:    []string{"-c", "a.cc", "-o", "a.o"},
	}
	a1, err := ComputeActionID(root, target, map[string]string{})
	if err != nil {
		t.Fatalf("ComputeActionID(1): %v", err)
	}

	if err := os.WriteFile(src, []byte("int a=2;"), 0o644); err != nil {
		t.Fatalf("write source 2: %v", err)
	}
	a2, err := ComputeActionID(root, target, map[string]string{})
	if err != nil {
		t.Fatalf("ComputeActionID(2): %v", err)
	}
	if a1 == a2 {
		t.Fatalf("expected action id to change after source edit")
	}
}
