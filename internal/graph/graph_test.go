package graph

import (
	"testing"

	"github.com/lgbao/go-distributed-build-sys/internal/common"
)

func TestSubgraphTopo(t *testing.T) {
	m := common.ProjectManifest{
		Name:    "demo",
		RootDir: ".",
		Targets: []common.Target{
			{Name: "lib"},
			{Name: "util"},
			{Name: "app", Deps: []string{"lib", "util"}},
		},
	}
	g, err := NewGraph(m)
	if err != nil {
		t.Fatalf("NewGraph error: %v", err)
	}
	order, err := g.SubgraphTopo("app")
	if err != nil {
		t.Fatalf("SubgraphTopo error: %v", err)
	}
	if len(order) != 3 {
		t.Fatalf("expected 3 targets, got %d", len(order))
	}
	if order[2].Name != "app" {
		t.Fatalf("expected app last, got %s", order[2].Name)
	}
}
