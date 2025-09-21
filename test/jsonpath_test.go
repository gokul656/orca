package test

import (
	_ "embed"
	"encoding/json"
	"testing"

	"github.com/oliveagle/jsonpath"
)

//go:embed sample_workflow.json
var buffer []byte

func TestJsonPath(t *testing.T) {
	var json_data interface{}
	if err := json.Unmarshal(buffer, &json_data); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	res, err := jsonpath.JsonPathLookup(json_data, "$.tasks[0].name")
	if err != nil {
		t.Fatalf("jsonpath lookup error: %v", err)
	}

	want := "platform_notify_user"
	got, ok := res.(string)
	if !ok {
		t.Fatalf("expected string, got %T: %#v", res, res)
	}
	if got != want {
		t.Errorf("unexpected result: got %q, want %q", got, want)
	}
}
