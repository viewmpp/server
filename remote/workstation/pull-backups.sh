#!/usr/bin/env bash
set -euo pipefail

HOST=${HOST:-viewmpp-backup}
DEST=${DEST:-$HOME/dev/backups/viewmpp}
KEEP=${KEEP:-30}
MAX_AGE_HOURS=${MAX_AGE_HOURS:-48}

log() {
  printf '%s %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "$*"
}

die() {
  log "failed: $*" >&2
  exit 1
}

mkdir -p "$DEST"

rsync -a --ignore-existing --include='viewmpp-*.dump' --exclude='*' "$HOST:./" "$DEST/" ||
  die "rsync from $HOST did not finish"

chmod 700 "$DEST"

newest=$(find "$DEST" -maxdepth 1 -type f -name 'viewmpp-*.dump' -print | sort | tail -n 1)
[ -n "$newest" ] || die "no dumps in $DEST"

[ "$(head -c 5 "$newest")" = PGDMP ] || die "$(basename "$newest") is not a pg_dump archive"

age_hours=$(( ($(date +%s) - $(stat -c %Y "$newest")) / 3600 ))
[ "$age_hours" -le "$MAX_AGE_HOURS" ] ||
  die "newest dump $(basename "$newest") is ${age_hours}h old, the nightly backup on the server has stopped"

find "$DEST" -maxdepth 1 -type f -name 'viewmpp-*.dump' -print |
  sort |
  head -n "-$KEEP" |
  while IFS= read -r stale; do
    rm -f -- "$stale"
    log "removed $(basename "$stale")"
  done

kept=$(find "$DEST" -maxdepth 1 -type f -name 'viewmpp-*.dump' | wc -l)
log "done, newest $(basename "$newest") (${age_hours}h old), $kept copies kept"
