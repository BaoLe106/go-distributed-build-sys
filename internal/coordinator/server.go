package coordinator

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/lgbao/go-distributed-build-sys/internal/build"
	"github.com/lgbao/go-distributed-build-sys/internal/cache"
	"github.com/lgbao/go-distributed-build-sys/internal/common"
	"github.com/lgbao/go-distributed-build-sys/internal/graph"
	"github.com/lgbao/go-distributed-build-sys/internal/scheduler"
)

type Server struct {
	manifestPath string
	manifest     common.ProjectManifest
	graph        *graph.Graph
	cas          *cache.CAS
	scheduler    *scheduler.Client
	maxParallel  int
}

func NewServer(manifestPath string, cas *cache.CAS, sch *scheduler.Client, maxParallel int) (*Server, error) {
	m, err := graph.LoadManifest(manifestPath)
	if err != nil {
		return nil, err
	}
	g, err := graph.NewGraph(m)
	if err != nil {
		return nil, err
	}
	if maxParallel <= 0 {
		maxParallel = 4
	}
	return &Server{
		manifestPath: manifestPath,
		manifest:     m,
		graph:        g,
		cas:          cas,
		scheduler:    sch,
		maxParallel:  maxParallel,
	}, nil
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/v1/build", s.handleBuild)
	return mux
}

func (s *Server) handleBuild(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req common.BuildRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if req.Target == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "target is required"})
		return
	}
	resp, err := s.Build(r.Context(), req.Target)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	status := http.StatusOK
	if !resp.Succeeded {
		status = http.StatusInternalServerError
	}
	writeJSON(w, status, resp)
}

func (s *Server) Build(ctx context.Context, target string) (common.BuildResponse, error) {
	var out common.BuildResponse
	order, err := s.graph.SubgraphTopo(target)
	if err != nil {
		return out, err
	}

	start := time.Now()
	out = common.BuildResponse{
		Project:   s.manifest.Name,
		Target:    target,
		StartedAt: start,
		Results:   make([]common.TargetBuildResult, 0, len(order)),
	}

	depCount := map[string]int{}
	dependents := map[string][]string{}
	targetMap := map[string]common.Target{}
	subset := map[string]bool{}
	for _, t := range order {
		targetMap[t.Name] = t
		subset[t.Name] = true
	}
	for _, t := range order {
		count := 0
		for _, d := range t.Deps {
			if subset[d] {
				count++
				dependents[d] = append(dependents[d], t.Name)
			}
		}
		depCount[t.Name] = count
	}

	results := map[string]common.TargetBuildResult{}
	artifactByTarget := map[string]string{}
	cacheHits := 0
	cacheMisses := 0

	ready := make([]string, 0)
	for name, c := range depCount {
		if c == 0 {
			ready = append(ready, name)
		}
	}
	sort.Strings(ready)

	succeeded := true
	for len(ready) > 0 {
		batch := ready
		ready = nil

		sem := make(chan struct{}, s.maxParallel)
		var wg sync.WaitGroup
		type resultTuple struct {
			res       common.TargetBuildResult
			artifact  string
			cacheHit  bool
			cacheMiss bool
		}
		batchOut := make(chan resultTuple, len(batch))

		for _, name := range batch {
			t := targetMap[name]
			wg.Add(1)
			go func(t common.Target) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				depArtifacts := map[string]string{}
				for _, d := range t.Deps {
					if sha, ok := artifactByTarget[d]; ok {
						depArtifacts[d] = sha
					}
				}
				res, artifactSHA, hit, miss := s.buildOne(ctx, t, depArtifacts)
				batchOut <- resultTuple{res: res, artifact: artifactSHA, cacheHit: hit, cacheMiss: miss}
			}(t)
		}

		wg.Wait()
		close(batchOut)

		for item := range batchOut {
			results[item.res.Target] = item.res
			if item.artifact != "" {
				artifactByTarget[item.res.Target] = item.artifact
			}
			if item.cacheHit {
				cacheHits++
			}
			if item.cacheMiss {
				cacheMisses++
			}
			if !item.res.Success {
				succeeded = false
			}
		}
		if !succeeded {
			break
		}

		for _, name := range batch {
			for _, d := range dependents[name] {
				depCount[d]--
				if depCount[d] == 0 {
					ready = append(ready, d)
				}
			}
		}
		sort.Strings(ready)
	}

	for _, t := range order {
		if r, ok := results[t.Name]; ok {
			out.Results = append(out.Results, r)
		}
	}
	out.CacheHits = cacheHits
	out.CacheMisses = cacheMisses
	out.Succeeded = succeeded
	out.FinishedAt = time.Now()
	return out, nil
}

func (s *Server) buildOne(ctx context.Context, t common.Target, depArtifacts map[string]string) (common.TargetBuildResult, string, bool, bool) {
	start := time.Now()
	res := common.TargetBuildResult{
		Target:    t.Name,
		Deps:      t.Deps,
		StartTime: start,
	}
	actionID, err := build.ComputeActionID(s.manifest.RootDir, t, depArtifacts)
	if err != nil {
		res.Success = false
		res.Error = err.Error()
		res.EndTime = time.Now()
		return res, "", false, false
	}
	res.ActionID = actionID

	outputPath := filepath.Join(s.manifest.RootDir, t.Output)
	if entry, ok := s.cas.GetAction(actionID); ok {
		if err := s.cas.Materialize(entry.ArtifactSHA, outputPath); err == nil {
			res.Success = true
			res.FromCache = true
			res.ArtifactSHA = entry.ArtifactSHA
			res.EndTime = time.Now()
			res.DurationMS = res.EndTime.Sub(start).Milliseconds()
			return res, entry.ArtifactSHA, true, false
		}
	}

	execReq := common.ExecuteRequest{
		ActionID:     actionID,
		Command:      t.Command,
		Args:         t.Args,
		WorkDir:      filepath.Join(s.manifest.RootDir, t.WorkDir),
		Env:          t.Env,
		ArtifactPath: outputPath,
	}
	execResp, worker, err := s.scheduler.Execute(ctx, execReq)
	if err != nil {
		res.Success = false
		res.Error = err.Error()
		res.EndTime = time.Now()
		res.DurationMS = res.EndTime.Sub(start).Milliseconds()
		return res, "", false, true
	}
	res.Stdout = execResp.Stdout
	res.Stderr = execResp.Stderr
	res.Success = execResp.Success
	res.DurationMS = execResp.DurationMS
	res.EndTime = time.Now()

	if !execResp.Success {
		res.Error = execResp.Error
		return res, "", false, true
	}
	sha, err := s.cas.PutBlob(execResp.ArtifactBytes)
	if err != nil {
		res.Success = false
		res.Error = err.Error()
		return res, "", false, true
	}
	if err := s.cas.PutAction(actionID, outputPath, sha); err != nil {
		res.Success = false
		res.Error = err.Error()
		return res, "", false, true
	}
	if err := s.cas.Materialize(sha, outputPath); err != nil {
		res.Success = false
		res.Error = err.Error()
		return res, "", false, true
	}
	res.ArtifactSHA = sha
	log.Printf("built target=%s action=%s worker=%s artifact=%s", t.Name, actionID, worker, sha)
	return res, sha, false, true
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
