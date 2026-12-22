#!/usr/bin/env bash
# Checks the user guide for what breaks it on GitHub Pages:
#   - a link that leaves the guide folder ("](../"), which the site does not serve;
#   - braces that Jekyll reads as Liquid. A page with "{{" or "{%" needs
#     "<!-- {% raw %} -->" before the first of them and "<!-- {% endraw %} -->"
#     as its last non-blank line.
# Usage: bash scripts/check-guide.sh [guide-dir]
# Keep it bash 3.2 compatible (macOS).
set -euo pipefail

dir=${1:-docs/guide}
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

exit "$status"
