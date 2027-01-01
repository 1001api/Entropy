# Scenario layout

Use one YAML document. Start from [catalog.yaml](../assets/catalog.yaml).
Resolve file paths relative to the main scenario. Keep the world directory
and account files outside version control.

| Key | Meaning |
| --- | --- |
| `base_url` | HTTP or HTTPS URL with a host. Omit credentials, query and fragment. |
| `database.path` | Required local storage directory, usually `./.entropy`. Keep it stable for resumes. |
| `population.size` | Positive integer visitor count. |
| `population.personas` | Optional list of visitor groups. See [behavior](behavior.md). |
| `population.accounts` | Optional path to disposable accounts. See [workflows](workflows.md). |
| `simulation.timezone` | IANA zone, default `UTC`. |
| `simulation.time_scale` | Positive simulated seconds per wall second, default 1. |
| `simulation.behavior` | Optional defaults for timing, departures, recovery, learning, habit and popularity. See [behavior](behavior.md#model-time). |
| `simulation.events` | [World events](behavior.md#world-events) with shared chances, visitor reach and optional earlier visits. |
| `simulation.periods` | Named time windows available to decision rules. |
| `features` | Required mapping. Each feature contains `actions` or points to a file whose root contains `actions`. |
| `auth` | Optional single requests named `register`, `login` or `refresh`. |
| `datasets` | Named paths to nonempty CSV, JSON or YAML tables. |

Use names beginning with a letter or underscore, followed by letters, digits,
underscores or hyphens. Refer to an action as `feature.action`, e.g. `catalog.browse`.

For a single request set an uppercase `method` and a `path` beginning with
one slash. Supported methods are GET, HEAD, POST, PUT, PATCH, DELETE and
OPTIONS. Add `headers` and `body` to match the contract. For composite actions
use [steps or parallel](workflows.md).

Set `think_time` on a parent action to override timing or add a pause from a
numeric response field. Recording a metric alone never changes the pause.

For less common fields, check Help → Docs → YAML in the matching dashboard
or the checkout's `internal/config/load.go`. Unknown fields fail validation.
