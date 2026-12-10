#!/bin/sh
# Dump notturno di PostgreSQL (formato custom, compresso) in /backups, con conservazione limitata.
# Gira nel contenitore "backup" di compose.yaml. Ripristino: vedi deploy/README.md.
set -eu
keep=${BACKUP_KEEP_DAYS:-30}
hour=${BACKUP_HOUR_UTC:-3}

while true; do
	now=$(date -u +%s)
	next=$(date -u -d "$(date -u +%Y-%m-%d) $(printf %02d "$hour"):00:00" +%s)
	if [ "$next" -le "$now" ]; then
		next=$((next + 86400))
	fi
	sleep $((next - now))

	f="/backups/plof-$(date -u +%Y%m%d-%H%M).dump"
	if pg_dump --format=custom --compress=6 --file="$f.part"; then
		mv "$f.part" "$f"
		echo "backup ok: $f ($(du -h "$f" | cut -f1))"
	else
		rm -f "$f.part"
		echo "backup FALLITO" >&2
	fi
	find /backups -name 'plof-*.dump' -mtime "+$keep" -delete
done
