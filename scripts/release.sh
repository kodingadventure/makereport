#!/usr/bin/env bash
# Interactive release: checks main and CI, picks a version, previews the notes,
# then creates the annotated tag, pushes it and publishes the GitHub Release.
# Keep it bash 3.2 compatible (macOS).
set -euo pipefail

usage() {
  cat <<'EOF'
Usage: moon run release [-- <options>]

  --dry-run                  preview only; creates nothing
  --version vX.Y.Z[-pre]     skip the version menu
  --notes-file <path>        use this file for the release notes, without asking

Without --notes-file the notes come from RELEASE_NOTES.md; when it is missing,
stale or declined, you type them in the terminal.
EOF
}

if [[ -t 1 ]]; then
  red=$'\033[0;31m' green=$'\033[0;32m' yellow=$'\033[1;33m' reset=$'\033[0m'
else
  red='' green='' yellow='' reset=''
fi

info() { printf '%s[INFO]%s %s\n' "$green" "$reset" "$1"; }
warn() { printf '%s[WARN]%s %s\n' "$yellow" "$reset" "$1"; }
die() {
  printf '%s[ERROR]%s %s\n' "$red" "$reset" "$1" >&2
  exit 1
}

# ask PROMPT: reads one line into $answer.
ask() {
  answer=''
  read -r -p "$1 " answer || die "no answer; nothing was created"
}

require_terminal() {
  if [[ $dry_run == no && ! -t 0 ]]; then
    die "a real release needs an interactive terminal"
  fi
}

