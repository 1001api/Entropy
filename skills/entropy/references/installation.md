# Install the CLI

Installing the skill supplies instructions and an example. Check `entropy --help`
for `init`, `validate`, `dry-run` and `run` before reusing an existing binary.
For optional calibration, also check `entropy calibrate --help`.

For a source build, use an existing Entropy checkout or clone into a new
directory outside the application. Use the same revision as the skill when
available. Check the Go version in `go.mod` (currently 1.27.1). Dashboard
assets ship in the repository.

```sh
git clone https://github.com/1001api/Entropy.git
cd Entropy
go build -o entropy ./cmd/entropy
./entropy --help
```

Record the absolute binary path and return to the target application. Use
that path in place of `entropy` throughout the skill. For a new file,
`entropy init --config entropy.yaml` creates a one-user starter and refuses
to overwrite an existing file. Replace its demo endpoint before running.

## Try the local transit demo

Only for a requested demo, run `go run ./examples/transjakarta` from the
Entropy checkout. In another terminal there, run
`./entropy run --config examples/transjakarta/entropy.yaml --ephemeral`.
Verify that the sample API owns port 18080 and the dashboard shows
`127.0.0.1:18080` before starting the 1,000-rider example. Stop the simulation,
then interrupt both processes. Closing the browser leaves them running.

On the demo branch the transit example creates synthetic accounts, tickets
and wallet transactions. Keep the sample API on loopback. Its files under
`.entropy/transit` survive an ephemeral simulation. The API uses Jakarta wall
time even when rider decisions are accelerated.
