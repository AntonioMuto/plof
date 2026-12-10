# Backend di Plof!

Server Go, unica fonte di verità per tessere, tempi e punteggi (spec §5, §10). Richiede Go 1.25.

## Pacchetti

| Pacchetto | Cosa fa |
|---|---|
| `cmd/api` | Server HTTP; `-migrate` applica le migrazioni ed esce |
| `cmd/worker` | Job ogni minuto: turni scaduti, round abbandonati, promemoria, chiusura e premi della sfida giornaliera; invio delle notifiche ogni 3 s |
| `cmd/plofdev` | Backend completo sul proprio PC per provare l'app: PostgreSQL incorporato, Redis in memoria, accesso di prova |
| `cmd/plofdict` | Genera i dizionari `it.txt` ed `en.txt` da fonti libere fissate a un commit (vedi `deploy/dict/README.md`) |
| `cmd/plofsim` | Simulatore da riga di comando per provare il motore e tarare la distribuzione delle lettere |
| `internal/game` | Motore puro, senza I/O: configurazione per lingua, seme, sequenza, griglia a gravità, pose, replay, percorsi, punteggio, unione, risolutore, vincitore del match, confronto parole |
| `internal/dict` | Normalizzazione (accenti rimossi, solo A-Z), trie compatto, caricamento da elenco |
| `internal/play` | Round giocato online: stato in Redis, timer lato server, verifica delle parole, riepilogo |
| `internal/match` | Match 1v1 asincroni: amico o casuale, ordine dei turni, scadenze, chiusura con statistiche e testa a testa, resoconto |
| `internal/bot` | Personaggi del computer: catalogo per lingua, strategie di costruzione per livello, scelta delle parole e dei tempi |
| `internal/daily` | Sfida giornaliera: seme del giorno, un tentativo, classifica generale e amici, serie, chiusura con premi, archivio |
| `internal/anticheat` | Controlli statistici sui risultati (copertura, ritmo, intervalli) prima dei premi |
| `internal/notify` | Notifiche push: dispositivi, preferenze, coda nel database, invio FCM HTTP v1, promemoria dei turni |
| `internal/progress` | Esperienza, livelli e obiettivi: premi in rubini e oggetti, idempotenti, nella transazione dell'evento |
| `internal/rating` | Glicko-2 (con l'inattività che fa crescere l'incertezza) e fasce |
| `internal/social` | Amici e richieste, blocchi, segnalazioni |
| `internal/profile` | Profilo pubblico: statistiche, vetrina, testa a testa, ultimi match, privacy |
| `internal/shop` | Negozio con rotazione settimanale e sconti, acquisti in rubini, inventario, equipaggiamento |
| `internal/wallet` | Rubini: saldo, registro dei movimenti idempotente, escrow delle poste, bonus giornaliero |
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
| POST | `/auth/dev` | Con `PLOF_ENV=dev` o `PLOF_TEST_LOGIN=true`: `{name}` → sessione, senza Google (fuori da dev nome di 16-64 caratteri) |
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
| GET | `/dict/{lang}` | Elenco delle parole (A-Z ordinate, una per riga, gzip, ETag) per il verdetto immediato sul telefono; il server resta l'arbitro |
| POST | `/matches` | `{lang, mode: friend\|random\|rubies\|bot, opponent? \| opponent_nickname?, stake?, bot_id?}` |
| GET | `/matches?status=active\|finished` | Prima i match in cui tocca a te |
| GET | `/matches/{id}` | Round, punteggi visibili, turno, scadenza, esito |
| POST | `/matches/{id}/accept` · `/decline` | Invito di un amico (giocare il proprio turno vale come accettazione) |
| POST | `/matches/{id}/cancel` | Chi ha aperto la partita la annulla finché nessuno è entrato (ricerca o invito non accettato): stato `void`, posta restituita; poi `409 NOT_CANCELLABLE` |
| POST | `/matches/{id}/rounds/{n}/start` | Avvia o riprende il round n; poi si gioca con `/plays/{id}/...` |
| GET | `/matches/{id}/recap?round=n` | Resoconto affiancato: griglie, parole in comune / solo tue / solo sue, parole possibili e le 10 migliori sfuggite |
| GET | `/me/wallet` | `{rubies, locked}` |
| GET | `/me/wallet/history?cursor=` | Movimenti, 50 per pagina |
| POST | `/rewards/login` | Bonus giornaliero (50), una volta al giorno UTC |
| GET | `/bots?lang=` | Galleria dei personaggi: livello, frasi, animazione Rive, sbloccato, vittorie e sconfitte |
| GET | `/daily?lang=` | Stato di oggi: giocata, in corso, punti, posizione, partecipanti, chiusura, serie, premi |
| POST | `/daily/start` | `{lang}`: avvia o riprende il round di oggi (uno solo); poi `/plays/{id}/...` |
| GET | `/daily/{day}/leaderboard?lang=&scope=all\|friends&offset=` | 50 righe per pagina più la propria riga e `total` (giocatori in classifica); `{day}` è `AAAA-MM-GG` o `today` |
| GET | `/daily/{day}/recap/vs-top?lang=` | Tu contro il 1°: griglie e parole affiancate (solo dopo aver giocato) |
| POST | `/daily/{day}/replay` | `{lang}`: rigioca un giorno passato come allenamento |
| GET | `/shop/catalog` | Tutti gli oggetti: prezzo, sconto della settimana, in evidenza, posseduto, come si sblocca |
| POST | `/shop/buy` | `{item_id}`: compra al prezzo della settimana |
| GET | `/me/inventory` | Oggetti posseduti (gratuiti compresi), equipaggiamento per slot, raccolta avatar |
| POST | `/me/equip` | `{slot: tile\|table\|trail\|drop\|effect\|avatar\|frame\|title, item_id}`; `item_id` vuoto = predefinito |
| GET | `/friends` | `{friends, incoming, outgoing}` |
| POST | `/friends` | `{user_id \| nickname}`: chiede l'amicizia, o la accetta se l'altro l'aveva chiesta |
| DELETE | `/friends/{id}` | Toglie un amico, ritira o rifiuta una richiesta |
| GET · POST · DELETE | `/blocks` · `/blocks/{id}` | Blocca `{user_id \| nickname}` (toglie l'amicizia e rifiuta gli inviti in sospeso), sblocca |
| POST | `/reports` | `{user_id, reason: cheating\|nickname\|abuse\|other, match_id?, note?}` → 202 |
| GET | `/users/{id}/profile` | Profilo pubblico (`me` per il proprio); se privato, a chi non è amico solo l'intestazione |
| GET | `/users/{id}/head-to-head` | Bilancio con me e ultimo match (per la rivincita) |
| GET | `/users/{id}/matches?limit=10` | Ultimi match conclusi |
| GET | `/leaderboards/rating?lang=&scope=all\|friends&offset=` | Classifica per rating con la propria riga e `total`; nella generale solo rating non provvisori |
| POST · DELETE | `/me/devices` · `/me/devices/{token}` | Registra `{token, platform?}` il token FCM del telefono / lo toglie all'uscita |
| GET · PATCH | `/me/notifications` | Preferenze: `turns`, `invites`, `results`, `daily`, `social` |
| GET | `/me/progress` | Livello, esperienza (`xp`, `level_xp`, `next_xp`) e tutti gli obiettivi, con `unlocked_at` per quelli sbloccati |
| GET | `/healthz` | Fuori da `/v1`: controlla database e Redis |

### Notifiche push (spec MUL-05)

- Ogni evento scrive la notifica in `notifications` nella sua stessa transazione, con una chiave
  che impedisce i doppioni; il worker la invia a FCM entro pochi secondi. Se la transazione fallisce
  la notifica sparisce con lei; se FCM non risponde si riprova (1, 2, 4, 8 minuti), poi si lascia.
- Tipi: `invite` (l'amico ha giocato il round 1), `turn` (tocca a te, solo quando il turno cambia
  giocatore), `turn_reminder` e `turn_last_call` (24 e 2 ore alla scadenza), `result` (a chi non ha
  chiuso il match), `expired_win` / `expired_loss`, `daily_prize` (solo podio e primo 10%),
  `friend_request`, `friend_accepted` (al massimo una al giorno per coppia).
- Testo composto dal server nella lingua dell'interfaccia; nei dati `kind`, `match_id` e i valori
  per aprire la schermata giusta. Tag per match: sul telefono la nuova sostituisce la vecchia.
  Canali Android: `turns`, `results`, `daily`, `social`.
- Mai ai bot né agli account eliminati; scartate se più vecchie di 12 ore. Un token che FCM dà per
  non registrato viene tolto. Credenziali Firebase in `PLOF_FCM_CREDENTIALS`.

### Limiti di richieste

- Finestre fisse in Redis, condivise tra le repliche (`internal/platform/ratelimit`, regole in
  `internal/server/limits.go`). Oltre il limite: 429 `RATE_LIMITED` con `Retry-After`.
- Per IP sulle rotte di accesso: 30 al minuto. Per utente: 300 al minuto in tutto (un round ne usa
  circa 30 in due minuti); più stretti per creare match (60), amici e blocchi (30), segnalazioni (10),
  acquisti (20), modifica del profilo (20).
- L'IP è quello che Caddy mette in `X-Real-IP`: l'API non va esposta direttamente su Internet.
- Se Redis non risponde le richieste passano (meglio un limite saltato che il gioco fermo).

### Risposte leggere

- gzip sulle risposte JSON (OkHttp lo gestisce da solo): il catalogo passa da 5,8 KB a 0,8 KB.
- ETag su tutte le GET autenticate: il client rimanda `If-None-Match` e, se nulla è cambiato,
  riceve 304 senza corpo (lista match, stato del giorno, negozio, bot, profili).
- `POST /plays/{id}/place` restituisce solo le pose nuove (quella confermata e le automatiche
  successive), non l'elenco intero: circa 390 byte a posa, 10 KB per costruire una griglia.
  `GET /plays/{id}` resta completo per riprendere dopo un'interruzione.
- `POST /plays/{id}/words` restituisce solo parola, esito, motivo e punti, più `play` ridotto a
  fase, punteggio, parole trovate, fine dell'unione e ora del server.
- Gli orari del round sono in UTC al millisecondo; `auto` delle pose compare solo se vero.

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

### Come funziona un match

- Ordine delle giocate (spec §4.1): A round 1 → B round 1 e 2 → A round 2 e 3 → B round 3.
  Il server accetta solo la giocata attesa (`NOT_YOUR_TURN` altrimenti).
- Ogni round ha il suo seme, uguale per i due giocatori. Un round avviato non si può ricominciare:
  richiamare `start` lo riprende.
- I punti dell'avversario in un round compaiono solo dopo averlo giocato.
- **Casuale**: si entra nel match più vecchio della stessa lingua in cui chi l'ha creato ha già giocato
  il round 1; se non c'è, se ne crea uno e si gioca subito il round 1.
- **Scadenza**: 48 h per turno. Chi non gioca in tempo perde; un match in cui l'avversario non è mai
  entrato scade senza vincitore. Un round avviato e non chiuso viene chiuso dal worker dopo 10 minuti
  con le parole già inviate.
- **Chiusura**: vince chi vince più round, poi decide la somma dei punti. Nella stessa transazione si
  aggiornano statistiche per lingua e testa a testa. Al massimo 20 match in corso per giocatore.

### Rubini (spec §6)

- Ogni movimento passa da `wallet_tx` nella stessa transazione dell'operazione che lo causa, con una
  chiave di idempotenza (`welcome:<utente>`, `login:<giorno>:<utente>`, `match:<match>:<utente>`...):
  un job rieseguito o una richiesta ripetuta non paga due volte. Il saldo non può scendere sotto zero.
- Premi: benvenuto 300, accesso giornaliero 50, vittoria 60, sconfitta 15, pareggio 30 (il pareggio
  non è nella spec: valore provvisorio). Solo per i match completati, non per gli scaduti; contro lo
  stesso amico al massimo 5 match premiati al giorno. Il match concluso riporta `rubies` guadagnati.
- **Sfida a rubini** (`mode: rubies`, posta 50/100/250/500): solo avversari casuali con la stessa
  posta; esclusi amici e chi si è sfidato nelle ultime 24 ore. Requisiti: età dichiarata e maggiore
  età certa (anno di nascita + 1), account di almeno 7 giorni, 20 round giocati. Le poste restano
  bloccate (`locked`) fino alla chiusura: il vincitore prende il piatto meno il 10%, in pareggio
  tornano indietro, chi abbandona perde la posta. Una Sfida senza avversario per 48 ore viene annullata
  e la posta restituita.

### Contro il computer (spec §4.2, §13.5)

- Sei personaggi per lingua (Pino il Pulcino … Il Professore; Pip the Chick … The Professor), scritti
  nel database all'avvio come utenti `is_bot`. Il primo è libero, gli altri si sbloccano battendo il precedente.
- Il bot gioca sul server con lo stesso motore: stessa sequenza dal seme, stesse pose a gravità. Strategie:
  1 colonne casuali, 2 alterna vocali e consonanti, 3 valuta i prefissi del dizionario attorno alla
  tessera, 4 come 3 più l'anteprima, 5 come 4 pesando i punti, 6 risolutore completo più anteprima.
  Trova il 5-8% … 32-38% delle parole possibili, con tempi realistici (≥ 1,5 s tra una parola e l'altra).
- I suoi round si giocano appena tocca a lui, nella stessa transazione: il giocatore non aspetta mai.
- Premi: solo la vittoria, 10/15/20/35/45/50 secondo il livello (provvisori), massimo 10 al giorno.
  Fuori da statistiche e testa a testa.

### Sfida giornaliera (spec §4.3)

- Il seme del giorno è casuale e salvato in `daily_challenges` al primo avvio: uguale per tutti, non
  ricavabile dalla data. Il giorno cambia a mezzanotte UTC (fuso ancora da decidere, §19.2).
- Un solo tentativo per lingua (indice unico su `round_plays`); se lo stato in Redis si perde, il
  tentativo vale 0. Classifica: punti, poi parola più lunga, poi chi ha finito prima.
- Serie: +10 rubini per giorno consecutivo giocato, fino a +100; una sola volta al giorno anche
  giocando in due lingue.
- Chiusura (worker, 10 minuti dopo mezzanotte): chiude i round rimasti aperti, ricontrolla con
  l'anti-cheat i primi 50 (copertura sospetta delle parole possibili, ritmo, intervalli troppo
  brevi), esclude i sospetti e paga: 1000 / 600 / 400, primo 10% 100, partecipazione 30.
  Idempotente come tutto il registro dei rubini.

### Negozio (spec §6.4, §7)

- Catalogo iniziale nella migrazione `00003_shop.sql`: 8 avatar gratuiti, oggetti comuni / rari / epici
  ai prezzi indicativi della spec, leggendari non in vendita (`unlock_rule` dice come si ottengono).
- Rotazione settimanale (lunedì UTC): 6 oggetti in evidenza, i primi due scontati del 30% e del 20%.
  La scelta dipende solo dalla data, quindi è uguale su tutti i server.
- Acquisto e addebito nella stessa transazione, con chiave `shop:<utente>:<oggetto>`: due richieste
  contemporanee pagano una volta sola. L'avatar si cambia solo con uno posseduto, anche da `PATCH /me`.

### Rating e abbinamento (spec §4, §6.3, MUL-02)

- Glicko-2 per lingua, aggiornato nella transazione che chiude il match; verificato sull'esempio
  del documento di Glickman. Contano solo i match con avversario casuale (anche la Sfida a rubini),
  compresi quelli persi lasciando scadere il turno; amici e bot no.
- Ogni settimana senza giocare fa crescere l'incertezza (RD). Con RD sopra 150 il rating è
  provvisorio e non entra nella classifica generale.
- Fasce (provvisorie): bronzo < 1450 ≤ argento < 1650 ≤ oro < 1850 ≤ diamante.
- Abbinamento: si entra nel match in attesa con il rating più vicino, entro 150 punti più 100 per
  ogni ora d'attesa; dopo 6 ore un match casuale accetta chiunque. La Sfida a rubini abbina solo
  giocatori della stessa fascia, anche dopo lunghe attese.

### Social e profili (spec §7.5, §8.3)

- Un'amicizia è una riga di `friends` (chi chiede → chi riceve), `pending` finché non è accettata.
  Due richieste incrociate diventano un'amicizia. Bot esclusi. Massimo 300 amici e 50 richieste in sospeso.
- Il blocco vale nei due sensi e non si rivela: per l'altro il giocatore "non esiste" (amicizia,
  sfide, profilo). Le segnalazioni restano in `reports` per la moderazione; una aperta sullo stesso
  giocatore non si duplica, massimo 20 al giorno.
