PROJECT_NAME != $(shell basename $(CURDIR))
.DEFAULT_GOAL := help

BIN = ./bin
TARGET = $(BIN)/md2gdoc

SOURCE_FILES := $(shell find . -name '*.go')

VERSION ?= $(shell git describe --tags --always --dirty --match=v* 2> /dev/null || echo v0)

$(BIN):
	@mkdir -p $@

.PHONY:phony

fmt: phony ## format the codes
	go fmt ./...

lint: phony fmt ## lint the codes
	staticcheck ./...

vet: lint fmt ## vet the codes
	go vet ./...

BINARY_DEPS = $(SOURCE_FILES) $(BIN) 
$(TARGET)-linux: $(BINARY_DEPS)
	@GOOS=linux GOARCH=386 go build \
-tags release \
-ldflags '-X main.Version=$(VERSION) -s -w' \
-o $@ ./main.go

$(TARGET): $(BINARY_DEPS)
	@go build \
-tags release \
-ldflags '-X main.Version=$(VERSION) -s -w' \
-o $@ ./main.go
	@echo "$(GREEN)Built $(TARGET) successfully.$(RESET)"

build: $(TARGET) ## build the binaries

clean: phony ## clean binaries
	@rm -rf $(BIN) && echo "$(GREEN)Cleaned binaries.$(RESET)"

GREEN  := $(shell tput -Txterm setaf 2)
RESET  := $(shell tput -Txterm sgr0)

help: phony ## print this help message
	@awk -F ':|##' '/^[^\t].+?:.*?##/ { printf "${GREEN}%-20s${RESET}%s\n", $$1, $$NF }' $(MAKEFILE_LIST)

