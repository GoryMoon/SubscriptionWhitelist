#!/bin/bash
set -e

profile="${1:-check}"
case "$profile" in
  check|app|library) ;;
  *)
    printf 'Usage: %s [check|app|library]\n' "${0##*/}" >&2
    exit 2
    ;;
esac

if [ -x ./node_modules/.bin/vp ]; then
  vite_plus=./node_modules/.bin/vp
elif command -v vp >/dev/null 2>&1; then
  vite_plus=vp
else
  printf 'vp is unavailable. Install the Vite+ project dependencies or use the global CLI.\n' >&2
  exit 127
fi

run_vp() {
  printf 'Running vp %s\n' "$*" >&2
  "$vite_plus" "$@" >&2
}

run_vp check
if [ "$profile" != check ]; then
  run_vp test
fi

case "$profile" in
  app) run_vp build ;;
  library) run_vp pack ;;
esac

printf '{"profile":"%s","status":"passed"}\n' "$profile"
