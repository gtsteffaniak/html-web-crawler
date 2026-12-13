test:
	CGO_ENABLED=0 go test -timeout 30s -cover ./...

test-race:
	go test -timeout 30s -race -cover ./...

build:
	CGO_ENABLED=0 go build ./...

lint:
	golangci-lint run ./...

docker:
	docker build -t html-web-crawler .