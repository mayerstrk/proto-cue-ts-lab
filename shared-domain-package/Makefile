ROOT := $(abspath ..)
CUE_DIR := cue
GEN_DIR := gen
GEN_TS_DIR := $(GEN_DIR)/ts
GEN_PROTO_DIR := $(GEN_DIR)/proto
BIN_DIR := .bin
GOCACHE_DIR := .gocache
CUE2PROTO_DIR := $(ROOT)/cue2proto
CUETSY := $(BIN_DIR)/cuetsy

CUE_FILES := $(wildcard $(CUE_DIR)/*.cue)
TS_FILES := $(patsubst $(CUE_DIR)/%.cue,$(GEN_TS_DIR)/%.ts,$(CUE_FILES))
PROTO_FILES := $(patsubst $(CUE_DIR)/%.cue,$(GEN_PROTO_DIR)/%.proto,$(CUE_FILES))

.PHONY: help setup tools gen regen gen-ts gen-proto clean clean-all

help:
	@echo "make setup      # install local tools"
	@echo "make gen        # generate ts and proto from cue/"
	@echo "make regen      # force a fresh regenerate with logs"
	@echo "make gen-ts     # generate ts into gen/ts/"
	@echo "make gen-proto  # generate proto into gen/proto/"
	@echo "make clean      # remove generated files and local caches"
	@echo "make clean-all  # also remove demo build outputs and temp caches"

setup: $(CUETSY)

tools: setup

gen: gen-ts gen-proto

regen: clean gen

gen-ts: $(TS_FILES)

gen-proto: $(PROTO_FILES)

$(CUETSY):
	@echo "[setup] installing cuetsy into $(BIN_DIR)"
	@mkdir -p $(BIN_DIR)
	@GOBIN=$(abspath $(BIN_DIR)) go install github.com/grafana/cuetsy/cmd/cuetsy@v0.1.11
	@echo "[setup] installed $(CUETSY)"

$(GEN_TS_DIR):
	@mkdir -p $(GEN_TS_DIR)

$(GEN_PROTO_DIR):
	@mkdir -p $(GEN_PROTO_DIR)

$(GOCACHE_DIR):
	@mkdir -p $(GOCACHE_DIR)

$(GEN_TS_DIR)/%.ts: $(CUE_DIR)/%.cue | $(CUETSY) $(GEN_TS_DIR)
	@echo "[ts] reading $<"
	@$(CUETSY) -c $< -d $@ -e
	@echo "[ts] wrote   $@"

$(GEN_PROTO_DIR)/%.proto: $(CUE_DIR)/%.cue | $(GEN_PROTO_DIR) $(GOCACHE_DIR)
	@echo "[proto] reading $<"
	@cd $(CUE2PROTO_DIR) && GOCACHE=$(abspath $(ROOT)/shared-domain-package/$(GOCACHE_DIR)) go run . $(abspath $<) $(abspath $@)
	@echo "[proto] wrote   $@"

clean:
	@rm -rf $(GEN_DIR) $(BIN_DIR) $(GOCACHE_DIR)
	@echo "[clean] removed generated files and local caches"

clean-all: clean
	@rm -rf $(ROOT)/demo-hono/dist $(ROOT)/demo-chi/.gocache
	@echo "[clean] removed demo build outputs and temp caches"
