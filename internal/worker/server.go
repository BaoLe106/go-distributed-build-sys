package worker

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/lgbao/go-distributed-build-sys/internal/cache"
	"github.com/lgbao/go-distributed-build-sys/internal/common"
)

type Server struct{}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("/v1/execute", s.handleExecute)
	return mux
}

func (s *Server) handleExecute(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req common.ExecuteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	resp := execute(r.Context(), req)
	status := http.StatusOK
	if !resp.Success {
		status = http.StatusInternalServerError
	}
	writeJSON(w, status, resp)
}

func execute(ctx context.Context, req common.ExecuteRequest) common.ExecuteResponse {
	start := time.Now()
	resp := common.ExecuteResponse{ActionID: req.ActionID}

	cmd := exec.CommandContext(ctx, req.Command, req.Args...)
	if req.WorkDir != "" {
		cmd.Dir = req.WorkDir
	}
	cmd.Env = os.Environ()
	for k, v := range req.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	stdout, err := cmd.Output()
	stderr := []byte{}
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			stderr = exitErr.Stderr
			if ws, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = ws.ExitStatus()
			} else {
				exitCode = 1
			}
		} else {
			stderr = []byte(err.Error())
			exitCode = 1
		}
	}

	artifactBytes := []byte{}
	artifactSHA := ""
	if req.ArtifactPath != "" {
		if b, readErr := os.ReadFile(req.ArtifactPath); readErr == nil {
			artifactBytes = b
			artifactSHA = cache.HashBytes(b)
		}
	}

	resp.Success = err == nil
	resp.ExitCode = exitCode
	resp.Stdout = string(stdout)
	resp.Stderr = string(stderr)
	resp.DurationMS = time.Since(start).Milliseconds()
	resp.ArtifactBytes = artifactBytes
	resp.ArtifactHash = artifactSHA
	resp.FinishedAt = time.Now()
	if err != nil {
		resp.Error = err.Error()
	}
	return resp
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
