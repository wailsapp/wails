#!/usr/bin/env python3
"""Merge Go coverage profiles and report statement coverage per file.

usage: mobile-filecov.py PROFILE.cov... FILE...

A block counts as covered when any profile ran it, so a file built on several
platforms is measured across all of them. FILE matches the end of a profiled path.
"""
import sys, collections
files = [a for a in sys.argv[1:] if not a.endswith('.cov')]
profiles = [a for a in sys.argv[1:] if a.endswith('.cov')]
blocks = {}
for p in profiles:
    for line in open(p):
        if line.startswith('mode:'): continue
        loc, stmts, count = line.rsplit(' ', 2)
        key = loc
        stmts, count = int(stmts), int(count)
        prev = blocks.get(key, (stmts, 0))
        blocks[key] = (stmts, max(prev[1], count))
per = collections.defaultdict(lambda: [0, 0])
for loc, (stmts, count) in blocks.items():
    f = loc.split(':')[0]
    per[f][1] += stmts
    if count: per[f][0] += stmts
tc = tt = 0
for want in files:
    hits = [f for f in per if f.endswith('/' + want)]
    for f in hits:
        c, t = per[f]
        tc += c; tt += t
        print(f'{100*c/t if t else 100:6.1f}%  {c:4d}/{t:<4d} {want}')
    if not hits: print(f'   n/a  (no statements profiled) {want}')
print(f'{100*tc/tt:6.1f}%  {tc:4d}/{tt:<4d} TOTAL')
