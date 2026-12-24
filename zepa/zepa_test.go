package zepa

import "testing"

func TestParseCheckV1AndLegacy(t *testing.T) {
	r, err := ParseCheckJSON(`{"ok":false,"schema":"zepa.check","schema_version":1,"diagnostics":[{"code":"ZEPA-TYPE-001","severity":"error","file":"main.zp","line":1,"column":1,"message":"mismatch"}]}`)
	if err != nil || r.OK || *r.Diagnostics[0].Code != "ZEPA-TYPE-001" {
		t.Fatalf("v1: %+v %v", r, err)
	}
	r, err = ParseCheckJSON(`{"ok":false,"code":"ZEPA-TYPE-001","line":2,"message":"mismatch"}`)
	if err != nil || r.SchemaVersion != nil || *r.Diagnostics[0].Line != 2 {
		t.Fatalf("legacy: %+v %v", r, err)
	}
	if _, err = ParseCheckJSON("nope"); err == nil {
		t.Fatal("non-JSON must error")
	}
}

func TestAgentGrantedDeniedSchema(t *testing.T) {
	r := NewToolRegistry([]string{"fs.read:./data", "pure:"})
	r.Define(Tool{Name: "read_note", InputSchema: map[string]string{"path": "string"},
		Permission: "fs.read", Handler: func(i map[string]any) (any, error) { return i["path"], nil }})
	r.Define(Tool{Name: "write_note", InputSchema: map[string]string{"path": "string", "content": "string"},
		Permission: "fs.write", Handler: func(i map[string]any) (any, error) { return true, nil }})
	r.Define(Tool{Name: "summarize", InputSchema: map[string]string{"text": "string"},
		Handler: func(i map[string]any) (any, error) { return "hi", nil }})
	if !r.Call("read_note", map[string]any{"path": "./data/n.txt"}, "./data/n.txt").OK {
		t.Fatal("granted read must run")
	}
	if r.Call("write_note", map[string]any{"path": "./data/n.txt", "content": "x"}, "./data/n.txt").Error != "permission_denied" {
		t.Fatal("ungranted write must deny")
	}
	bad := r.Call("summarize", map[string]any{}, "")
	if bad.Error != "schema_error" || bad.Missing != "text" {
		t.Fatalf("schema: %+v", bad)
	}
	if len(r.Audit) != 3 || r.Audit[0].Permission != "allowed" ||
		r.Audit[1].Permission != "denied" || r.Audit[2].Permission != "not_checked" {
		t.Fatalf("audit: %+v", r.Audit)
	}
}

func TestGrantCovers(t *testing.T) {
	if !GrantCovers([]string{"fs.read:./data"}, "fs.read", "./data/a/b") {
		t.Fatal("prefix grant")
	}
	if GrantCovers([]string{"fs.read:./data"}, "fs.read", "./database") {
		t.Fatal("sibling must not match")
	}
}

func TestDefaultBinaryIsZepa(t *testing.T) {
	if NewClient().Binary != "zepa" {
		t.Fatal("default binary must be zepa")
	}
}
