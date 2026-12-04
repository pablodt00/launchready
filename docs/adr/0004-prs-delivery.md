# 4. Pull requests as the primary delivery mechanism

Status: accepted

## Context

Changes to production monitoring and rollout need review and an audit trail.

## Decision

Output reaches users as pull requests, and as tickets for gaps launchready cannot close. Delivery is performed by the agent in the current direction (ADR 0006).

## Consequences

Humans stay in the loop and changes are reviewable. Direct apply to vendor APIs is out of scope.