- Il profilo mostra solo dati di gioco: statistiche per lingua e totali, ultimi 30 giorni, contro
  gli amici, miglior round con la griglia, sfida giornaliera e serie, vetrina, raccolta di avatar e
  tessere, lettera preferita. I match contro il computer non contano. Rating e fascia per lingua,
  obiettivi sbloccati e livello.

### Livelli e obiettivi (spec §6.2, §7.2) — valori provvisori

- Esperienza: ogni round di match 10 + punti/10 (massimo 30); fine match 40 vittoria, 25 pareggio,
  15 sconfitta; sfida giornaliera 30 al giorno. Contro il computer niente XP per i round e un terzo
  per il risultato, solo nei primi 10 match del giorno. L'allenamento non dà esperienza.
- Livello L con 50·L·(L−1) XP (100 per il 2, 1000 per il 5, 4500 per il 10). Ogni livello +100
  rubini; ogni 5 livelli un oggetto (`items.unlock_rule = {"level": L}`); una notifica.
- Obiettivi (regole nel codice, premi in `achievements`): prima vittoria, 10 e 50 vittorie (match
  non contro il computer), parola da 8 lettere, round da 100 punti, parola con 5 vocali, 25 parole
  con la Z, podio della sfida giornaliera, serie di 7 giorni, battere il computer di livello 6,
  5 amici. Il primo della sfida giornaliera riceve la cornice "Campione del giorno".
