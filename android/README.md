# App Android di Plof!

Kotlin + Jetpack Compose, Android 8.0+ (minSdk 26, targetSdk 36). Pacchetto `app.plof.game`
(`app.plof.game.debug` per le build di prova, installabili accanto alla versione pubblicata).

## Cosa c'è

- **Home**: lettere P-L-O-F che cadono, profilo (avatar, nickname, livello, rubini), bonus di
  accesso del giorno, scheda della sfida giornaliera (stato, chiusura, serie), le quattro modalità
  (contro il computer, partita veloce, sfida a un amico, sfida a rubini), le mie partite con il
  numero di turni in attesa, classifiche, negozio, profilo, allenamento e lingua delle parole.
  Se la sfida di oggi è già giocata la scheda mostra la posizione ("1° su 12 giocatori · 85 punti").
- **Sfida giornaliera**: stessa griglia per tutti, un tentativo; a fine round porta alla classifica.
- **Partite 1v1** (`/v1/matches`): elenco attive/concluse; nuova partita con scelta del bot
  (quelli non ancora sbloccati sono chiusi), avversario casuale, amico per nickname o sfida a
  rubini (posta 50-500, con le condizioni per giocare); schermata della partita con ritratti,
  punteggio, round per round, accetta/rifiuta, "Gioca il round N" e scadenza del turno.
  Finché nessun avversario è entrato (ricerca o invito non ancora accettato) la partita si può
  annullare (`POST /v1/matches/{id}/cancel`): la posta in rubini torna indietro.
  Toccando un round giocato da entrambi si apre il suo resoconto.
- **Personaggi del computer**: sei ritratti disegnati in Compose (pulcino, nonna, scienziato,
  scacchista, pirata, professore) con una frase di presentazione; quelli bloccati sono spenti.
- **Classifiche**: di oggi (sfida giornaliera) e rating, per tutti o solo amici. In alto la
  propria posizione ("3° su 48 giocatori", con la fascia di rating), poi righe con medaglia per i
  primi tre, ritratto e punteggio.
- **Negozio** (`/v1/shop`): vetrina della settimana con sconti e scadenza, categorie (avatar,
  tessere, tavoli, scie, cadute, effetti, cornici), anteprima di ogni oggetto, acquisto in rubini e
  "Usa"/"Togli". Gli oggetti equipaggiati si vedono davvero in partita: colore delle tessere e del
  tavolo, scia del dito, modo in cui cadono le lettere, festa a ogni parola.
- **Profilo**: avatar con cornice e titolo (si cambiano da qui), livello e XP, statistiche
  (totali, italiano, inglese), rating, sfida giornaliera, collezione e obiettivi.
  Gli avatar sono disegnati in Compose (`core/ui/Portraits.kt`), niente immagini esterne.
- **Impostazioni**: volume di musica ed effetti (cursori, salvati sul telefono), vibrazione,
  nickname, lingua dell'app (sistema, italiano, inglese: cambia subito e viene salvata anche sul
  server), lingua delle parole, server (solo nelle build di prova), versione e crediti.
- **Round** completo, giocato contro il server (`/v1/practice`, `/v1/daily/start`,
  `/v1/matches/{id}/rounds/{n}/start`, `/v1/plays/...`):
  - costruzione: tessera corrente con barra dei 3 secondi, anteprima, tocco su una colonna
    (la tessera cade subito, il server conferma); pose automatiche allo scadere del tempo;
  - caduta con rimbalzo, schiacciamento all'atterraggio, sbuffo di polvere e vibrazione;
  - conto alla rovescia 3-2-1-Via!;
  - unione: dito sulle tessere (8 direzioni, si torna indietro ripassando sulla penultima), scia
    luminosa, parola e punti in tempo reale; verde con coriandoli, giallo se già trovata, rosso con
    scossone se non valida; timer di 90 s e tasto Fine;
  - riepilogo: punteggio che sale, parole trovate su quelle possibili, prima le migliori parole
    sfuggite e sotto quelle trovate, con un filtro tra le proprie e quelle dell'avversario (o del
    primo della sfida giornaliera); le parole trovate da entrambi sono barrate perché non valgono.
    Toccando una parola la griglia mostra il suo percorso: lettere numerate in ordine, le altre
    spente; le parole dell'avversario si vedono sulla sua griglia (le stesse lettere cadono in un
    altro ordine).
- **Verdetto immediato**: l'elenco delle parole della lingua (`GET /v1/dict/{lang}`, ~1,7 MB
  compresso per l'italiano) si scarica dalla home e resta nei file dell'app; a ogni avvio si chiede
  solo se è cambiato (ETag). Una parola si giudica sul telefono con una ricerca binaria e si colora
  subito; il server la riceve in coda, in ordine, e resta l'arbitro: se dice altro, vince lui.
  Appena si inizia una parola nuova l'esito della precedente sparisce.
- **Suoni e musica**, tutti sintetizzati da `tools/sounds.py` (niente campioni esterni):
  tonfo delle tessere (più grave per le righe basse), "bloop" delle pose automatiche, una nota di
  marimba per ogni lettera che sale sulla scala pentatonica, campanelle per le parole valide
  (arpeggio più lungo da 6 lettere), suoni morbidi per già trovata e non valida, rintocchi del conto
  alla rovescia, gong a fine tempo, fanfara del riepilogo; due musiche in loop (menu e partita).
  Avvisi del tempo discreti: due tic di legno quando la tessera sta per cadere da sola, un battito
  a ogni secondo negli ultimi 10 (con la musica abbassata). Volumi nelle impostazioni;
  la musica si ferma in background e non parte se un'altra app sta già suonando.
