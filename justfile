build:
	go build -trimpath -o bin/vdl ./cmd/vdl

test:
	go test ./...

check: test
	go vet ./...
	test -z "$(gofmt -l cmd internal)"