dry_run=no
tag=''
notes=''
while [[ $# -gt 0 ]]; do
  case $1 in
    --dry-run) dry_run=yes ;;
    --version)
      [[ $# -ge 2 && -n $2 ]] || die "--version needs a value"
      tag=$2
      shift
      ;;
    --notes-file)
      [[ $# -ge 2 && -n $2 ]] || die "--notes-file needs a path"
      notes=$2
      shift
      ;;
    -h | --help)
      usage
      exit 0
      ;;
    *)
      usage >&2
      die "unknown option: $1"
      ;;
  esac
  shift
done

if [[ -n $notes ]]; then
  [[ -f $notes ]] || die "notes file not found: $notes"
  grep -q '[^[:space:]]' "$notes" || die "notes file is empty: $notes"
  # Absolute, so the retry command printed on failure works from anywhere.
  [[ $notes == /* ]] || notes="$PWD/$notes"
fi

typed_notes=''
cleanup() {
  if [[ -n $typed_notes ]]; then rm -f "$typed_notes"; fi
}
trap cleanup EXIT

# --- 1. Checks ---------------------------------------------------------------

gh auth status >/dev/null 2>&1 || die "GitHub CLI is not signed in; run 'gh auth login'"
info "GitHub CLI is signed in"

branch=$(git symbolic-ref --short -q HEAD || true)
[[ $branch == main ]] || die "releases run from main; current branch is '${branch:-detached HEAD}'"
short=$(git rev-parse --short HEAD)
info "Branch: main ($short)"

git fetch origin main --tags --quiet || die "could not fetch main and the tags from origin"

changes=$(git status --porcelain)
if [[ -n $changes ]]; then
  printf '%s\n' "$changes" >&2
  die "the working tree is not clean"
fi
info "Working tree is clean"

sha=$(git rev-parse HEAD)
[[ $sha == "$(git rev-parse origin/main)" ]] || die "HEAD ($short) is not origin/main; pull or push first"
info "HEAD matches origin/main"

run=$(gh run list --workflow ci.yml --commit "$sha" --json databaseId,status,conclusion \
  --jq '.[0] // empty | "\(.databaseId) \(.status) \(.conclusion)"') || die "could not read the CI runs"
[[ -n $run ]] || die "no CI run found for $short"
read -r run_id run_status run_conclusion <<<"$run"

if [[ $run_status != completed ]]; then
  [[ -t 0 ]] || die "CI is still running on $short"
  ask "CI is still running on $short. Wait? [Y/n]"
  [[ -z $answer || $answer == [Yy] ]] || die "CI has not finished on $short"
  gh run watch "$run_id" --exit-status || die "CI failed on $short"
elif [[ $run_conclusion != success ]]; then
  die "CI is not green on $short (conclusion: $run_conclusion)"
fi
info "CI is green"

require_terminal

# --- 2. Versions -------------------------------------------------------------

stable_re='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'
version_re='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?$'

# version_gt A B: true when stable version A is higher than stable version B.
# sort -V does not order pre-releases the semver way; never pass one.
version_gt() {
  [[ $1 != "$2" && $(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -n1) == "$1" ]]
}

# last_rc BASE: highest N of the BASE-rc.N tags, empty when there is none.
last_rc() {
  git tag -l "$1-rc.*" | sed -nE 's/^.*-rc\.([0-9]+)$/\1/p' | sort -n | tail -n1
}

stable=$(git tag -l 'v*' | grep -E "$stable_re" | sort -V | tail -n1 || true)
if [[ -z $stable ]]; then
  first=yes
  # v0.1.* was published before this repository, so the first release is v0.2.0.
  current=v0.1.0
  range=$sha
  info "Latest stable: none (treated as ${current#v})"
else
  first=no
  current=$stable
  range="$stable..$sha"
  info "Latest stable: $stable"
fi

# Pending candidate: newest -rc.N of a version above the latest stable one.
pending_base=$(git tag -l 'v*-rc.*' | sed -nE 's/^(v[0-9]+\.[0-9]+\.[0-9]+)-rc\.[0-9]+$/\1/p' | sort -u |
  while read -r base; do
    if version_gt "$base" "$current"; then echo "$base"; fi
  done | sort -V | tail -n1)
pending_tag=''
if [[ -n $pending_base ]]; then
  pending_tag="$pending_base-rc.$(last_rc "$pending_base")"
  info "Latest candidate: $pending_tag"
fi

count=$(git rev-list --count "$range")
info "Commits since the latest stable: $count"
[[ $count -gt 0 ]] || die "nothing to release"

# --- 3. Version --------------------------------------------------------------

if [[ -z $tag ]]; then
  [[ -t 0 ]] || die "--version is required without a terminal"

  IFS=. read -r major minor patch <<<"${current#v}"
  next_patch="v$major.$minor.$((patch + 1))"
  next_minor="v$major.$((minor + 1)).0"
  next_major="v$((major + 1)).0.0"
  rc_base=${pending_base:-$next_minor}
  rc_last=$(last_rc "$rc_base")

  promotes() {
    if [[ $1 == "$pending_base" ]]; then printf '  (promotes %s)' "$pending_tag"; fi
  }

  # There is nothing to patch before the first stable release.
  options=(minor major rc custom cancel)
  if [[ $first == no ]]; then options=(patch "${options[@]}"); fi

  echo
  echo "Select the release type:"
  number=0
  for option in "${options[@]}"; do
    number=$((number + 1))
    case $option in
      patch) label='Patch (bug fixes)' hint="$next_patch$(promotes "$next_patch")" ;;
      minor) label='Minor (new features)' hint="$next_minor$(promotes "$next_minor")" ;;
      major) label='Major (breaking changes)' hint="$next_major$(promotes "$next_major")" ;;
      rc) label='Release candidate (-rc.N)' hint="$rc_base-rc.$((${rc_last:-0} + 1))" ;;
      custom) label='Custom' hint='vX.Y.Z or vX.Y.Z-pre' ;;
      cancel) label='Cancel' hint='' ;;
    esac
    if [[ -n $hint ]]; then
      printf '  %d) %-27s%s\n' "$number" "$label" "$hint"
    else
      printf '  %d) %s\n' "$number" "$label"
    fi
  done
  echo
  ask "Choice [1-$number]:"
  [[ $answer =~ ^[1-9]$ && $answer -le $number ]] || die "invalid choice '$answer'"
  case ${options[$((answer - 1))]} in
    patch) tag=$next_patch ;;
    minor) tag=$next_minor ;;
    major) tag=$next_major ;;
    rc)
      if [[ -n $rc_last ]]; then
        info "Base $rc_base already has $rc_base-rc.$rc_last -> next candidate: $rc_base-rc.$((rc_last + 1))"
      else
        info "Base $rc_base has no candidate yet -> next candidate: $rc_base-rc.1"
      fi
      ask "Base version for the candidate [$rc_base]:"
      base=${answer:-$rc_base}
      [[ $base =~ $stable_re ]] || die "invalid base version '$base'; expected vX.Y.Z"
      version_gt "$base" "$current" || die "base $base is not greater than the latest stable version (${current#v})"
      rc_last=$(last_rc "$base")
      tag="$base-rc.$((${rc_last:-0} + 1))"
      ;;
    custom)
      ask "Version (vX.Y.Z or vX.Y.Z-pre):"
      tag=$answer
      ;;
    cancel)
      info "Release cancelled; nothing was created."
      exit 0
      ;;
  esac
fi

[[ $tag =~ $version_re ]] && git check-ref-format "refs/tags/$tag" ||
  die "invalid version '$tag'; expected vX.Y.Z or vX.Y.Z-pre"
[[ $tag != v0.1.* ]] || die "v0.1.x is reserved; use v0.2.0 or later"
! git rev-parse -q --verify "refs/tags/$tag" >/dev/null || die "tag $tag already exists"
remote_tag=$(git ls-remote --tags origin "refs/tags/$tag") || die "could not list the tags on origin"
[[ -z $remote_tag ]] || die "tag $tag already exists on origin"
if [[ $tag != *-* ]]; then
  version_gt "$tag" "$current" || die "$tag is not greater than the latest stable version (${current#v})"
fi
info "New tag: $tag"

# --- 4. Notes ----------------------------------------------------------------

# ask_text PROMPT: reads one line into $text, exactly as typed; blank is empty.
ask_text() {
  text=''
  IFS= read -r -p "$1 " text || die "no answer; nothing was created"
  [[ $text =~ [^[:space:]] ]] || text=''
}

# Sets $notes from typed answers; leaves it empty when everything was skipped.
type_notes() {
  local body='' breaking
  if [[ $first == yes ]]; then
    ask_text "Release notes:"
    body=$text
  else
    breaking=$(git log --format=%s "$range" | grep -E '^[a-z]+(\(.+\))?!:' || true)
    if [[ -n $breaking ]]; then
      echo
      echo "Breaking changes since the latest stable:"
      sed 's/^/  /' <<<"$breaking"
      ask_text "Breaking changes (Enter to skip):"
      if [[ -n $text ]]; then body=$'## Breaking changes\n\n'$text; fi
      ask_text "Migration (Enter to skip):"
      if [[ -n $text ]]; then body=${body:+$body$'\n\n'}$'## Migration\n\n'$text; fi
    else
      ask_text "Release notes (Enter to skip):"
      body=$text
    fi
  fi
  if [[ -n $body ]]; then
    typed_notes=$(mktemp "${TMPDIR:-/tmp}/release-notes.XXXXXX")
    printf '%s\n' "$body" >"$typed_notes"
    notes=$typed_notes
  fi
}

shown=no
if [[ -z $notes ]]; then
  file="$(git rev-parse --show-toplevel)/RELEASE_NOTES.md"
  if [[ -f $file ]] && grep -q '[^[:space:]]' "$file"; then
    changed=0
    if [[ $first == no ]]; then
      git diff --quiet "$stable" "$sha" -- ':/RELEASE_NOTES.md' || changed=$?
      [[ $changed -le 1 ]] || die "could not compare RELEASE_NOTES.md with $stable"
    else
      changed=1
    fi
    if [[ $changed -eq 0 ]]; then
      warn "RELEASE_NOTES.md still holds the notes of $stable; ignoring it"
    elif [[ -t 0 ]]; then
      echo
      echo "--- RELEASE_NOTES.md ---"
      cat "$file"
      echo
      ask "Use these notes? [Y/n]"
      if [[ -z $answer || $answer == [Yy] ]]; then
        notes=$file
        shown=yes
      fi
    else
      notes=$file
    fi
  fi
  if [[ -z $notes && -t 0 ]]; then type_notes; fi
fi
[[ $first == no || -n $notes ]] || die "the first release needs hand-written notes"

# --- 5. Preview and summary --------------------------------------------------

if [[ -n $notes && $shown == no ]]; then
  echo
  echo "--- Your notes ---"
  cat "$notes"
  echo
fi

if [[ $first == no ]]; then
  generated=$(gh api 'repos/{owner}/{repo}/releases/generate-notes' \
    -f tag_name="$tag" -f target_commitish=main -f previous_tag_name="$stable" \
    --jq .body) || die "could not preview the generated notes"
  echo
  echo "--- Generated notes ---"
  printf '%s\n' "$generated"
fi

prerelease=no
if [[ $tag == *-* ]]; then prerelease=yes; fi

if [[ $first == yes ]]; then
  body="with your notes only"
elif [[ -n $notes ]]; then
  body="with your notes + generated notes"
else
  body="with generated notes"
fi

echo
warn "This will:"
warn "  1. create annotated tag $tag on $short"
warn "  2. push the tag to origin"
warn "  3. create the GitHub Release (prerelease: $prerelease) $body"
echo

if [[ $dry_run == yes ]]; then
  info "Dry run: nothing was created."
  exit 0
fi

# --- 6. Release --------------------------------------------------------------

require_terminal
ask "Continue? [y/N]"
if [[ $answer != [Yy] ]]; then
  info "Release cancelled; nothing was created."
  exit 0
fi

release=(release create "$tag" --verify-tag --title "$tag")
if [[ $first == no ]]; then release+=(--generate-notes --notes-start-tag "$stable"); fi
if [[ -n $notes ]]; then release+=(--notes-file "$notes"); fi
if [[ $prerelease == yes ]]; then release+=(--prerelease); fi

git tag -a "$tag" -m "Release $tag" "$sha"
git push origin "refs/tags/$tag" ||
  die "could not push $tag; delete the local tag with 'git tag -d $tag' before retrying"

if ! gh "${release[@]}"; then
  # Keep the notes for the retry.
  typed_notes=''
  printf '\nThe tag %s is pushed; do not delete it. Create the release with:\n\n  gh' "$tag" >&2
  printf ' %q' "${release[@]}" >&2
  printf '\n\n' >&2
  die "gh release create failed"
fi

info "Released $tag"
