# 6. AI-first MCP direction with a criteria pack

Status: accepted

## Context

Coding agents can already generate vendor output. They lack consistent judgement and a way to check results (see issue #20).

## Decision

launchready is a knowledge and validation layer exposed through MCP and a CLI. It provides versioned criteria, a plan contract (schema and templates), deterministic validation with a readiness report, and an MCP server. The agent does discovery, asks the human, drafts the plan and writes vendor output. Adapters, discovery detectors, multi-repo delivery and tickets are deferred.

## Consequences

Smaller core and faster value, at the cost of depending on agents for generation. Packaging (goreleaser, SBOM, container image, Homebrew) is postponed to v1.0 (#19).
