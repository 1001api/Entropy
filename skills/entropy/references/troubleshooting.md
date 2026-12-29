# Diagnose a scenario

| Symptom | What to check |
| --- | --- |
| Unknown field or invalid YAML | Check the reported file and action, indentation, duplicate keys and CLI revision. Quote clock strings and expressions containing YAML punctuation. |
| Missing file | Resolve feature, account and dataset paths from the main YAML directory. Check that external feature files start with `actions`. |
| Zero weight | `dry-run` previews one fresh visitor at the current local time. Check `missing=`, `requires`, modifiers and base weight. A locked detail action is expected until discovery supplies its ID. |
| All actions locked | Trace prerequisites for cycles. Restore a reachable entry action. For later steps, check that an earlier response supplies each `resolved-at-step` input. |
| Expected pause missing | Check the final successful response for a positive number at `think_time.from`. Set `multiplier` and `cap` on the parent action. A metric such as `words` only records a count. Check visit budgets and time scale. |
| Calibration suggests no change | The current defaults matched or beat the fit on the validation period. Timing and departure odds are evaluated separately. Action-level timing overrides still take precedence. |
| Dashboard idle | Check Start state, simulated hour, awake windows, routines, arrival spread and cooldowns before raising load. |
| Repeated auth failures | Check test accounts, registration, cookies, token shape and target origin. Avoid logging credentials. |
| Missing returning visitors | Check the original config, resolved database path, `--world` name (default `default`) and whether the prior run was ephemeral. |
| Blocked write | Check whether the backend applied the request before retrying. Inspect `entropy unblock --help` for a verified action. Reserve `reconcile` for a confirmed backend reset. |

Re-run validation and preview after edits. Report unresolved assumptions
separately from observed errors. Preserve the world and backups during diagnosis.
