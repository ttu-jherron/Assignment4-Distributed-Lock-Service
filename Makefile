# ============================
# Distributed Lock Service
# Makefile
# ============================

# Go commands
GO=go

# Directories
SERVER_DIR=server
CLIENT_DIR=client

# Output binaries
SERVER_BIN=lock_server
CLIENT_BIN=lock_client

# Default target
all: build

# ----------------------------
# Build targets
# ----------------------------

build: server client

server:
	$(GO) build -o $(SERVER_BIN) ./$(SERVER_DIR)

client:
	$(GO) build -o $(CLIENT_BIN) ./$(CLIENT_DIR)

# ----------------------------
# Run targets
# ----------------------------

run-server:
	$(GO) run ./$(SERVER_DIR)

run-client:
	$(GO) run ./$(CLIENT_DIR) $(ARGS)

# Example:
# make run-client ARGS="client1 file_A LOCK WRITE:Hello READ UNLOCK"

# ----------------------------
# Clean
# ----------------------------

clean:
	rm -f $(SERVER_BIN) $(CLIENT_BIN)

.PHONY: all build server client run-server run-client clean
