.PHONY: fmt vet test build-linux

fmt:
	gofmt -w $$(git ls-files '*.go')

vet:
	GOWORK=off go vet ./...

test:
	GOWORK=off go test ./...

build-linux:
	GOWORK=off GOOS=linux GOARCH=amd64 go build -o dist/lyncea-linux-amd64 ./cmd/lyncea
	GOWORK=off GOOS=linux GOARCH=arm64 go build -o dist/lyncea-linux-arm64 ./cmd/lyncea
