package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

type ActionCacheEntry struct {
	ActionID    string `json:"actionId"`
	ArtifactSHA string `json:"artifactSha"`
	OutputPath  string `json:"outputPath"`
}

type CAS struct {
	root      string
	blobsDir  string
	indexPath string

	mu    sync.Mutex
	index map[string]ActionCacheEntry
}

func NewCAS(root string) (*CAS, error) {
	blobs := filepath.Join(root, "blobs")
	if err := os.MkdirAll(blobs, 0o755); err != nil {
		return nil, err
	}
	c := &CAS{
		root:      root,
		blobsDir:  blobs,
		indexPath: filepath.Join(root, "index.json"),
		index:     map[string]ActionCacheEntry{},
	}
	if err := c.loadIndex(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *CAS) loadIndex() error {
	b, err := os.ReadFile(c.indexPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if len(b) == 0 {
		return nil
	}
	return json.Unmarshal(b, &c.index)
}

func (c *CAS) saveIndex() error {
	b, err := json.MarshalIndent(c.index, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.indexPath, b, 0o644)
}

func HashBytes(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func (c *CAS) PutBlob(b []byte) (string, error) {
	sha := HashBytes(b)
	blobPath := filepath.Join(c.blobsDir, sha)
	if _, err := os.Stat(blobPath); err == nil {
		return sha, nil
	}
	if err := os.WriteFile(blobPath, b, 0o644); err != nil {
		return "", err
	}
	return sha, nil
}

func (c *CAS) GetBlob(sha string) ([]byte, error) {
	if sha == "" {
		return nil, fmt.Errorf("empty sha")
	}
	return os.ReadFile(filepath.Join(c.blobsDir, sha))
}

func (c *CAS) GetAction(actionID string) (ActionCacheEntry, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.index[actionID]
	return e, ok
}

func (c *CAS) PutAction(actionID, outputPath, artifactSHA string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.index[actionID] = ActionCacheEntry{
		ActionID:    actionID,
		ArtifactSHA: artifactSHA,
		OutputPath:  outputPath,
	}
	return c.saveIndex()
}

func (c *CAS) Materialize(artifactSHA, outputPath string) error {
	b, err := c.GetBlob(artifactSHA)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(outputPath, b, 0o644)
}
