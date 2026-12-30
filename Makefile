.PHONY: build clean test lint fmt vet e2e-build e2e-test e2e-test-only e2e-kind e2e-kind-up e2e-kind-down

KIND_CLUSTER_NAME ?= kubecm-e2e
KIND_E2E_KUBECONFIG ?= $(CURDIR)/tmp/kind-$(KIND_CLUSTER_NAME)-kubeconfig.yaml

# get tag of kubecm
KUBECM_VERSION=$(shell git describe --tags `git rev-list --tags --max-count=1`)
TAG=$(KUBECM_VERSION)

GITVERSION:=$(shell git --version | grep ^git | sed 's/^.* //g')
GITCOMMIT:=$(shell git rev-parse HEAD)

UNAME := $(shell uname)
GORELEASER_DIST=dist
BUILD_TARGET=target
BUILD_TARGET_DIR_NAME=kubecm-$(KUBECM_VERSION)
BUILD_TARGET_PKG_DIR=$(BUILD_TARGET)/kubecm-$(KUBECM_VERSION)
BUILD_TARGET_PKG_NAME=$(BUILD_TARGET)/kubecm-$(KUBECM_VERSION).tar.gz
BUILD_TARGET_PKG_FILE_PATH=$(BUILD_TARGET)/$(BUILD_TARGET_DIR_NAME)

GO_ENV=CGO_ENABLED=0
GO_MODULE=GO111MODULE=on
VERSION_PKG=github.com/sunny0826/kubecm/version
GO_FLAGS=-ldflags="-X ${VERSION_PKG}.Version=$(KUBECM_VERSION) -X ${VERSION_PKG}.GitRevision=$(GITCOMMIT) -X ${VERSION_PKG}.BuildDate=$(shell date -u +'%Y-%m-%d')"
GO=go

# Get the currently used golang install path (in GOPATH/bin, unless GOBIN is set)
ifeq (,$(shell go env GOBIN))
GOBIN=$(shell go env GOPATH)/bin
else
GOBIN=$(shell go env GOBIN)
endif

ifeq ($(GOOS), linux)
	GO_FLAGS=-ldflags="-linkmode external -extldflags -static -X ${VERSION_PKG}.Version=$(KUBECM_VERSION) -X ${VERSION_PKG}.GitRevision=$(GITCOMMIT) -X ${VERSION_PKG}.BuildDate=$(shell date -u +'%Y-%m-%d')"
endif

build: pre_build
	# build kubecm
	$(GO) build $(GO_FLAGS) -o $(BUILD_TARGET_PKG_DIR)/kubecm .
	# PATH:$(BUILD_TARGET_PKG_DIR)/kubecm

pre_build:mkdir_build_target
	# clean target
	rm -rf $(BUILD_TARGET_PKG_DIR) $(BUILD_TARGET_PKG_FILE_PATH)

# create cache dir
mkdir_build_target:
ifneq ($(BUILD_TARGET_CACHE), $(wildcard $(BUILD_TARGET_CACHE)))
	mkdir -p $(BUILD_TARGET_CACHE)
endif

clean:
	$(GO) clean ./...
	rm -rf $(BUILD_TARGET)
	rm -rf $(GORELEASER_DIST)

tag:
	git tag -a $(TAG) -m "$(TAG) release"

push_tag:
	git push origin $(KUBECM_VERSION)

# Run go fmt against code
fmt:
	go fmt ./...

# Run go vet against code
vet:
	go vet ./...

lint:
	mise exec -- golangci-lint run ./...

test: fmt vet
		go test -race -coverprofile=coverage.txt -covermode=atomic ./cmd/...

# Build binary for e2e tests
e2e-build:
	mkdir -p bin
	$(GO) build $(GO_FLAGS) -o bin/kubecm .

# Run offline Go e2e tests (no cluster required)
e2e-test: e2e-build
	@echo "Running offline Go e2e tests..."
	KUBECM_BIN="$(CURDIR)/bin/kubecm" $(GO) test -v -count=1 -timeout 10m ./test/e2e/...

# Run offline Go e2e tests without rebuilding
e2e-test-only:
	@echo "Running offline Go e2e tests (without rebuilding)..."
	KUBECM_BIN="$(CURDIR)/bin/kubecm" $(GO) test -v -count=1 -timeout 10m ./test/e2e/...

# Run Kind real-cluster Go e2e tests
e2e-kind: e2e-build
	@echo "Running Kind real-cluster Go e2e tests..."
	KUBECM_BIN="$(CURDIR)/bin/kubecm" KIND_CLUSTER_NAME="$(KIND_CLUSTER_NAME)" $(GO) test -v -count=1 -tags=kind -run '^TestKind' -timeout 15m ./test/e2e/...

# Create a single Kind cluster for local real-cluster e2e tests
e2e-kind-up:
	@mkdir -p "$(dir $(KIND_E2E_KUBECONFIG))"
	@if kind get clusters | grep -qx "$(KIND_CLUSTER_NAME)"; then \
		echo "Kind cluster '$(KIND_CLUSTER_NAME)' already exists"; \
	else \
		kind create cluster --name "$(KIND_CLUSTER_NAME)" --kubeconfig "$(KIND_E2E_KUBECONFIG)" --wait 300s; \
	fi

# Delete the local Kind e2e test cluster
e2e-kind-down:
	kind delete cluster --name "$(KIND_CLUSTER_NAME)" --kubeconfig "$(KIND_E2E_KUBECONFIG)"

doc-gen:
ifneq ($(wildcard "docs/en-us/cli"),)
	rm -r docs/en-us/cli/*
endif
	go run hack/docgen/gen.go

doc-run:
	docsify serve docs

golangci:
	mise install golangci-lint

goreleaser-snapshot:
	goreleaser build --single-target --snapshot --rm-dist
	dist/kubecm_darwin_amd64/kubecm version