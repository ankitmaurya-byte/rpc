SHELL := /bin/bash

# ---- tool install --------------------------------------------------------
.PHONY: install-tools
install-tools:
	@echo ">> installing Go protoc plugins"
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install storj.io/drpc/cmd/protoc-gen-go-drpc@latest
	go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest
	@echo ">> NOTE: system 'protoc' binary required."
	@echo "   Ubuntu: sudo apt install -y protobuf-compiler"
	@echo "   macOS : brew install protobuf"

# ---- codegen -------------------------------------------------------------
PROTO_DIR := proto
OUT_DIR   := gen

.PHONY: gen
gen:
	@mkdir -p $(OUT_DIR)
	protoc -I $(PROTO_DIR) \
		--go_out=$(OUT_DIR) --go_opt=paths=source_relative \
		--go-grpc_out=$(OUT_DIR) --go-grpc_opt=paths=source_relative \
		--go-drpc_out=$(OUT_DIR) --go-drpc_opt=paths=source_relative \
		--connect-go_out=$(OUT_DIR) --connect-go_opt=paths=source_relative \
		$(PROTO_DIR)/greeter.proto
	@echo ">> generated in $(OUT_DIR)/"

# ---- run ------------------------------------------------------------------
.PHONY: grpc drpc jsonrpc connect client tidy clean
tidy:    ; go mod tidy
grpc:    ; go run ./cmd/grpc-server
drpc:    ; go run ./cmd/drpc-server
jsonrpc: ; go run ./cmd/jsonrpc-server
connect: ; go run ./cmd/connect-server
client:  ; go run ./cmd/client
clean:   ; rm -rf $(OUT_DIR)
