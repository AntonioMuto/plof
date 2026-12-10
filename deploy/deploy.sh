#!/bin/sh
# Aggiorna e riavvia Plof! sulla VPS, a mano (nessun accesso automatico da GitHub).
#   ./deploy.sh            git pull, build dell'immagine, migrazioni, riavvio, controllo
#   ./deploy.sh --no-pull  senza git pull (per provare modifiche locali)
set -eu
cd "$(dirname "$0")"

[ -f .env ] || { echo "manca .env: lanciare prima ./setup.sh" >&2; exit 1; }
image=$(sed -n 's/^PLOF_IMAGE=//p' .env | tail -n1)
image=${image:-plof-backend:local}

if [ "${1:-}" != "--no-pull" ]; then
	git -C .. pull --ff-only
fi
rev=$(git -C .. rev-parse --short HEAD 2>/dev/null || echo dev)

case "$image" in
*/*) # immagine di un registro (es. ghcr.io): si scarica
	docker compose pull migrate ;;
*) # immagine locale: si costruisce qui, con i dizionari dentro
	echo "build di $image ($rev)…"
	docker build -t "$image" -t "plof-backend:$rev" ../backend ;;
esac

# migrate gira prima di api e worker (depends_on); --remove-orphans toglie servizi rinominati
docker compose up -d --remove-orphans

echo "attendo che l'API risponda…"
i=0
until docker compose exec -T caddy wget -qO- http://api:8080/healthz >/dev/null 2>&1; do
	i=$((i + 1))
	if [ $i -ge 40 ]; then
		echo "l'API non risponde: docker compose logs --tail 50 migrate api" >&2
		docker compose ps
		exit 1
	fi
	sleep 3
done
docker compose ps
echo
if curl -fsS http://localhost/healthz; then
	echo
	echo "Plof! $rev in linea."
else
	echo "l'API risponde ma Caddy no sulla porta 80: docker compose logs --tail 50 caddy" >&2
fi
echo "Per tornare a una versione precedente: PLOF_IMAGE=plof-backend:<commit> docker compose up -d"
