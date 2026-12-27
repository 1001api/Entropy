.PHONY: transjakarta

transjakarta:
	npm --prefix internal/dashboard/web run build
	go run ./cmd/entropy run --config examples/transjakarta/entropy.yaml

run:
	npm --prefix internal/dashboard/web run build
	go run ./cmd/entropy
