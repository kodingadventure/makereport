#!/usr/bin/env bash
set -euo pipefail

DIR="${1:-.}"
cd "$DIR"

JSON=$(npx oxlint --format json 2>/dev/null || true)

python3 -c "
import json, sys
from collections import Counter

data = json.loads(sys.stdin.read())
diags = data.get('diagnostics', [])

# Count by severity
by_sev = Counter(d['severity'] for d in diags)
errors = by_sev.get('error', 0)
warnings = by_sev.get('warning', 0)

# Group by rule
by_rule = {}
for d in diags:
    code = d['code'].split('(')[0]
    by_rule.setdefault(code, []).append(d)

# Group by file
by_file = Counter(d['filename'].removeprefix('src/') for d in diags)

# ---- Human summary ----
lines = []
lines.append('## Oxlint Report')
lines.append('')
lines.append(f'Files scanned: {data[\"number_of_files\"]} with {data[\"number_of_rules\"]} rules using {data[\"threads_count\"]} threads')
lines.append('')
parts = []
if errors:
    parts.append(f'{errors} error' + ('s' if errors > 1 else ''))
if warnings:
    parts.append(f'{warnings} warning' + ('s' if warnings > 1 else ''))
lines.append(', '.join(parts))
lines.append('')

for code in sorted(by_rule, key=lambda c: -len(by_rule[c])):
    items = by_rule[code]
    lines.append(f'### {code} ({len(items)})')
    by_file_in_rule = {}
    for d in items:
        f = d['filename'].removeprefix('src/')
        by_file_in_rule.setdefault(f, []).append(d)
    for f in sorted(by_file_in_rule):
        lines.append(f'  - {f}')
        for d in by_file_in_rule[f]:
            msg = d['message'].split(chr(10))[0]
            line = d['labels'][0]['span']['line']
            lines.append(f'    - {d[\"severity\"]}: {msg} (line {line})')
    lines.append('')

lines.append('---')
lines.append('')
lines.append('## Summary by severity')
lines.append('')
lines.append('| Severity | Count |')
lines.append('|---|---|')
for sev in ['error', 'warning']:
    if by_sev.get(sev):
        lines.append(f'| {sev} | {by_sev[sev]} |')
lines.append('')
lines.append('## Files with most issues')
lines.append('')
lines.append('| File | Issues |')
lines.append('|---|---|')
for f, c in by_file.most_common(5):
    lines.append(f'| {f} | {c} |')

print('\n'.join(lines))

# ---- AI prompt ----
print()
print('=' * 44)
print(' AI PROMPT (copy-paste this):')
print('=' * 44)
print()

ai_parts = []
parts_list = []
if errors:
    parts_list.append(f'{errors} errors')
if warnings:
    parts_list.append(f'{warnings} warnings')
ai_parts.append(f'Oxlint found {\" and \".join(parts_list)} across {data[\"number_of_files\"]} files using {data[\"number_of_rules\"]} rules.')
ai_parts.append('')
ai_parts.append('### Issues by rule:')
ai_parts.append('')
for code in sorted(by_rule, key=lambda c: -len(by_rule[c])):
    items = by_rule[code]
    examples = []
    seen = set()
    for d in items:
        f = d['filename'].removeprefix('src/')
        ln = d['labels'][0]['span']['line']
        key = f'{f}:{ln}'
        if key not in seen:
            seen.add(key)
            examples.append(key)
        if len(examples) >= 3:
            break
    example_str = f' (e.g., {\", \".join(examples)})' if examples else ''
    ai_parts.append(f'{code}: {len(items)}{example_str}')

ai_parts.append('')
ai_parts.append('### Fix guidance:')
ai_parts.append('')
for code in sorted(by_rule, key=lambda c: -len(by_rule[c])):
    items = by_rule[code]
    is_complexity = 'complexity' in code.lower()
    help_text = items[0].get('help', '')
    if is_complexity:
        fallback = 'Functions exceed complexity thresholds. Extract nested logic and simplify boolean expressions.'
        txt = (help_text or fallback).rstrip('.')
        ai_parts.append(f'**{code}**: {txt}. Consider raising thresholds or refactoring the flagged functions.')
    elif help_text:
        ai_parts.append(f'**{code}**: {help_text}')

ai_parts.append('')
ai_parts.append(f'Focus on the {errors} errors first, then address warnings.')
print('\n'.join(ai_parts))
" <<< "$JSON"
