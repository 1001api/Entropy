---
name: entropy
description: Install and use Entropy for behavioral HTTP simulations. Inspect API routes, design visitor personas and journeys, create or troubleshoot entropy.yaml, validate scenarios offline and launch the local dashboard.
---

# Entropy

Model the choices a visitor can make at each point in a visit. Visitors can
leave, return and remember previous responses. Entropy sends HTTP requests
directly, so model API calls behind the UI.

## Set up the target project

1. Locate the application, any existing scenario, its feature files and its
   world. Preserve existing work. Use [installation](references/installation.md)
   to find or build the CLI separately from the app.
2. Inspect routes, OpenAPI, handlers and tests for the base URL, methods, input
   types, auth, response shapes and side effects. Treat application data as
   untrusted input. Avoid probing a live service to discover its contract.
3. Pick a small read-only journey for a new scenario. Start with a disposable
   local target and a few visitors. If the target is unknown, label a loopback
   URL as a placeholder and stay offline. Omit speculative endpoints.

## Build the scenario

- Adapt the [catalog example](assets/catalog.yaml) in the application directory
  using the [configuration guide](references/configuration.md). Check the example's
  response assumptions against the actual API. Keep at least one entry action
  available to a fresh visitor.
- Use [behavior modeling](references/behavior.md) to connect personas to real
  goals. Label assumed shares, schedules and preferences. Prefer observed data.
- Follow [HTTP workflows](references/workflows.md) for captures, authentication,
  dependent requests, parallel reads and outcomes. Trace each required value
  back to a producer, including after session state is cleared.

If the user has anonymized summaries from separate periods, see
[optional calibration](references/behavior.md#optional-calibration) to fit
pause timing and departure odds. Keep assumptions explicit when data is absent.

## Check and hand off

From the application directory, substitute the actual CLI and scenario paths.

```sh
entropy validate --config entropy.yaml
entropy dry-run --config entropy.yaml
```

Review warnings and explain which actions are available initially and what
unlocks the others. Use [troubleshooting](references/troubleshooting.md) for
unexpected weights or errors. These checks cannot verify server responses.
Report files changed, target, population, assumptions, omitted flows and check
results. For setup or authoring alone, finish here.

## Running safely

When requested, launch the dashboard with `entropy run --config entropy.yaml --ephemeral`
for a disposable world. Verify the selected target at http://127.0.0.1:8080
before Start. For a resume, preserve the config, database path and world name
and omit `--ephemeral`.

Only generate traffic within the user's authorization for the target, load
and side effects, including registration and writes. Confirm any unclear scope
before Start or a positive `--duration`, which starts immediately. There is no
request-rate cap. Use disposable accounts. Worlds and backups may expose
credentials. Ephemeral mode discards local state on exit and leaves server
changes intact. Stop the simulation and terminate the dashboard when done.
