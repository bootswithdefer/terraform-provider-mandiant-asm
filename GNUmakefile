default: fmt lint install generate

build: lint fmt
	go build -v ./...

install: build
	go install -v ./...

lint:
	golangci-lint run

generate: lint fmt
	cd tools; go generate ./...

fmt: lint
	gofmt -s -w -e .

test: build
	go test -v -cover -timeout=120s -parallel=10 ./...

testacc: build
	TF_ACC=1 go test -v -cover -timeout 120m ./...

.PHONY: fmt lint test testacc build install generate
