package transport

import (
	"context"
	"fmt"
	"sync"
	"time"

	pb "github.com/neebz1/opencode-apex/pkg/apiproto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// V3Bridge bridges the internal v3 event system to the proto contract.
// It manages plan state in-memory and will eventually connect to the
// real v3 execution engine behind the v4 feature flag.
type V3Bridge struct {
	mu     sync.RWMutex
	plans  map[string]*pb.Plan
	events []pb.Event
}

// NewV3Bridge creates a new bridge instance.
func NewV3Bridge() *V3Bridge {
	return &V3Bridge{
		plans:  make(map[string]*pb.Plan),
		events: make([]pb.Event, 0, 1024),
	}
}

// StartPlan creates a new plan for the given task.
func (b *V3Bridge) StartPlan(ctx context.Context, task string) (*pb.Plan, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	planID := fmt.Sprintf("plan_%d", time.Now().UnixNano())
	now := timestamppb.Now()

	plan := &pb.Plan{
		Id:        planID,
		Task:      task,
		Nodes:     make([]*pb.PlanNode, 0),
		Edges:     make([]*pb.PlanEdge, 0),
		CreatedAt: now,
		UpdatedAt: now,
	}

	b.plans[planID] = plan

	// Emit event
	b.events = append(b.events, pb.Event{
		Id:        fmt.Sprintf("evt_%d", len(b.events)),
		Topic:     "plan.created",
		Timestamp: now,
	})

	return plan, nil
}

// GetPlan retrieves a plan by ID.
func (b *V3Bridge) GetPlan(ctx context.Context, planID string) (*pb.Plan, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	plan, ok := b.plans[planID]
	if !ok {
		return nil, fmt.Errorf("plan not found: %s", planID)
	}
	return plan, nil
}

// GetPlanNode retrieves a specific node from a plan.
func (b *V3Bridge) GetPlanNode(ctx context.Context, planID, nodeID string) (*pb.PlanNode, error) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	plan, ok := b.plans[planID]
	if !ok {
		return nil, fmt.Errorf("plan not found: %s", planID)
	}

	for _, node := range plan.Nodes {
		if node.Id == nodeID {
			return node, nil
		}
	}
	return nil, fmt.Errorf("node not found: %s", nodeID)
}

// RunVerify executes a verification command in the sandbox.
// Placeholder — actual implementation is in PR-4.
func (b *V3Bridge) RunVerify(ctx context.Context, manifest *pb.SandboxManifest) (*pb.VerifyResult, error) {
	return nil, fmt.Errorf("verify.run not yet implemented (PR-4)")
}

// Events returns all emitted events (for testing).
func (b *V3Bridge) Events() []pb.Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]pb.Event, len(b.events))
	copy(out, b.events)
	return out
}
