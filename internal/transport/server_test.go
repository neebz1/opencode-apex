package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	pb "github.com/neebz1/opencode-apex/pkg/apiproto"
)

func TestServeStdio_BasicRequest(t *testing.T) {
	bridge := NewV3Bridge()
	srv := NewServer(bridge)

	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      "1",
		"method":  "plan.start",
		"params": map[string]interface{}{
			"task": "add OAuth to login endpoint",
		},
	}

	reqBytes, _ := json.Marshal(req)
	r := bytes.NewReader(reqBytes)
	var out bytes.Buffer

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	err := srv.ServeStdio(ctx, r, &out)
	if err != nil && err != context.DeadlineExceeded {
		t.Fatalf("unexpected error: %v", err)
	}

	resp := out.String()
	if resp == "" {
		t.Fatal("expected response, got empty")
	}

	var parsed pb.Response
	if err := json.Unmarshal([]byte(resp), &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if parsed.Id != "1" {
		t.Errorf("expected id=1, got %s", parsed.Id)
	}

	if parsed.Error != nil {
		t.Errorf("unexpected error: %s", parsed.Error.Message)
	}
}

func TestServeStdio_UnknownMethod(t *testing.T) {
	bridge := NewV3Bridge()
	srv := NewServer(bridge)

	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      "2",
		"method":  "nonexistent.method",
		"params":  map[string]interface{}{},
	}

	reqBytes, _ := json.Marshal(req)
	r := bytes.NewReader(reqBytes)
	var out bytes.Buffer

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_ = srv.ServeStdio(ctx, r, &out)

	var parsed pb.Response
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if parsed.Error == nil {
		t.Fatal("expected error for unknown method")
	}

	if parsed.Error.Code != -32601 {
		t.Errorf("expected code -32601, got %d", parsed.Error.Code)
	}

	if !strings.Contains(parsed.Error.Message, "method not found") {
		t.Errorf("expected 'method not found' in error, got: %s", parsed.Error.Message)
	}
}

func TestServeStdio_MissingParams(t *testing.T) {
	bridge := NewV3Bridge()
	srv := NewServer(bridge)

	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      "3",
		"method":  "plan.start",
		"params":  map[string]interface{}{},
	}

	reqBytes, _ := json.Marshal(req)
	r := bytes.NewReader(reqBytes)
	var out bytes.Buffer

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_ = srv.ServeStdio(ctx, r, &out)

	var parsed pb.Response
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("failed to parse response: %v", err)
	}

	if parsed.Error == nil {
		t.Fatal("expected error for missing task")
	}

	if !strings.Contains(parsed.Error.Message, "missing required field") {
		t.Errorf("expected 'missing required field' in error, got: %s", parsed.Error.Message)
	}
}

func TestServeStdio_MultipleRequests(t *testing.T) {
	bridge := NewV3Bridge()
	srv := NewServer(bridge)

	req1 := map[string]interface{}{
		"jsonrpc": "2.0", "id": "10", "method": "plan.start",
		"params": map[string]interface{}{"task": "task A"},
	}
	req2 := map[string]interface{}{
		"jsonrpc": "2.0", "id": "11", "method": "plan.start",
		"params": map[string]interface{}{"task": "task B"},
	}

	var buf bytes.Buffer
	for _, req := range []interface{}{req1, req2} {
		b, _ := json.Marshal(req)
		buf.Write(b)
	}

	var out bytes.Buffer
	r := bytes.NewReader(buf.Bytes())

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_ = srv.ServeStdio(ctx, r, &out)

	// Should have two JSON objects concatenated
	decoder := json.NewDecoder(bytes.NewReader(out.Bytes()))
	count := 0
	for decoder.More() {
		var p pb.Response
		if err := decoder.Decode(&p); err != nil {
			break
		}
		count++
	}

	if count != 2 {
		t.Errorf("expected 2 responses, got %d", count)
	}
}

func TestRoundTrip_PlanStart(t *testing.T) {
	bridge := NewV3Bridge()
	srv := NewServer(bridge)

	// Simulate a round-trip: request → dispatch → response → parse
	req := map[string]interface{}{
		"jsonrpc": "2.0",
		"id":      "rt-1",
		"method":  "plan.start",
		"params": map[string]interface{}{
			"task": "implement OAuth",
		},
	}

	reqBytes, _ := json.Marshal(req)
	r := bytes.NewReader(reqBytes)
	var out bytes.Buffer

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	_ = srv.ServeStdio(ctx, r, &out)

	// Parse the response
	var parsed pb.Response
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("round-trip parse failed: %v", err)
	}

	// Verify the plan ID is present in the result
	if parsed.Result == nil {
		t.Fatal("expected result, got nil")
	}

	resultMap := parsed.Result.AsMap()
	if _, ok := resultMap["plan_id"]; !ok {
		t.Error("expected plan_id in result")
	}
}
