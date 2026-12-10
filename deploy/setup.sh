#!/bin/sh
# Prima configurazione sulla VPS: crea .env da .env.example con password e segreti casuali.
# Non tocca un .env già esistente. Uso: ./setup.sh
set -eu
cd "$(dirname "$0")"

command -v docker >/dev/null || { echo "manca Docker: curl -fsSL https://get.docker.com | sh" >&2; exit 1; }
docker compose version >/dev/null 2>&1 || { echo "manca il plugin docker compose" >&2; exit 1; }

if [ -f .env ]; then
	echo ".env esiste già: lo lascio com'è."
else
	umask 077
	secret() { openssl rand -hex 32; }
	sed -e "s|^PLOF_JWT_SECRET=.*|PLOF_JWT_SECRET=$(secret)|" \
		-e "s|^POSTGRES_PASSWORD=.*|POSTGRES_PASSWORD=$(secret)|" \
		-e "s|^REDIS_PASSWORD=.*|REDIS_PASSWORD=$(secret)|" \
		.env.example >.env
	chmod 600 .env
	echo "creato .env con password casuali (chmod 600)."
fi

mkdir -p backups secrets
chmod 700 secrets

ip=$(hostname -I 2>/dev/null | cut -d' ' -f1 || true)
cat <<MSG

Fatto. Ora:
  ./deploy.sh                      costruisce l'immagine e avvia tutto
Poi l'app si collega a:            http://${ip:-<IP della VPS>}
(nell'app di prova: Impostazioni → Server, oppure APK costruito con -Pplof.apiUrl=http://${ip:-<IP>})
MSG
