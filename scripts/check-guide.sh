#!/usr/bin/env bash
# Checks the user guide for what breaks it on GitHub Pages:
#   - a link that leaves the guide folder ("](../"), which the site does not serve;
#   - braces that Jekyll reads as Liquid. A page with "{{" or "{%" needs
#     "<!-- {% raw %} -->" before the first of them and "<!-- {% endraw %} -->"
#     as its last non-blank line.
# Also checks what coding agents read: llms.txt lists every page, and llms.txt
# and the consumer skill name only pages that exist.
# Usage: bash scripts/check-guide.sh [guide-dir] [skill-file]
# Keep it bash 3.2 compatible (macOS).
set -euo pipefail

dir=${1:-docs/guide}
skill=${2:-skills/makereport/SKILL.md}
llms=$dir/llms.txt
raw='<!-- {% raw %} -->'
endraw='<!-- {% endraw %} -->'
status=0

fail() {
  printf '%s\n' "$1" >&2
  status=1
}

for page in "$dir"/*.md; do
  [[ -f $page ]] || {
    fail "$dir: no guide pages"
    break
  }

  while IFS=: read -r line _; do
    fail "$page:$line: link leaves the guide; use an absolute GitHub URL"
  done < <(grep -nF '](../' "$page" || true)

  first=$(grep -nF -m1 -e '{{' -e '{%' "$page" || true)
  [[ -n $first ]] || continue
  if [[ ${first#*:} != "$raw" ]]; then
    fail "$page:${first%%:*}: \"$raw\" must come before the first \"{{\" or \"{%\""
  fi

  # The first endraw closes the block, so it must also be the last line.
  end=$(grep -nF -m1 '{% endraw %}' "$page" || true)
  last=$(grep -n -v '^[[:space:]]*$' "$page" | tail -n 1)
  if [[ $end != "$last" || ${last#*:} != "$endraw" ]]; then
    at=${end:-$last}
    fail "$page:${at%%:*}: \"$endraw\" must be the last line, and only there"
  fi
done

for file in "$llms" "$skill"; do
  [[ -f $file ]] || fail "$file: missing"
done

if [[ -f $llms ]]; then
  for page in "$dir"/*.md; do
    grep -qF "/docs/guide/${page##*/})" "$llms" || fail "$llms: does not list ${page##*/}"
  done
  while IFS=: read -r line name; do
    [[ -f $dir/${name##*/} ]] || fail "$llms:$line: no such page: ${name##*/}"
  done < <(grep -noE '/docs/guide/[A-Za-z0-9_-]+\.md' "$llms" || true)
fi

# The skill names guide pages as `page.md`; upper-case names are other files.
if [[ -f $skill ]]; then
  while IFS=: read -r line name; do
    name=${name//\`/}
    [[ -f $dir/$name ]] || fail "$skill:$line: no such page: $name"
  done < <(grep -noE '`[a-z0-9-]+\.md`' "$skill" || true)
fi

exit "$status"
