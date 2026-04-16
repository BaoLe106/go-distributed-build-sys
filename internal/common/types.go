package common

import "time"

// Target describes one buildable unit and its dependencies.
type Target struct {
	Name      string            `json:"name"`
	Deps      []string          `json:"deps"`
	Sources   []string          `json:"sources"`
	Command   string            `json:"command"`
	Args      []string          `json:"args"`
	Output    string            `json:"output"`
	WorkDir   string            `json:"workDir"`
	Env       map[string]string `json:"env"`
	Cacheable bool              `json:"cacheable"`
}

// ProjectManifest is loaded by the coordinator to build a target graph.
type ProjectManifest struct {
	Name    string   `json:"name"`
	RootDir string   `json:"rootDir"`
	Targets []Target `json:"targets"`
}

// ExecuteRequest is sent from coordinator to worker.
type ExecuteRequest struct {
	ActionID     string            `json:"actionId"`
	Command      string            `json:"command"`
	Args         []string          `json:"args"`
	WorkDir      string            `json:"workDir"`
	Env          map[string]string `json:"env"`
	ArtifactPath string            `json:"artifactPath"`
}

// ExecuteResponse is returned by worker execution endpoint.
type ExecuteResponse struct {
	ActionID      string    `json:"actionId"`
	Success       bool      `json:"success"`
	ExitCode      int       `json:"exitCode"`
	Stdout        string    `json:"stdout"`
	Stderr        string    `json:"stderr"`
	DurationMS    int64     `json:"durationMs"`
	ArtifactBytes []byte    `json:"artifactBytes"`
	ArtifactHash  string    `json:"artifactHash"`
	FinishedAt    time.Time `json:"finishedAt"`
	Error         string    `json:"error,omitempty"`
}

// BuildRequest is the API payload for a build invocation.
type BuildRequest struct {
	Target string `json:"target"`
}

// TargetBuildResult captures execution outcome for one target.
type TargetBuildResult struct {
	Target      string    `json:"target"`
	ActionID    string    `json:"actionId"`
	FromCache   bool      `json:"fromCache"`
	Success     bool      `json:"success"`
	Stdout      string    `json:"stdout,omitempty"`
	Stderr      string    `json:"stderr,omitempty"`
	DurationMS  int64     `json:"durationMs"`
	ArtifactSHA string    `json:"artifactSha,omitempty"`
	Deps        []string  `json:"deps,omitempty"`
	StartTime   time.Time `json:"startTime"`
	EndTime     time.Time `json:"endTime"`
	Error       string    `json:"error,omitempty"`
}

// BuildResponse returns the full build summary.
type BuildResponse struct {
	Project     string              `json:"project"`
	Target      string              `json:"target"`
	StartedAt   time.Time           `json:"startedAt"`
	FinishedAt  time.Time           `json:"finishedAt"`
	Succeeded   bool                `json:"succeeded"`
	Results     []TargetBuildResult `json:"results"`
	CacheHits   int                 `json:"cacheHits"`
	CacheMisses int                 `json:"cacheMisses"`
}
