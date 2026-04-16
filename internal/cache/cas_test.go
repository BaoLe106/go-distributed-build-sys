package cache

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCASPutGetAndMaterialize(t *testing.T) {
	tmp := t.TempDir()
	cas, err := NewCAS(filepath.Join(tmp, "cas"))
	if err != nil {
		t.Fatalf("NewCAS error: %v", err)
	}

	payload := []byte("hello-cas")
	sha, err := cas.PutBlob(payload)
	if err != nil {
		t.Fatalf("PutBlob error: %v", err)
	}
	got, err := cas.GetBlob(sha)
	if err != nil {
		t.Fatalf("GetBlob error: %v", err)
	}
	if string(got) != string(payload) {
		t.Fatalf("blob mismatch: got=%q want=%q", string(got), string(payload))
	}

	if err := cas.PutAction("action-1", "out/file.o", sha); err != nil {
		t.Fatalf("PutAction error: %v", err)
	}
	entry, ok := cas.GetAction("action-1")
	if !ok || entry.ArtifactSHA != sha {
		t.Fatalf("expected action cache entry with sha=%s", sha)
	}

	outPath := filepath.Join(tmp, "materialized", "file.o")
	if err := cas.Materialize(sha, outPath); err != nil {
		t.Fatalf("Materialize error: %v", err)
	}
	b, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("Read materialized output: %v", err)
	}
	if string(b) != string(payload) {
		t.Fatalf("materialized mismatch: got=%q want=%q", string(b), string(payload))
	}
}
