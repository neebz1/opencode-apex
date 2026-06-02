package transport

import (
	"context"
	"fmt"

	pb "github.com/neebz1/opencode-apex/pkg/apiproto"
	"google.golang.org/protobuf/types/known/structpb"
)

// ── Plan handlers ──────────────────────────────────────────

func (s *Server) handlePlanStart(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	task, ok := req.Params.AsMap()["task"].(string)
	if !ok || task == "" {
		return errorResponse(req.Id, -32602, "missing required field: task"), nil
	}

	plan, err := s.bridge.StartPlan(ctx, task)
	if err != nil {
		return errorResponse(req.Id, -32603, fmt.Sprintf("start plan: %v", err)), nil
	}

	result, _ := structpb.NewStruct(map[string]interface{}{
		"plan_id":    plan.Id,
		"node_count": len(plan.Nodes),
	})

	return &pb.Response{
		Id:     req.Id,
		Result: result,
	}, nil
}

func (s *Server) handlePlanStatus(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	planID, ok := req.Params.AsMap()["plan_id"].(string)
	if !ok || planID == "" {
		return errorResponse(req.Id, -32602, "missing required field: plan_id"), nil
	}

	plan, err := s.bridge.GetPlan(ctx, planID)
	if err != nil {
		return errorResponse(req.Id, -32603, fmt.Sprintf("get plan: %v", err)), nil
	}

	result, _ := structpb.NewStruct(map[string]interface{}{
		"plan_id": plan.Id,
		"task":    plan.Task,
		"nodes":   len(plan.Nodes),
		"edges":   len(plan.Edges),
	})

	return &pb.Response{
		Id:     req.Id,
		Result: result,
	}, nil
}

func (s *Server) handlePlanNodeStatus(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	params := req.Params.AsMap()
	planID, _ := params["plan_id"].(string)
	nodeID, _ := params["node_id"].(string)

	if planID == "" || nodeID == "" {
		return errorResponse(req.Id, -32602, "missing required fields: plan_id, node_id"), nil
	}

	node, err := s.bridge.GetPlanNode(ctx, planID, nodeID)
	if err != nil {
		return errorResponse(req.Id, -32603, fmt.Sprintf("get node: %v", err)), nil
	}

	result, _ := structpb.NewStruct(map[string]interface{}{
		"node_id": node.Id,
		"type":    node.Type.String(),
		"state":   node.State.String(),
		"attempt": node.Attempt,
	})

	return &pb.Response{
		Id:     req.Id,
		Result: result,
	}, nil
}

// ── Edit handler ───────────────────────────────────────────

func (s *Server) handleEditApply(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	// Placeholder — actual edit logic is in the editor service (PR-3)
	return errorResponse(req.Id, -32601, "edit.apply not yet implemented"), nil
}

// ── Verify handler ─────────────────────────────────────────

func (s *Server) handleVerifyRun(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	// Placeholder — actual verify logic is in the sandbox service (PR-4)
	return errorResponse(req.Id, -32601, "verify.run not yet implemented"), nil
}

// ── Memory handler ─────────────────────────────────────────

func (s *Server) handleMemoryPack(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	// Placeholder — actual memory logic is in the memory service (PR-6)
	return errorResponse(req.Id, -32601, "memory.pack not yet implemented"), nil
}

// ── Checkpoint handlers ────────────────────────────────────

func (s *Server) handleCheckpointSave(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	// Placeholder — actual checkpoint logic is in the plan service (PR-2)
	return errorResponse(req.Id, -32601, "checkpoint.save not yet implemented"), nil
}

func (s *Server) handleCheckpointLoad(ctx context.Context, req *pb.Request) (*pb.Response, error) {
	// Placeholder — actual checkpoint logic is in the plan service (PR-2)
	return errorResponse(req.Id, -32601, "checkpoint.load not yet implemented"), nil
}
