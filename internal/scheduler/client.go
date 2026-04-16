package scheduler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/lgbao/go-distributed-build-sys/internal/common"
)

type Client struct {
	workers []string
	hc      *http.Client

	mu   sync.Mutex
	next int
}

func NewClient(workers []string, timeout time.Duration) *Client {
	clean := make([]string, 0, len(workers))
	for _, w := range workers {
		w = strings.TrimSpace(w)
		if w != "" {
			clean = append(clean, strings.TrimRight(w, "/"))
		}
	}
	return &Client{
		workers: clean,
		hc: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *Client) pickWorker() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.workers) == 0 {
		return "", fmt.Errorf("no workers configured")
	}
	w := c.workers[c.next%len(c.workers)]
	c.next++
	return w, nil
}

func (c *Client) Execute(ctx context.Context, req common.ExecuteRequest) (common.ExecuteResponse, string, error) {
	var out common.ExecuteResponse
	worker, err := c.pickWorker()
	if err != nil {
		return out, "", err
	}
	b, err := json.Marshal(req)
	if err != nil {
		return out, worker, err
	}
	hreq, err := http.NewRequestWithContext(ctx, http.MethodPost, worker+"/v1/execute", bytes.NewReader(b))
	if err != nil {
		return out, worker, err
	}
	hreq.Header.Set("Content-Type", "application/json")
	resp, err := c.hc.Do(hreq)
	if err != nil {
		return out, worker, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return out, worker, fmt.Errorf("worker %s returned status %d", worker, resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, worker, err
	}
	if !out.Success {
		return out, worker, fmt.Errorf("worker execution failed: %s", out.Error)
	}
	return out, worker, nil
}
