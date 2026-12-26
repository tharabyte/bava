#!/usr/bin/env bash
# Reads the files a pull request changes, one a line, and says what CI has to
# run for them, as the outputs of the job `what changed`:
#
#   code      anything but notes: every test job
#   browser   anything the browser tests are drawn from: those as well
#
# internal/e2e/ci_test.go runs it, and holds the second list to what the
# frontend really reads outside its own folder.
set -euo pipefail

code=false
browser=false
while IFS= read -r file; do
  file="${file#\"}" # git quotes a name with unusual letters in it
  case "$file" in
    docs/shortcuts.md) ;; # a unit test holds it to the menus
    README.md | docs/releases/*) ;; # and these to the downloads made (release_test.go)
    docs/* | .claude/* | .tharabyte-factory/*) continue ;;
    .github/ISSUE_TEMPLATE/* | CLAUDE.md) continue ;;
  esac
  code=true
  case "$file" in
    frontend/* | testdata/* | internal/app/menu/*) browser=true ;;
    tests/docker/* | tests/scripts/* | .github/*) browser=true ;;
  esac
done
echo "code=$code"
echo "browser=$browser"
