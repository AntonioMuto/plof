# Backend di Plof!

Server Go, unica fonte di verità per tessere, tempi e punteggi (spec §5, §10). Richiede Go 1.25.

## Pacchetti

| Pacchetto | Cosa fa |
|---|---|
| `cmd/api` | Server HTTP; `-migrate` applica le migrazioni ed esce |
| `cmd/plofsim` | Simulatore da riga di comando per provare il motore e tarare la distribuzione delle lettere |
| `internal/game` | Motore puro, senza I/O: configurazione per lingua, seme, sequenza, griglia a gravità, pose, replay, percorsi, punteggio, unione, risolutore, vincitore del match, confronto parole |
| `internal/dict` | Normalizzazione (accenti rimossi, solo A-Z), trie compatto, caricamento da elenco |
| `internal/play` | Round giocato online: stato in Redis, timer lato server, verifica delle parole, riepilogo |
| `internal/auth` | Accesso Google, JWT, refresh token a rotazione, profilo base, eliminazione account |
| `internal/server` | Collega i moduli e definisce le rotte |
| `internal/platform` | Configurazione, database e migrazioni, aiuti HTTP |
| `migrations` | Schema PostgreSQL completo (spec §11), migrazioni goose incluse nel binario |

## API disponibili

Prefisso `/v1`, JSON, autenticazione `Authorization: Bearer <access_token>`.
Errori sempre nel formato `{"code": "...", "message": "..."}`, con codici stabili che il client traduce.

| Metodo | Percorso | Note |
|---|---|---|
| POST | `/auth/google` | `{id_token, ui_lang?}` → sessione (201 se l'account è nuovo) |
| POST | `/auth/dev` | Solo con `PLOF_ENV=dev`: `{name}` → sessione, senza Google |
| POST | `/auth/refresh` | `{refresh_token}` → nuova coppia di token; il vecchio refresh non vale più |
| POST | `/auth/logout` | `{refresh_token}` → 204 |
| GET | `/me` | Profilo |
| PATCH | `/me` | `nickname`, `avatar_id`, `birth_year` (una volta sola), `ui_lang`, `game_lang`, `profile_private` |
| DELETE | `/me` | Elimina l'account (ACC-08) |
| POST | `/practice` | `{lang}` → avvia un round di allenamento online |
| GET | `/plays/{id}` | Stato del round |
| POST | `/plays/{id}/place` | `{index, column}` o `{index, auto: true}` |
| POST | `/plays/{id}/words` | `{words: [{word, path, t_ms}]}` → esito di ciascuna |
| POST | `/plays/{id}/finish` | Chiude il round: punteggio, parole possibili, migliori mancate |
| GET | `/healthz` | Fuori da `/v1`: controlla database e Redis |

### Come funziona un round

1. `POST /practice` risponde con la tessera corrente, l'anteprima e `deadline` (3 s).
2. Ogni `place` restituisce lo stato aggiornato. Se il giocatore supera 3 s + 1,5 s di tolleranza,
   il server posa in automatico; se il client manda poi quella posa, riceve `late: true` e lo stato vero.
   Se il client sparisce, alla richiesta successiva il server recupera le pose scadute nell'ordine
   in cui sarebbero avvenute.
3. Dopo l'ultima tessera la fase è `countdown` fino a `link_starts_at`, poi `linking` fino a `link_ends_at`.
4. Le parole arrivano a lotti; il server ricostruisce la parola dal percorso, controlla tutto e
   usa il proprio orologio se quello del client è avanti.
5. `finish` (anche prima dei 90 s) chiude il round; le parole inviate dopo sono rifiutate.

Il seme resta nello stato in Redis e non compare mai nelle risposte.

### Accesso e sessioni

- Access token JWT HS256 da 15 minuti; refresh token casuale da 30 giorni, salvato solo come hash.
- Ogni refresh consuma il token e ne emette uno nuovo. Se un token già usato viene ripresentato
  (probabile furto), il server revoca tutte le sessioni dell'utente.
- Dal token Google si salva solo l'identificativo dell'account, non l'email.
- L'eliminazione scollega Google, anonimizza il profilo e revoca le sessioni; le partite restano
  legate a un utente anonimo.

## Avvio in locale

Servono PostgreSQL 15+ e Redis. Con `PLOF_ENV=dev` le migrazioni si applicano all'avvio.

```sh
cp .env.example .env      # compilare JWT_SECRET e i dizionari
set -a; . ./.env; set +a
go run ./cmd/api
```

## Test

```sh
go test ./...                                          # unità (Redis simulato con miniredis)
go test -tags integration ./internal/server            # integrazione: PostgreSQL 17 embedded
go test -bench . ./internal/game
```

Il test di integrazione scarica PostgreSQL alla prima esecuzione (in `~/.embedded-postgres-go`),
applica le migrazioni anche all'indietro e prova accesso, profilo, sessioni, eliminazione account
e un round completo via HTTP. La CI (`.github/workflows/backend.yml`) esegue tutto a ogni push.

## Scelte nel motore

- **Riproducibilità.** Ogni uso del seme ha un flusso separato (`tiles`, `auto`/indice); il flusso è
  ChaCha8 con riduzione a intervallo fatta a mano, quindi non dipende dalla versione di Go.
  `TestSequenceGolden` blocca la sequenza di un seme noto.
- **Il tempo lo misura il servizio**, non il motore: `Place` o `PlaceAuto` a seconda della scadenza.
- **Ordine delle pose.** `Place` accetta solo l'indice atteso: messaggi ripetuti o fuori ordine sono rifiutati.
- **Accenti.** Le parole accentate si giocano senza accento (CITTÀ → CITTA).

## Prossimi passi

- Match asincroni 1v1 con turni e scadenze (`match`), bot, sfida giornaliera (spec §4, §13)
- Rate limiting per utente e IP; Play Integrity per i round che danno rubini o classifica (spec §5)
- Dizionari italiano e inglese puliti, con indice di frequenza (spec §14)
- `cmd/worker`, Dockerfile e Docker Compose per la VPS (spec §10.5)
