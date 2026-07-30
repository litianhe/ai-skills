# Top-level Makefile to build all MCP servers and collect binaries into /bin

BIN_DIR := bin

# find first-level subdirectories that contain a Makefile
# This lists directories like "service-name" for ./service-name/Makefile
SRV_DIRS := $(shell for d in */; do if [ -f "$${d}Makefile" ]; then echo "$${d%/}"; fi; done)

# Build in parallel when PARALLEL=1 . Example: `make all PARALLEL=1`.
PARALLEL ?= 1

.PHONY: all clean

all: $(BIN_DIR)
	@echo "Building servers: $(SRV_DIRS)"
	@sh -c 'if [ "$(PARALLEL)" = "1" ]; then \
		for d in $(SRV_DIRS); do \
			echo "-> building $${d} (parallel)"; \
			$(MAKE) -C $${d} build & \
		done; wait; \
	else \
		for d in $(SRV_DIRS); do \
			echo "-> building $${d}"; \
			$(MAKE) -C $${d} build || exit $$?; \
		done; \
	fi'

$(BIN_DIR):
	@mkdir -p $(BIN_DIR)

clean:
	@echo "Cleaning $(BIN_DIR) ..."
	@rm -rf $(BIN_DIR)/*
	@echo "Done."
