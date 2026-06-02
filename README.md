# OpenCode Apex

v4 architecture blueprint for OpenCode — the open-source AI coding engine.

## What This Is

A tracking repo for the Apex Codebase initiative: a ground-up architectural overhaul transforming OpenCode from a linear agent into a DAG-planned, reflexion-driven, sandbox-verified coding platform with first-class B2B integration.

## Architecture Overview

```
┌─────────────────────────────────────────────────────────────────────┐
│                       EVENT BUS (typed topics)                       │
│  ctx.snapshot | plan.node_added | tool.request | tool.result |       │
│  edit.applied | test.outcome | reflexion.delta | user.input          │
└─────────────────────────────────────────────────────────────────────┘
     │           │            │           │            │          │
┌────────┐  ┌────────┐  ┌─────────┐  ┌──────────┐  ┌────────┐  ┌────────┐
│  CORE  │  │  PLAN  │  │  TOOL   │  │ EDITOR   │  │VERIFY  │  │ MEMORY │
│ (LLM   │  │ GRAPH  │  │ ROUTER  │  │ (AST/diff│  │(sandbox│  │(vector │
│ router)│  │ (DAG)  │  │ (MCP)   │  │ engine)  │  │ runner)│  │ + file)│
└────────┘  └────────┘  └─────────┘  └──────────┘  └────────┘  └────────┘
                                  ↘
                              ┌──────────┐
                              │ REFLEXION│
                              │ (self-   │
                              │  critic) │
                              └──────────┘
```

## Milestones

| Milestone | Focus | PRs |
|-----------|-------|-----|
| M1 | Foundation — proto extraction, DAG planner, symbol grounding | #1, #2, #3 |
| M2 | Self-Correction — sandbox runner, reflexion loop, tiered memory | #4, #5, #6 |
| M3 | B2B Surface — typed SDKs, inbound MCP server | #7, #8 |
| M4 | Hardening — eval suite, v3→v4 cutover | #9, #10 |

## Decisions Locked

- **Sandbox:** Docker + bwrap (`bubblewrap` as isolation primitive, `--unshare-net` default-on)
- **Vector store:** Qdrant (single-binary for dev, external cluster for B2B tenants)
- **Migration:** Strangler fig — v3 and v4 coexist behind `apex.experimental.v4` feature flag

## License

Apache-2.0