- Tutto è idempotente: `xp_events` registra ogni causa di esperienza, `user_achievements` ogni
  obiettivo, e i rubini usano chiavi `level:` e `ach:` nel registro.

### Accesso e sessioni

- Access token JWT HS256 da 15 minuti; refresh token casuale da 30 giorni, salvato solo come hash.
- Ogni refresh consuma il token e ne emette uno nuovo. Se un token già usato viene ripresentato
  (probabile furto), il server revoca tutte le sessioni dell'utente.
- Dal token Google si salva solo l'identificativo dell'account, non l'email.
- L'eliminazione scollega Google, anonimizza il profilo e revoca le sessioni; le partite restano
  legate a un utente anonimo.

## Avvio in locale

Il modo più rapido, senza installare niente (serve solo Go):

```sh
go run ./cmd/plofdict -out ../deploy/dict   # una volta: dizionari
go run ./cmd/plofdev                        # API su :8080, dati in <cache utente>/plofdev
```

Stampa gli indirizzi da scrivere nell'app (emulatore e rete locale). `-reset` riparte da zero.

Con PostgreSQL e Redis propri:

Servono PostgreSQL 15+ e Redis. Con `PLOF_ENV=dev` le migrazioni si applicano all'avvio.

```sh
cp .env.example .env      # compilare JWT_SECRET e i dizionari
go run ./cmd/plofdict -out ../deploy/dict   # genera deploy/dict/it.txt ed en.txt
set -a; . ./.env; set +a
go run ./cmd/api
```

## Docker e VPS

`backend/Dockerfile` produce un'unica immagine (distroless, utente non root) con `plof-api` e
`plof-worker`, più i dizionari in `/dict` (generati da `cmd/plofdict` durante la build: serve
Internet). Compose, Caddy, backup, `setup.sh`/`deploy.sh` e procedura di installazione sono in
[`deploy/`](../deploy/README.md).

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

- Indice di frequenza per far preferire ai bot le parole comuni
- Play Integrity per i round che danno rubini o classifica (spec §5)
- Indice di frequenza delle parole (bot che preferiscono le parole comuni) ed elenco di località per
  ripulire l'italiano (es. ROMA è ancora valida)
