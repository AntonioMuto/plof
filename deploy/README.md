# Deploy di Plof! sulla VPS

Docker Compose su una sola macchina (spec §10.5): Caddy con HTTPS automatico, due repliche
dell'API, worker, PostgreSQL 17, Redis 7 e backup notturno. PostgreSQL e Redis non sono
raggiungibili da fuori: l'unica porta aperta è quella di Caddy.

| Servizio | Cosa fa | Memoria |
|---|---|---|
| `caddy` | HTTPS (Let's Encrypt), HTTP/3, intestazioni di sicurezza, bilanciamento sulle repliche | 128 MB |
| `api` ×2 | Server Go; healthcheck `plof-api -health` | 2 × 256 MB |
| `worker` | Turni scaduti, round abbandonati, chiusura della sfida giornaliera | 256 MB |
| `migrate` | Applica le migrazioni ed esce, prima di api e worker | — |
| `postgres` | `shared_buffers` 1,5 GB, `effective_cache_size` 3 GB | 2,5 GB |
| `redis` | AOF, `maxmemory` 384 MB, `noeviction` (lo stato dei round non va mai perso) | 512 MB |
| `backup` | `pg_dump` ogni notte in `backups/`, conservati 30 giorni | 256 MB |

## Prima installazione

1. **Server** (Ubuntu/Debian), da root:
   ```sh
   adduser plof && usermod -aG sudo plof
   # SSH solo con chiave: in /etc/ssh/sshd_config  PasswordAuthentication no, PermitRootLogin no
   apt install -y ufw fail2ban unattended-upgrades
   ufw default deny incoming && ufw allow OpenSSH && ufw allow 80/tcp && ufw allow 443 && ufw enable
   curl -fsSL https://get.docker.com | sh && usermod -aG docker plof
   ```
   Attenzione: Docker scavalca ufw per le porte pubblicate; qui sono pubblicate solo 80 e 443.
2. **DNS**: un record A (e AAAA) del dominio dell'API verso la VPS, prima del primo avvio
   (serve a Let's Encrypt).
3. **Codice e configurazione**, come utente `plof`:
   ```sh
   git clone https://github.com/AntonioMuto/plof.git ~/plof && cd ~/plof/deploy
   cp .env.example .env && chmod 600 .env && nano .env
   ```
   I dizionari si generano sul proprio computer e si copiano (vedi `dict/README.md`):
   ```sh
   cd backend && go run ./cmd/plofdict -out ../deploy/dict
   scp ../deploy/dict/it.txt ../deploy/dict/en.txt plof@vps:~/plof/deploy/dict/
   ```
4. **Notifiche push**: nella console Firebase, *Impostazioni progetto → Account di servizio →
   Genera nuova chiave privata*; il file va in `deploy/secrets/fcm.json` (`chmod 600`). Lo usa solo
   il worker; senza il file le notifiche finiscono nel log.
5. **Immagine**: la CI la pubblica su `ghcr.io/antoniomuto/plof-backend` a ogni push su `main`.
   Con il repository privato serve un login una volta sola (token GitHub con `read:packages`):
   `echo $TOKEN | docker login ghcr.io -u <utente> --password-stdin`.
   In alternativa si costruisce sulla VPS: `docker build -t plof-backend ../backend` e
   `PLOF_IMAGE=plof-backend` nel `.env`.
6. **Avvio**: `docker compose up -d`, poi `docker compose ps` (api `healthy`) e
   `curl https://<dominio>/healthz` → `{"status":"ok"}`.

## Rilasci

La CI esegue i test, pubblica l'immagine con il tag del commit e, se nel repository ci sono i
segreti `VPS_HOST`, `VPS_USER`, `VPS_SSH_KEY` e `VPS_KNOWN_HOSTS` (`ssh-keyscan <host>`), entra
nella VPS ed esegue `docker compose pull` + `up -d`: prima `migrate`, poi api e worker.
Le migrazioni devono restare compatibili con la versione precedente durante il rilascio.

A mano: `cd ~/plof/deploy && git -C .. pull && docker compose pull && docker compose up -d`.
Tornare indietro: `PLOF_IMAGE=ghcr.io/antoniomuto/plof-backend:<commit> docker compose up -d`.

## Backup e ripristino

- Il servizio `backup` salva `backups/plof-AAAAMMGG-HHMM.dump` ogni notte (ora in `BACKUP_HOUR_UTC`).
- **Vanno copiati anche fuori dalla VPS** (un solo server = un solo punto di guasto), per esempio con
  `rclone copy ~/plof/deploy/backups r2:plof-backups` da cron. Per perdere meno di un giorno di dati
  il passo successivo è l'archiviazione continua del WAL (WAL-G o pgBackRest).
- Backup a richiesta: `docker compose exec postgres pg_dump -U plof -Fc plof > plof.dump`.
- Ripristino (con api e worker fermi):
  ```sh
  docker compose stop api worker
  docker compose exec -T postgres pg_restore -U plof -d plof --clean --if-exists < backups/<file>.dump
  docker compose start api worker
  ```
- Provare il ripristino una volta al mese su un'altra macchina.

## Controlli utili

```sh
docker compose ps
docker compose logs -f api worker
docker stats                          # memoria rispetto ai limiti
docker compose exec postgres psql -U plof plof
```

Da tenere d'occhio il tempo di *steal* della CPU (`top`, colonna `st`): con il 60% di fair share,
se resta alto nei picchi conviene un piano con core dedicati.
