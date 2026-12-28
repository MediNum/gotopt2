#!/bin/bash
# Args:
#   $1: the path to the gotopt2-generator binary to execute.
#
# --version must answer without a configuration on stdin and exit 0.

set -o errexit -o nounset -o pipefail

readonly GENERATOR="${1}"

OUTPUT="$("${GENERATOR}" --version </dev/null)"
readonly OUTPUT

if [[ ! "${OUTPUT}" =~ ^gotopt2-generator\ version\ .+$ ]]; then
  echo "Unexpected --version output: ${OUTPUT}"
  exit 1
fi
