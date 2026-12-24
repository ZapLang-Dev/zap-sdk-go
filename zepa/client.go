// Package zepa is a zero-dependency wrapper around the zepa CLI plus an
// AI-agent tool registry (deny-by-default permissions, audit log v1).
// Requires a zepa binary. The agent registry governs calls made through
// it only; it is not an OS sandbox.
package zepa

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"time"
)

type Diagnostic struct {
	Code     *string  `json:"code"`
	Kind     *string  `json:"kind"`
	Severity string   `json:"severity"`
	File     *string  `json:"file"`
	Line     *int     `json:"line"`
	Column   *int     `json:"column"`
	Message  string   `json:"message"`
	Notes    []string `json:"notes"`
	Help     *string  `json:"help"`
}

type CheckResult struct {
	OK            bool         `json:"ok"`
	Schema        *string      `json:"schema"`
	SchemaVersion *int         `json:"schema_version"`
	Project       *string      `json:"project"`
	Diagnostics   []Diagnostic `json:"diagnostics"`
	ExitCode      int          `json:"-"`
}

type RawResult struct {
	Code   int
	Stdout string
	Stderr string
}

type CliError struct {
	Message string
	Code    int
	Stdout  string
	Stderr  string
}

func (e *CliError) Error() string { return e.Message }

// ParseCheckJSON accepts schema v1 (diagnostics[]) and the legacy
// flattened diagnostic shape, normalizing both to CheckResult.
func ParseCheckJSON(text string) (*CheckResult, error) {
	var probe map[string]json.RawMessage
	if err := json.Unmarshal([]byte(text), &probe); err != nil {
		return nil, &CliError{Message: "zepa check --json did not return JSON", Stdout: text}
	}
	if _, ok := probe["diagnostics"]; ok {
		var r CheckResult
		if err := json.Unmarshal([]byte(text), &r); err != nil {
			return nil, err
		}
		if r.Diagnostics == nil {
			r.Diagnostics = []Diagnostic{}
		}
		return &r, nil
	}
	var legacy struct {
		OK      bool    `json:"ok"`
		Project *string `json:"project"`
		Diagnostic
	}
	if err := json.Unmarshal([]byte(text), &legacy); err != nil {
		return nil, err
	}
	r := &CheckResult{OK: legacy.OK, Project: legacy.Project, Diagnostics: []Diagnostic{}}
	if !legacy.OK {
		d := legacy.Diagnostic
		if d.Severity == "" {
			d.Severity = "error"
		}
		r.Diagnostics = append(r.Diagnostics, d)
	}
	return r, nil
}

type Client struct {
	Binary         string
	BinaryArgs     []string // extra args before the subcommand (wrappers/tests)
	Timeout        time.Duration
	MaxOutputBytes int
	Dir            string
}

func NewClient() *Client {
	return &Client{Binary: "zepa", Timeout: 30 * time.Second, MaxOutputBytes: 8 << 20}
}

func (c *Client) RunRaw(ctx context.Context, args ...string) (*RawResult, error) {
	ctx, cancel := context.WithTimeout(ctx, c.Timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.Binary, append(append([]string{}, c.BinaryArgs...), args...)...) // no shell
	cmd.Dir = c.Dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, &CliError{Message: fmt.Sprintf("zepa %s timed out after %s", args[0], c.Timeout)}
	}
	if stdout.Len()+stderr.Len() > c.MaxOutputBytes {
		return nil, &CliError{Message: fmt.Sprintf("zepa %s output exceeded %d bytes", args[0], c.MaxOutputBytes)}
	}
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			return nil, &CliError{Message: fmt.Sprintf("cannot start zepa binary %q: %v", c.Binary, err)}
		}
	}
	return &RawResult{Code: code, Stdout: stdout.String(), Stderr: stderr.String()}, nil
}

// Check runs `zepa check --json <path>`; exit 2 (usage) is an error,
// exit 1 (diagnostics) is data in the result.
func (c *Client) Check(ctx context.Context, path string) (*CheckResult, error) {
	if path == "" {
		path = "."
	}
	r, err := c.RunRaw(ctx, "check", "--json", path)
	if err != nil {
		return nil, err
	}
	if r.Code == 2 {
		return nil, &CliError{Message: "zepa check usage error", Code: 2, Stdout: r.Stdout, Stderr: r.Stderr}
	}
	result, err := ParseCheckJSON(r.Stdout)
	if err != nil {
		return nil, err
	}
	result.ExitCode = r.Code
	return result, nil
}

func (c *Client) Run(ctx context.Context, file string, args ...string) (*RawResult, error) {
	return c.RunRaw(ctx, append([]string{"run", file}, args...)...)
}

func (c *Client) JSONCommand(ctx context.Context, args ...string) (int, json.RawMessage, error) {
	r, err := c.RunRaw(ctx, args...)
	if err != nil {
		return 0, nil, err
	}
	var payload json.RawMessage
	if json.Valid([]byte(r.Stdout)) {
		payload = json.RawMessage(r.Stdout)
	}
	return r.Code, payload, nil
}

func (c *Client) Test(ctx context.Context, path string) (int, json.RawMessage, error) {
	return c.JSONCommand(ctx, "test", "--json", path)
}
func (c *Client) Build(ctx context.Context, path string) (int, json.RawMessage, error) {
	return c.JSONCommand(ctx, "build", "--json", path)
}
func (c *Client) Doctor(ctx context.Context, dir string) (int, json.RawMessage, error) {
	args := []string{"doctor", "--json"}
	if dir != "" {
		args = append(args, dir)
	}
	return c.JSONCommand(ctx, args...)
}
func (c *Client) Lint(ctx context.Context, file string) (int, json.RawMessage, error) {
	return c.JSONCommand(ctx, "lint", "--json", file)
}
func (c *Client) Fmt(ctx context.Context, file string, check bool) (*RawResult, error) {
	args := []string{"fmt"}
	if check {
		args = append(args, "--check")
	}
	return c.RunRaw(ctx, append(args, "--json", file)...)
}
func (c *Client) Init(ctx context.Context, name string) (*RawResult, error) {
	return c.RunRaw(ctx, "init", name)
}
func (c *Client) Add(ctx context.Context, pkg string) (*RawResult, error) {
	return c.RunRaw(ctx, "add", pkg)
}
func (c *Client) Remove(ctx context.Context, pkg string) (*RawResult, error) {
	return c.RunRaw(ctx, "remove", pkg)
}
func (c *Client) Clean(ctx context.Context, path string) (*RawResult, error) {
	return c.RunRaw(ctx, "clean", path)
}
func (c *Client) Version(ctx context.Context) (string, error) {
	r, err := c.RunRaw(ctx, "--version")
	if err != nil {
		return "", err
	}
	if r.Code != 0 {
		return "", &CliError{Message: "zepa --version failed", Code: r.Code, Stdout: r.Stdout, Stderr: r.Stderr}
	}
	return string(bytes.TrimSpace([]byte(r.Stdout))), nil
}
