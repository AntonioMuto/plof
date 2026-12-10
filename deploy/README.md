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
2. **Indirizzo**: per ora niente dominio. Con `PLOF_DOMAIN=:80` (il valore di `.env.example`)
   l'API risponde in HTTP su `http://<IP della VPS>`, e l'app di prova entra con
   `PLOF_TEST_LOGIN=true` senza Google. In HTTP i dati viaggiano in chiaro: va bene solo per le
   prove. Quando c'è un dominio: record A (e AAAA) verso la VPS, poi nel `.env`
   `PLOF_DOMAIN=api.tuodominio.it` e `ACME_EMAIL`, e `docker compose up -d caddy`: Caddy ottiene
   da solo il certificato HTTPS. Prima della pubblicazione: `PLOF_ENV=prod`, niente
   `PLOF_TEST_LOGIN` e `PLOF_GOOGLE_CLIENT_IDS` compilato.
3. **Codice e configurazione**, come utente `plof`:
   ```sh
   git clone https://github.com/AntonioMuto/plof.git ~/plof && cd ~/plof/deploy
   ./setup.sh
   ```
   `setup.sh` crea `.env` da `.env.example` con password e segreto JWT casuali (`chmod 600`) e le
   cartelle `backups/` e `secrets/`. Un `.env` già presente non viene toccato. I valori pronti
   sono quelli della fase di prova: `PLOF_DOMAIN=:80` (HTTP sull'IP) e `PLOF_TEST_LOGIN=true`.
4. **Notifiche push** (facoltative): nella console Firebase, *Impostazioni progetto → Account di
   servizio → Genera nuova chiave privata*; il file va in `deploy/secrets/fcm.json` (`chmod 600`).
   Lo usa solo il worker. Poi nel `.env` `PLOF_FCM_CREDENTIALS=/secrets/fcm.json`; vuoto, le
   notifiche finiscono nel log.
5. **Avvio**: `./deploy.sh`. Costruisce l'immagine sulla VPS (`plof-backend:local`, con il tag
   del commit), avvia migrazioni, api, worker, Caddy, Postgres, Redis e backup, aspetta che
   l'API risponda e chiama `http://localhost/healthz` → `{"status":"ok"}`. La prima build scarica
   i moduli Go e le fonti dei dizionari: qualche minuto.
6. **Controllo da fuori**: `curl http://<IP della VPS>/healthz`. Se non risponde, la porta 80 è
   chiusa nel firewall del provider o in `ufw`.

### Dizionari

Sono dentro l'immagine (`/dict/it.txt`, `/dict/en.txt`): il Dockerfile esegue `cmd/plofdict`, che
scarica le fonti fissate a un commit e produce sempre gli stessi file (vedi `dict/README.md`).
Non serve copiarli a mano. Per provarne altri senza ricostruire si può montare `./dict` (riga
commentata in `compose.yaml`).

### L'app

- **APK di prova** (build *debug*): nel repository GitHub, *Settings → Secrets and variables →
  Actions → Variables*, `PLOF_API_URL=http://<IP della VPS>`; ogni push su `main` che tocca
  `android/` produce l'artefatto `plof-debug-apk`. In alternativa l'indirizzo si cambia
  dall'app: *Impostazioni → Server*.
- **APK release**: vedi `android/README.md`. Con un indirizzo `http://` (niente dominio) la build
  release ammette HTTP in chiaro solo perché l'indirizzo lo richiede; con `https://` no.

## Rilasci

A mano, sempre (niente accesso automatico di GitHub al server):

```sh
cd ~/plof/deploy && ./deploy.sh
```

`git pull`, build, migrazioni, poi api e worker. Le migrazioni devono restare compatibili con
la versione precedente durante il rilascio. Ogni build tiene anche il tag del commit:
per tornare indietro `PLOF_IMAGE=plof-backend:<commit> docker compose up -d`.

In alternativa all'immagine costruita sulla VPS c'è quella della CI
(`PLOF_IMAGE=ghcr.io/antoniomuto/plof-backend:latest` nel `.env`; con il pacchetto privato
serve `docker login ghcr.io` con un token `read:packages`): `deploy.sh` allora la scarica invece
di costruirla.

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
