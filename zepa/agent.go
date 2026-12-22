package zepa

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// AI-agent tool registry: deny-by-default, schema errors as data,
// audit log schema v1 (hashes only, never secret values).

func SHA256(value any) string {
	var text string
	if s, ok := value.(string); ok {
		text = s
	} else {
		b, _ := json.Marshal(value)
		text = string(b)
	}
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

// GrantCovers: "fs.read:./data" covers "./data" and "./data/x",
// not "./database".
func GrantCovers(grants []string, permission, resource string) bool {
	wanted := permission + ":" + resource
	for _, g := range grants {
		if g == wanted || strings.HasPrefix(wanted, g+"/") ||
			(resource == "" && g == permission+":") {
			return true
		}
	}
	return false
}

// InputSchema maps field -> type ("string"|"number"|"boolean"|"array"|"object").
// All listed fields are required.
type Tool struct {
	Name        string
	Description string
	InputSchema map[string]string
	Permission  string // default "pure"
	Timeout     time.Duration
	Retry       int
	Handler     func(input map[string]any) (any, error)
}

type AuditEvent struct {
	Seq        int    `json:"seq"`
	AgentID    string `json:"agent_id"`
	SessionID  string `json:"session_id"`
	Tool       string `json:"tool"`
	InputHash  string `json:"input_hash"`
	OutputHash string `json:"output_hash,omitempty"`
	Permission string `json:"permission"` // allowed|denied|not_checked
	Status     string `json:"status"`
	Error      string `json:"error,omitempty"`
	Attempts   int    `json:"attempts,omitempty"`
}

type ToolResult struct {
	OK         bool
	Output     any
	Error      string
	Missing    string
	Permission string
}

type ToolRegistry struct {
	Grants    []string
	MaxSteps  int
	AgentID   string
	SessionID string
	tools     map[string]Tool
	Audit     []AuditEvent
}

func NewToolRegistry(grants []string) *ToolRegistry {
	return &ToolRegistry{Grants: grants, MaxSteps: 50, AgentID: "agent",
		SessionID: "session", tools: map[string]Tool{}}
}

func (r *ToolRegistry) Define(t Tool) *ToolRegistry {
	if t.Permission == "" {
		t.Permission = "pure"
	}
	if t.Timeout == 0 {
		t.Timeout = 5 * time.Second
	}
	r.tools[t.Name] = t
	return r
}

func validateInput(schema map[string]string, input map[string]any) (missing, field string, ok bool) {
	for name, typ := range schema {
		v, present := input[name]
		if !present {
			return name, "", false
		}
		valid := true
		switch typ {
		case "string":
			_, valid = v.(string)
		case "number":
			_, valid = v.(float64)
		case "boolean":
			_, valid = v.(bool)
		case "array":
			_, valid = v.([]any)
		case "object":
			_, valid = v.(map[string]any)
		}
		if !valid {
			return "", name, false
		}
	}
	return "", "", true
}

func (r *ToolRegistry) Call(name string, input map[string]any, resource string) ToolResult {
	if input == nil {
		input = map[string]any{}
	}
	seq := len(r.Audit) + 1
	base := AuditEvent{Seq: seq, AgentID: r.AgentID, SessionID: r.SessionID,
		Tool: name, InputHash: SHA256(input)}
	record := func(e AuditEvent, res ToolResult) ToolResult {
		e.Seq, e.AgentID, e.SessionID, e.Tool, e.InputHash =
			base.Seq, base.AgentID, base.SessionID, base.Tool, base.InputHash
		r.Audit = append(r.Audit, e)
		return res
	}
	if seq > r.MaxSteps {
		return record(AuditEvent{Permission: "not_checked", Status: "budget_exceeded", Error: "max_steps"},
			ToolResult{Error: "budget_exceeded"})
	}
	tool, exists := r.tools[name]
	if !exists {
		return record(AuditEvent{Permission: "not_checked", Status: "unknown_tool", Error: name},
			ToolResult{Error: "unknown_tool"})
	}
	if missing, field, ok := validateInput(tool.InputSchema, input); !ok {
		errName := missing
		if errName == "" {
			errName = field
		}
		return record(AuditEvent{Permission: "not_checked", Status: "schema_error", Error: errName},
			ToolResult{Error: "schema_error", Missing: missing})
	}
	if !GrantCovers(r.Grants, tool.Permission, resource) {
		return record(AuditEvent{Permission: "denied", Status: "permission_denied", Error: tool.Permission},
			ToolResult{Error: "permission_denied", Permission: tool.Permission})
	}
	var lastErr error
	for attempt := 0; attempt <= tool.Retry; attempt++ {
		done := make(chan struct {
			out any
			err error
		}, 1)
		go func() {
			out, err := tool.Handler(input)
			done <- struct {
				out any
				err error
			}{out, err}
		}()
		select {
		case res := <-done:
			if res.err == nil {
				return record(AuditEvent{Permission: "allowed", Status: "ok",
					OutputHash: SHA256(res.out), Attempts: attempt + 1},
					ToolResult{OK: true, Output: res.out})
			}
			lastErr = res.err
		case <-time.After(tool.Timeout):
			lastErr = fmt.Errorf("timeout")
		}
	}
	code := "tool_error"
	if lastErr != nil && lastErr.Error() == "timeout" {
		code = "timeout"
	}
	return record(AuditEvent{Permission: "allowed", Status: code, Error: fmt.Sprint(lastErr)},
		ToolResult{Error: code})
}

func (r *ToolRegistry) Replay() []AuditEvent {
	out := make([]AuditEvent, len(r.Audit))
	copy(out, r.Audit)
	return out
}