- Tema a feltro con i colori del marchio, font Fredoka (tessere e titoli) e Inter (testi),
  entrambi con licenza OFL (`app/src/main/assets/licenses/`). Testi in italiano e inglese.

## Struttura

```
app/src/main/java/app/plof/game/
  MainActivity.kt          navigazione e contenitore delle dipendenze (PlofApp)
  core/game/Board.kt       regole della griglia condivise col server (caduta, adiacenza, punti)
  core/network/            client delle API (OkHttp + kotlinx.serialization), rinnovo del token
  core/data/Settings.kt    sessione, indirizzo del server, lingua, volumi, vibrazione
  core/data/DictionaryStore.kt  dizionari scaricati e salvati sul telefono
  core/game/WordList.kt    elenco di parole compatto con ricerca binaria
  core/audio/Sounds.kt     effetti (SoundPool) e musica (MediaPlayer con dissolvenze)
  core/ui/                 tema, tessera, pulsanti, barra del tempo, particelle, vibrazione,
                           pezzi comuni delle schermate (Screens.kt)
  feature/home/            schermata iniziale
  feature/game/            ViewModel del round (allenamento, giornaliera, round di partita),
                           griglia, schermata di gioco, riepilogo con percorso delle parole
  feature/match/           elenco partite, nuova partita, dettaglio della partita
  feature/social/          classifiche
  feature/settings/        impostazioni
```

Per ora un solo modulo e niente Hilt: un contenitore a mano e una pila di schermate in
`MainActivity` bastano. Si passerà ai moduli per funzionalità (spec §10.4) con negozio e profilo.

## Accesso di prova

Al primo avvio l'app genera un identificativo casuale e lo usa con `POST /v1/auth/dev`: ogni
telefono è un giocatore diverso, senza account Google. Il server lo accetta solo con
`PLOF_ENV=dev` o `PLOF_TEST_LOGIN=true` (mai in produzione).

## Indirizzo del server

Nelle build di prova l'indirizzo si cambia dall'app (*Impostazioni → Server*) e l'HTTP in
chiaro è permesso (`src/debug/res/xml/network_security_config.xml`). Nella build di rilascio
l'indirizzo è fisso: l'HTTP in chiaro è ammesso solo se `plof.apiUrl` comincia con `http://`
(VPS senza dominio); con `https://` no. Il valore viene da `plof.apiUrl`:

| Dove gira il server | Indirizzo |
|---|---|
| Sul PC, app nell'emulatore | `http://10.0.2.2:8080` (predefinito) |
| Sul PC, app sul telefono (stessa Wi-Fi) | `http://<IP del PC>:8080` |
| Sulla VPS | `http://<IP della VPS>` |

## Compilare e provare

Serve JDK 17 o più recente e l'SDK Android (Android Studio lo installa).

```sh
cd android
./gradlew testDebugUnitTest assembleDebug          # test e APK di prova
./gradlew assembleDebug -Pplof.apiUrl=http://1.2.3.4   # APK già puntato alla VPS
```

L'APK è in `app/build/outputs/apk/debug/app-debug.apk`. Per il server sul PC:
`cd backend && go run ./cmd/plofdev` (PostgreSQL e Redis inclusi, vedi backend/README.md).

### APK di rilascio

```sh
./gradlew assembleRelease -Pplof.apiUrl=http://<IP della VPS> -Pplof.versionCode=2 -Pplof.versionName=0.2.0
```

Minificato con R8 (`app/build/outputs/apk/release/app-release.apk`). Per firmarlo serve un
keystore, che resta fuori dal repository:

```sh
keytool -genkeypair -v -keystore plof-release.jks -alias plof -keyalg RSA -keysize 4096 -validity 10000
```

poi `android/keystore.properties` (ignorato da git):

```properties
storeFile=../plof-release.jks
storePassword=...
keyAlias=plof
keyPassword=...
```

oppure le variabili `PLOF_KEYSTORE`, `PLOF_KEYSTORE_PASSWORD`, `PLOF_KEY_ALIAS`,
`PLOF_KEY_PASSWORD`. Senza, l'APK esce non firmato. Il keystore va conservato con cura: senza,
non si possono pubblicare aggiornamenti della stessa app.

**Senza compilare**: a ogni modifica su `main` GitHub costruisce l'APK. In *Actions → android →
l'ultima esecuzione → Artifacts* si scarica `plof-debug-apk`, si copia sul telefono e si installa
(Android chiede di consentire l'installazione da questa fonte). Con la variabile del repository
`PLOF_API_URL` (*Settings → Secrets and variables → Actions → Variables*) l'APK punta già a quel server.

## Suoni

`python tools/sounds.py` (numpy e scipy) rigenera i WAV in `app/src/main/res/raw/`. Per cambiare
un suono si modifica la sua funzione nello script e si rilancia.

## Icone

Le icone adattive in `res/drawable` e `res/mipmap-anydpi-v26` sono generate da
`design/tools/build_icons.py`. L'icona per Google Play è `design/logo/plof-icon-store-512.png`.

## Prossimi passi

- Richieste di amicizia e lista amici
- Notifiche push (FCM), accesso Google
