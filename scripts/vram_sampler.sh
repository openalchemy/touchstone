#!/bin/bash
# Samples GPU memory once a second on a GPU box, for the VRAM axis of a Touchstone run.
# Run it on the box that serves the run (nohup), start it before `gen`, stop it
# right after `gen` finishes:  kill the "bash -c while" loop by its PID (never pkill -f).
# Line format: <unix> <whole GPU MiB> <pid>, <MiB>;<pid>, <MiB>;...
# Usage: nohup setsid bash vram_sampler.sh ./touchstone_vram.log > /dev/null 2>&1 < /dev/null &
OUT=${1:-./touchstone_vram.log}
while true; do
  echo "$(date +%s) $(nvidia-smi --query-gpu=memory.used --format=csv,noheader,nounits) $(nvidia-smi --query-compute-apps=pid,used_memory --format=csv,noheader,nounits | tr '\n' ';')"
  sleep 1
done >> "$OUT"
