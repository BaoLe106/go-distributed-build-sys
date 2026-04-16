package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/lgbao/go-distributed-build-sys/internal/common"
)

func main() {
	coordinatorURL := flag.String("coordinator", "http://127.0.0.1:8080", "coordinator base URL")
	target := flag.String("target", "app", "target to build")
	flag.Parse()

	req := common.BuildRequest{Target: *target}
	body, err := json.Marshal(req)
	if err != nil {
		log.Fatalf("marshal request: %v", err)
	}

	hc := &http.Client{Timeout: 5 * time.Minute}
	resp, err := hc.Post(*coordinatorURL+"/v1/build", "application/json", bytes.NewReader(body))
	if err != nil {
		log.Fatalf("build request failed: %v", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("read response: %v", err)
	}
	if resp.StatusCode >= 300 {
		log.Fatalf("build failed (%d): %s", resp.StatusCode, string(respBody))
	}

	var out common.BuildResponse
	if err := json.Unmarshal(respBody, &out); err != nil {
		log.Fatalf("decode response: %v", err)
	}

	fmt.Printf("build target=%s project=%s success=%t cacheHits=%d cacheMisses=%d\n", out.Target, out.Project, out.Succeeded, out.CacheHits, out.CacheMisses)
	for _, r := range out.Results {
		fmt.Printf("- target=%s success=%t fromCache=%t action=%s durationMs=%d artifact=%s\n",
			r.Target, r.Success, r.FromCache, r.ActionID, r.DurationMS, r.ArtifactSHA)
	}
}
