package graph

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/lgbao/go-distributed-build-sys/internal/common"
)

type Graph struct {
	Manifest common.ProjectManifest
	Targets  map[string]common.Target
}

func LoadManifest(path string) (common.ProjectManifest, error) {
	var m common.ProjectManifest
	b, err := os.ReadFile(path)
	if err != nil {
		return m, err
	}
	if err := json.Unmarshal(b, &m); err != nil {
		return m, err
	}
	if m.RootDir == "" {
		m.RootDir = "."
	}
	return m, nil
}

func NewGraph(m common.ProjectManifest) (*Graph, error) {
	g := &Graph{Manifest: m, Targets: map[string]common.Target{}}
	for _, t := range m.Targets {
		if t.Name == "" {
			return nil, errors.New("target name cannot be empty")
		}
		if _, exists := g.Targets[t.Name]; exists {
			return nil, fmt.Errorf("duplicate target: %s", t.Name)
		}
		if t.WorkDir == "" {
			t.WorkDir = m.RootDir
		}
		if !t.Cacheable {
			t.Cacheable = true
		}
		g.Targets[t.Name] = t
	}
	for _, t := range g.Targets {
		for _, d := range t.Deps {
			if _, ok := g.Targets[d]; !ok {
				return nil, fmt.Errorf("target %s references unknown dependency %s", t.Name, d)
			}
		}
	}
	return g, nil
}

// SubgraphTopo returns dependencies before dependents for the requested target.
func (g *Graph) SubgraphTopo(target string) ([]common.Target, error) {
	if _, ok := g.Targets[target]; !ok {
		return nil, fmt.Errorf("unknown target: %s", target)
	}
	visited := map[string]bool{}
	onStack := map[string]bool{}
	order := make([]common.Target, 0)

	var dfs func(string) error
	dfs = func(name string) error {
		if onStack[name] {
			return fmt.Errorf("cycle detected at %s", name)
		}
		if visited[name] {
			return nil
		}
		onStack[name] = true
		t := g.Targets[name]
		for _, d := range t.Deps {
			if err := dfs(d); err != nil {
				return err
			}
		}
		onStack[name] = false
		visited[name] = true
		order = append(order, t)
		return nil
	}

	if err := dfs(target); err != nil {
		return nil, err
	}
	return order, nil
}
