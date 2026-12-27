.PHONY: transjakarta

transjakarta:
	npm --prefix internal/dashboard/web run build
	go run ./cmd/sim run --config examples/transjakarta/sim.yaml

run:
	npm --prefix internal/dashboard/web run build
	go run ./cmd/sim
