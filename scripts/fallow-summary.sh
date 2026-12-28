#!/usr/bin/env bash
set -euo pipefail

DIR="${1:-.}"
cd "$DIR"

JSON=$(npx fallow duplication --format json 2>/dev/null)

SUMMARY=$(echo "$JSON" | jq -r '
  "## Duplication Report\n",
  "Files: \(.stats.files_with_clones) affected (of \(.stats.total_files) scanned)",
  "\(.stats.clone_groups) clone groups, \(.stats.duplicated_lines) duplicated lines (\(.stats.duplication_percentage)%)\n",
  (.clone_families[] |
    "### Files: " + (.files | join(", ")) + "\n",
    (.groups[] |
      "**\(.fingerprint)** — \(.line_count) lines, \(.token_count) tokens" +
      (if .suggested_name then " (suggested: `\(.suggested_name)`)" else "" end),
      (.instances[] | "  - \(.file):\(.start_line)-\(.end_line)"),
      "",
      "Suggested action: " + (.actions[] | select(.type == "extract-shared") | .description) + "\n"
    )
  ),
  "---\n",
  "## Stats\n",
  "| Metric | Value |",
  "|---|---|",
  "| Duplicated lines | \(.stats.duplicated_lines) |",
  "| Duplicated tokens | \(.stats.duplicated_tokens) |",
  "| Clone groups | \(.stats.clone_groups) |",
  "| Files with clones | \(.stats.files_with_clones) |",
  "| Duplication % | \(.stats.duplication_percentage)% |\n"
')

echo "$SUMMARY"

echo ""
echo "============================================"
echo " AI PROMPT (copy-paste this):"
echo "============================================"
echo ""

echo "$JSON" | jq -r '
  "Duplication detected between " +
  ([.clone_families[].files[]] | unique | join(" and ")) + ".\n" +
  (.stats.clone_groups | tostring) + " clone groups, " + (.stats.duplicated_lines | tostring) + " lines duplicated (" + (.stats.duplication_percentage | tostring) + "%).\n" +
  "Refactor by extracting shared logic into a custom hook + shared components.\n\n" +
  "### Clone groups (sorted by size, largest first):\n" +
  (
    ([.clone_families[].groups[]] | sort_by(.line_count) | reverse | map(
      "- `\(.fingerprint)` (\(.line_count) lines" +
      (if .suggested_name then ", suggested: `\(.suggested_name)`)" else ")" end) + ": " +
      ([.instances[] | .file + ":" + (.start_line | tostring) + "-" + (.end_line | tostring)] | join(", "))
    )) | join("\n")
  ) + "\n\n" +
  "Focus: extract the longest groups first."
'
