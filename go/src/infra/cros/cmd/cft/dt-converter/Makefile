build:
	@$(RM) -rf ./dt-converter
	go test ./...
	env CGO_ENABLED=0 go build -o ./dt-converter -- .

test:
	go test ./...

clean:
	$(RM) dt-converter

fmt:
	go fmt ./...
	golangci-lint run --fix ./...