# Entropy

Entropy models HTTP visitors with routines, preferences and memory. For installation,
API discovery, scenario authoring or simulation help, follow the
[Entropy skill](skills/entropy/SKILL.md). Work in the target application's directory
when creating its scenario. Keep the Entropy source checkout separate.

## Working on Entropy

- Check CLI behavior in `cmd/entropy/`, YAML parsing and references in
  `internal/config/`, and visitor decisions in `internal/simulation/`.
- Build with `go build -o entropy ./cmd/entropy`. Run `go test ./...` with
  port 8080 free. For dashboard edits, follow [Development](README.md#development)
  to rebuild embedded assets before compiling Go.
- When changing scenario syntax or behavior, check the starter, relevant
  `examples/`, dashboard docs and skill references. Keep the skill usable when
  installed alone. Run `./entropy validate --config skills/entropy/assets/catalog.yaml`
  and `./entropy dry-run --config skills/entropy/assets/catalog.yaml`.

Use disposable targets and test accounts. Keep worlds, backups and credentials
out of Git. A timed run starts real traffic immediately.
