#!/usr/bin/env bash

# E2E Test Runner for kubecm
# Runs offline Go E2E tests by default, or Kind real-cluster Go E2E tests with --kind/--all.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
BIN_DIR="${PROJECT_ROOT}/bin"
KUBECM_BIN="${BIN_DIR}/kubecm"

VERBOSE=false
BUILD=true
RUN_OFFLINE=true
RUN_KIND=false

usage() {
  cat <<EOF
Usage: $0 [OPTIONS]

Options:
  -v, --verbose    Enable verbose go test output
  --no-build       Skip building kubecm (use existing bin/kubecm)
  --kind           Run only Kind real-cluster Go E2E tests (-tags=kind)
  --all            Run both offline Go E2E and Kind real-cluster Go E2E tests
  -h, --help       Show this help message

Environment:
  KIND_KUBECONFIG    Path to an existing Kind kubeconfig file (optional)
  KIND_CLUSTER_NAME  Kind cluster name to query when KIND_KUBECONFIG is unset (default: kubecm-e2e)
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -v|--verbose)
      VERBOSE=true
      shift
      ;;
    --no-build)
      BUILD=false
      shift
      ;;
    --kind)
      RUN_OFFLINE=false
      RUN_KIND=true
      shift
      ;;
    --all)
      RUN_OFFLINE=true
      RUN_KIND=true
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

cd "${PROJECT_ROOT}"

if [[ "${BUILD}" == "true" ]]; then
  echo "Building kubecm..."
  mkdir -p "${BIN_DIR}"
  go build -o "${KUBECM_BIN}" .
else
  if [[ ! -f "${KUBECM_BIN}" ]]; then
    echo "kubecm binary not found at ${KUBECM_BIN}; run without --no-build" >&2
    exit 1
  fi
fi

export KUBECM_BIN

TEST_FLAGS=(-count=1 -timeout 10m)
if [[ "${VERBOSE}" == "true" ]]; then
  TEST_FLAGS+=(-v)
fi

if [[ "${RUN_OFFLINE}" == "true" ]]; then
  echo "Running offline Go E2E tests..."
  go test "${TEST_FLAGS[@]}" ./test/e2e/...
fi

if [[ "${RUN_KIND}" == "true" ]]; then
  echo "Running Kind real-cluster Go E2E tests..."
  KIND_FLAGS=(-count=1 -tags=kind -run '^TestKind' -timeout 15m)
  if [[ "${VERBOSE}" == "true" ]]; then
    KIND_FLAGS+=(-v)
  fi
  go test "${KIND_FLAGS[@]}" ./test/e2e/...
fi
