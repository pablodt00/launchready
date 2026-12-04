# 2. Deterministic core plus AI layer

Status: accepted

## Context

Agents are good at exploring repos and drafting, but their output varies between runs and cannot be trusted blindly.

## Decision

The repo holds a deterministic core (neutral model, validation, report). The AI layer (agent, plugin) fills the model and writes vendor config. The AI never bypasses validation.

## Consequences

Same input gives the same findings and the core is testable. Quality of the drafts depends on the agent and the criteria.
