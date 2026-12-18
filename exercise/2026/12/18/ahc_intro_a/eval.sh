#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd $(dirname $0); pwd)"
TOOLS_DIR="${SCRIPT_DIR}/tools"
INPUT_DIR="${TOOLS_DIR}/in"
OUTPUT_DIR="${TOOLS_DIR}/out"

if (( $# == 0 )); then
  seeds=(0)
elif (( $# == 1 )) && [[ $1 == all ]]; then
  seeds=({0..30})
elif (( $# == 1 )) && [[ $1 =~ ^[0-9]{1,4}$ ]]; then
  seeds=("$((10#$1))")
else
  echo "Usage: $0 [all|0-9999]" >&2
  exit 2
fi

pushd "$TOOLS_DIR" >/dev/null
trap 'popd >/dev/null' EXIT

score=0
for seed in "${seeds[@]}"; do
  seed=$(printf "%04d" "$seed")
  FILE="$seed.txt"

  mkdir -p "$OUTPUT_DIR"

  input_file="${INPUT_DIR}/${FILE}"
  output_file="${OUTPUT_DIR}/${FILE}"

  if [ ! -f "$input_file" ]; then
    echo "Input file not found: $input_file"
    exit 1
  fi

  cat "$input_file" | poetry run python3 "${SCRIPT_DIR}/solver.py" > "$output_file"
  s=$(cargo run -q -r --bin vis "$input_file" "$output_file" | cut -d' ' -f3)
  score=$((score + s))
  echo "[$seed] Score = $s"
done
echo "Total Score = $score"
