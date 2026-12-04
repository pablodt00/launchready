# launchready

An open source knowledge and validation layer that helps AI coding agents get a service ready to go live.

Agents can already write PromQL, Terraform or Argo manifests. What they lack is consistent judgement (which SLIs matter, what should page a human, how fast to roll out) and a way to check what they produced. launchready supplies both, through MCP and a CLI.

## How it works

**Input.** A design doc and the service's repos, explored by your agent.

**Process.**
1. The agent reads versioned **criteria** describing what good monitoring and rollout look like.
2. It drafts a **plan** (monitoring, alerting, runbooks, rollout) following a neutral schema.
3. launchready **validates** the plan deterministically: same input, same findings.

**Output.** Findings with remediation for every gap, and a readiness report. The agent writes vendor-specific config and opens the PRs. launchready never trusts the draft; it checks it.

## Status

Pre-alpha, milestone v0.1. Only the project skeleton exists:

```
go build ./cmd/launchready
./launchready version
```

## Roadmap

See the [issues](https://github.com/pablodt00/launchready/issues). The decision record behind the direction is [ADR 0006](docs/adr/0006-ai-first-mcp-direction.md).

## License

Apache-2.0
