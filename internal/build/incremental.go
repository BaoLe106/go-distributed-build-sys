package build

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/lgbao/go-distributed-build-sys/internal/common"
)

type ActionFingerprint struct {
	TargetName   string            `json:"targetName"`
	Command      string            `json:"command"`
	Args         []string          `json:"args"`
	Env          map[string]string `json:"env"`
	SourceHashes map[string]string `json:"sourceHashes"`
	DepArtifacts map[string]string `json:"depArtifacts"`
}

func ComputeActionID(projectRoot string, t common.Target, depArtifacts map[string]string) (string, error) {
	sourceHashes := map[string]string{}
	for _, src := range t.Sources {
		full := filepath.Join(projectRoot, src)
		b, err := os.ReadFile(full)
		if err != nil {
			return "", fmt.Errorf("read source %s: %w", src, err)
		}
		h := sha256.Sum256(b)
		sourceHashes[src] = hex.EncodeToString(h[:])
	}

	canonDeps := map[string]string{}
	depNames := make([]string, 0, len(depArtifacts))
	for k := range depArtifacts {
		depNames = append(depNames, k)
	}
	sort.Strings(depNames)
	for _, d := range depNames {
		canonDeps[d] = depArtifacts[d]
	}

	fp := ActionFingerprint{
		TargetName:   t.Name,
		Command:      t.Command,
		Args:         t.Args,
		Env:          t.Env,
		SourceHashes: sourceHashes,
		DepArtifacts: canonDeps,
	}
	b, err := json.Marshal(fp)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
