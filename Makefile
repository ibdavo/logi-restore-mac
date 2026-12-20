.PHONY: check
check:
	test -z "$$(gofmt -l *.go)"
	go vet ./...
	go test -count=1 -v ./...
	GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -o /dev/null .
	GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -o /dev/null .
