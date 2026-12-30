#!/usr/bin/env bash
# Nightly backup of the running Docker deployment, meant for cron:
#   15 4 * * * /opt/studigame/scripts/backup.sh
# The database runs in WAL mode, so a plain cp would miss recent data. The
# server writes a consistent copy itself.
set -euo pipefail
cd "$(dirname "$0")/.."

backup_dir="${BACKUP_DIR:-./backups}"
keep_days="${KEEP_DAYS:-14}"
target="$backup_dir/studigame_$(date +%Y%m%d_%H%M%S).db"

umask 077 # the copy holds mail addresses and password hashes
mkdir -p "$backup_dir"
chmod 700 "$backup_dir"
docker compose exec -T app rm -f /data/backup.tmp
docker compose exec -T app ./server backup /data/backup.tmp
docker compose cp app:/data/backup.tmp "$target"
chmod 600 "$target" # cp keeps the mode from inside the container
docker compose exec -T app rm -f /data/backup.tmp
find "$backup_dir" -name 'studigame_*.db' -mtime "+$keep_days" -delete
echo "Backup written: $target"
