// Package transport implements the versioned JSON-RPC / gRPC surface for Apex.
//
// The server bridges the internal v3 event system to the proto contract,
// enabling external consumers (CLI, B2B, MCP) to interact with Apex
// through a stable, typed API.
package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"sync"

	pb "github.com/neebz1/opencode-apex/pkg/apiproto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
)

// Server serves the Apex transport contract over stdio or TCP.
type Server struct {
	pb.UnimplementedApexServiceServer

	mu      sync.RWMutex
	bridge  *V3Bridge
_methods map[string]handlerFunc
	lis     net.Listener
	grpcSrv *grpc.Server
}

type handlerFunc func(ctx context.Context, req *pb.Request) (*pb.Response, error)

// NewServer creates a transport server backed by the v3 bridge.
func NewServer(bridge *V3Bridge) *Server {
	s := &Server{
		bridge:  bridge,
		_methods: make(map[string]handlerFunc),
	}
	s.registerMethods()
	return s
}

// registerHandlers wires proto method names to internal handler functions.
func (s *Server) registerMethods() {
	s._methods["plan.start"] = s.handlePlanStart
	s._methods["plan.status"] = s.handlePlanStatus
	s._methods["plan.node.status"] = s.handlePlanNodeStatus
	s._methods["edit.apply"] = s.handleEditApply
	s._methods["verify.run"] = s.handleVerifyRun
	s._methods["memory.pack"] = s.handleMemoryPack
	s._methods["checkpoint.save"] = s.handleCheckpointSave
	s._methods["checkpoint.load"] = s.handleCheckpointLoad
}

// ── stdio mode ──────────────────────────────────────────────

// ServeStdio reads JSON-RPC from r and writes to w.
func (s *Server) ServeStdio(ctx context.Context, r io.Reader, w io.Writer) error {
	dec := json.NewDecoder(r)
	enc := json.NewEncoder(w)

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("decode request: %w", err)
		}

		resp := s.dispatch(ctx, raw)
		if err := enc.Encode(resp); err != nil {
			return fmt.Errorf("encode response: %w", err)
		}
	}
}

// ── TCP / gRPC mode ────────────────────────────────────────

// ServeTCP starts a gRPC server on the given address.
func (s *Server) ServeTCP(ctx context.Context, addr string) error {
	var err error
	s.lis, err = net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", addr, err)
	}

	s.grpcSrv = grpc.NewServer()
	pb.RegisterApexServiceServer(s.grpcSrv, s)

	errCh := make(chan error, 1)
	go func() {
		if err := s.grpcSrv.Serve(s.lis); err != nil {
			errCh <- fmt.Errorf("grpc serve: %w", err)
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		s.grpcSrv.GracefulStop()
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}

// ── gRPC service methods ───────────────────────────────────

func (s *Server) PlanStart(ctx context.Context, req *pb.PlanStartRequest) (*pb.PlanStartResponse, error) {
	plan, err := s.bridge.StartPlan(ctx, req.Task)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "start plan: %v", err)
	}
	return &pb.PlanStartResponse{PlanId: plan.Id, NodeCount: int32(len(plan.Nodes))}, nil
}

func (s *Server) PlanStatus(ctx context.Context, req *pb.PlanStatusRequest) (*pb.PlanStatusResponse, error) {
	plan, err := s.bridge.GetPlan(ctx, req.PlanId)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "plan %s: %v", req.PlanId, err)
	}
	return &pb.PlanStatusResponse{Plan: plan}, nil
}

func (s *Server) VerifyRun(ctx context.Context, req *pb.VerifyRunRequest) (*pb.VerifyRunResponse, error) {
	result, err := s.bridge.RunVerify(ctx, req.Manifest)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "verify run: %v", err)
	}
	return &pb.VerifyRunResponse{Result: result}, nil
}

// ── internal dispatch (stdio mode) ─────────────────────────

func (s *Server) dispatch(ctx context.Context, raw json.RawMessage) *pb.Response {
	var req pb.Request
	if err := protojson.Unmarshal(raw, &req); err != nil {
		return errorResponse(nil, -32700, "parse error: "+err.Error())
	}

	handler, ok := s._methods[req.Method]
	if !ok {
		return errorResponse(req.Id, -32601, "method not found: "+req.Method)
	}

	resp, err := handler(ctx, &req)
	if err != nil {
		return errorResponse(req.Id, -32603, err.Error())
	}
	return resp
}

func errorResponse(id string, code int, msg string) *pb.Response {
	return &pb.Response{
		Id: id,
		Error: &pb.Error{
			Code:    int32(code),
			Message: msg,
		},
	}
}
