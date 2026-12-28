BIN_DIR=./bin
BIN=$(BIN_DIR)/winston
SRC=$(shell find . -name '*.go')
MAIN=cmd/winston/main.go

.PHONY: all clean build run debug
all: build
clean:
	rm -r $(BIN_DIR) || true
$(BIN): $(MAIN) $(SRC) go.mod
	go mod tidy
	go mod download
	go build -o $@ $<
build: $(BIN)
run: $(BIN)
	$<	
debug: $(BIN)
	DEBUG=1 $< 
