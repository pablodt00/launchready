# Launch model

`launchready.model.yaml` is the plan contract: the agent fills it and `validate_plan` checks it. It describes meaning (what healthy is, how we launch), not vendor queries.

Add `# yaml-language-server: $schema=../schemas/launchready.model.v1alpha1.json` at the top of a model file for editor support.

## Top-level fields

| Field | Notes |
|---|---|
| `apiVersion` | Must be `launchready.dev/v1alpha1`. |
| `service` | `name`, `owner`, `tier` (`tier-0`..`tier-3`), optional `dependencies`, `environments`, `links`. |
| `slis` | `id`, `type`, `signal` (OpenTelemetry semantic convention name) or `raw` (per-vendor query), `filters`, `good`, `total`, `percentile` (required for `latency`). |
| `slos` | `id`, `sli`, `target` (percent, 0 to 100 exclusive), `window` (`rolling` or `calendar`, default `rolling` / `30d`). |
| `alerts` | `id`, `kind` (`symptom`/`cause`), `severity`, `action`, `route`, `hours`, `escalation`, `condition`, `runbook`. |
| `runbooks` | `id`, `url`, `alerts`, `sections`, `todo` (markers for human-only content). |
| `rollout` | `strategy`, `stages`, `promote` and `kill` criteria that reference SLO ids, `rollback`. A failed gate means automatic rollback and a notification, never a page. |
| `assumptions` | `id`, `text`, `confidence` (`low`/`medium`/`high`). |
| `open_decisions` | `id`, `question`, optional `owner`: things a human must decide. |

Alert conditions are either `burn-rate` (an `slo` plus one or more `windows` with `long`, `short`, `rate`) or `threshold` (an `expr`).

## Defaults

Omitted SLO windows become `rolling` / `30d`. Omitted alert `hours.schedule` becomes `24x7` for tier-0 and tier-1, `business-hours` otherwise.

## Validation

`model.Load` rejects unknown fields and reports each problem with its line. Rules beyond the schema: ids are unique, every reference (SLI in SLO, SLO in alert or rollout, runbook in alert, alert in runbook) resolves, and critical alerts must have a runbook.

`model.Marshal` sorts lists by id, so the same model always serializes to the same bytes.

## Examples

- [HTTP API](../examples/http-api.model.yaml)
- [Async worker](../examples/worker.model.yaml)
- [Batch job](../examples/batch.model.yaml)

## Versioning

`v1alpha1` may change without notice. Breaking changes bump `apiVersion`, and the loader will reject versions it does not know.

## Not yet supported

Dashboard specs and OpenSLO import/export are deferred to v0.2 (see issue #2).
