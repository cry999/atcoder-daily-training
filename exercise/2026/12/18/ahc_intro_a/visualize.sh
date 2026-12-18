#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd $(dirname $0); pwd)"
TOOLS_DIR="${SCRIPT_DIR}/tools"
INPUT_DIR="${TOOLS_DIR}/in"
INPUT_FILE="0000.txt"

input_file="${INPUT_DIR}/${INPUT_FILE}"
output_file="${SCRIPT_DIR}/output.txt"

cat "$input_file" | poetry run python3 "${SCRIPT_DIR}/solver.py" > "$output_file"
# cargo run -r --bin vis "$input_file" "$output_file"
cat "$output_file" | pbcopy
