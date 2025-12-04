build:
	@go build -o bin/REST-API ./cmd/main.go

test: 
	@go test -v ./...

run: build
	@./bin/REST-API