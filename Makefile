APP_NAME := general-framework
BIN_DIR  := bin

.PHONY: run build test vet clean

run:
	go run . -config etc/config.toml

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN_DIR)/$(APP_NAME) .

test:
	go test -race -v ./...

vet:
	go vet ./...

clean:
	rm -rf $(BIN_DIR)
