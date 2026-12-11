#!/usr/bin/env python3
"""Tiny wall-clock benchmark: median/min of N runs of each command.

    python3 tools/bench/bench.py 30 'label=cmd' 'label=cmd' ...

Commands run through /bin/sh with stdin from /dev/null; output discarded.
"""
import statistics
import subprocess
import sys
import time

n = int(sys.argv[1])
for spec in sys.argv[2:]:
    label, cmd = spec.split('=', 1)
    subprocess.run(cmd, shell=True, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)  # warm-up
    times = []
    for _ in range(n):
        t = time.perf_counter()
        subprocess.run(cmd, shell=True, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        times.append((time.perf_counter() - t) * 1000)
    print(f'| {label} | {statistics.median(times):.1f} ms | {min(times):.1f} ms |')
