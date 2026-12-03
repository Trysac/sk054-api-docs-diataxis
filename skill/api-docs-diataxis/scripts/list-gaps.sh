#!/bin/sh
# list-gaps.sh <docs-dir>: reports SK054-R02, SK054-R06 and SK054-R07 gaps.
# Output: file:line: RULE message. Exit 0 no findings, 1 findings, 2 usage error.
# Limitation: links inside code fences are not skipped.

if [ "$#" -ne 1 ] || [ ! -d "$1" ]; then
  echo "usage: list-gaps.sh <docs-dir>" >&2
  exit 2
fi
dir=${1%/}

has_page() {
  # $1 = path pattern, $2 = heading pattern
  if find "$dir" -type f -name '*.md' | grep -E -i "$1" >/dev/null 2>&1; then
    return 0
  fi
  grep -r -l -i -E --include='*.md' "^#+ .*($2)" "$dir" >/dev/null 2>&1
}

check_all() {
  if ! has_page 'tutorial|getting-started|quickstart' 'getting started|tutorial|quickstart|first steps'; then
    echo "$dir:1: SK054-R02 no getting-started tutorial page"
  fi
  if ! has_page 'explanation|concepts|authentication|rate-limits' 'authentication|rate limit|concepts|background'; then
    echo "$dir:1: SK054-R06 no explanation page (authentication, limits)"
  fi
  find "$dir" -type f -name '*.md' | sort | while IFS= read -r file; do
    grep -n -o -E '\]\([^)#: ]+(#[^)]*)?\)' "$file" | while IFS= read -r hit; do
      line=${hit%%:*}
      target=${hit#*](}
      target=${target%)}
      target=${target%%#*}
      if [ -z "$target" ]; then
        continue
      fi
      case "$target" in
        /*) path="$dir/${target#/}" ;;
        *) path="$(dirname "$file")/$target" ;;
      esac
      if [ ! -e "$path" ]; then
        echo "$file:$line: SK054-R07 broken internal link $target"
      fi
    done
  done
}

found=$(check_all)
if [ -n "$found" ]; then
  printf '%s\n' "$found"
  exit 1
fi
exit 0
