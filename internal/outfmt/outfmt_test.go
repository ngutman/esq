package outfmt

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestWriteJSON_ResultsOnly(t *testing.T) {
	ctx := WithMode(context.Background(), Mode{JSON: true})
	ctx = WithJSONTransform(ctx, JSONTransform{ResultsOnly: true})

	var buf bytes.Buffer
	payload := map[string]any{
		"meta":    map[string]any{"total": 1},
		"results": []map[string]any{{"field": "value"}},
	}
	if err := WriteJSON(ctx, &buf, payload); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var decoded []map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if len(decoded) != 1 || decoded[0]["field"] != "value" {
		t.Fatalf("unexpected decoded payload: %#v", decoded)
	}
}

func TestWriteJSON_Select(t *testing.T) {
	ctx := WithMode(context.Background(), Mode{JSON: true})
	ctx = WithJSONTransform(ctx, JSONTransform{Select: []string{"a.b", "c"}})

	var buf bytes.Buffer
	payload := map[string]any{"a": map[string]any{"b": 1, "x": 2}, "c": 3, "d": 4}
	if err := WriteJSON(ctx, &buf, payload); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if len(decoded) != 2 || decoded["a.b"].(float64) != 1 || decoded["c"].(float64) != 3 {
		t.Fatalf("unexpected decoded payload: %#v", decoded)
	}
}

func TestGetAtPath(t *testing.T) {
	value, ok := GetAtPath(map[string]any{"a": []any{map[string]any{"b": "ok"}}}, "a.0.b")
	if !ok || value != "ok" {
		t.Fatalf("unexpected path resolution: %v %v", value, ok)
	}
}
