.PHONY: test vet fmt

test: ## run all API tests with the race detector
	go test -race -count=1 ./...

vet:
	gofmt -l . && go vet ./...

fmt:
	gofmt -w .
