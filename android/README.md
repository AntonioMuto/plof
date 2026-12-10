# App Android di Plof!

Kotlin + Jetpack Compose, Android 8.0+ (minSdk 26, targetSdk 36). Pacchetto `app.plof.game`
(`app.plof.game.debug` per le build di prova, installabili accanto alla versione pubblicata).

## Cosa c'è

- **Home**: lettere P-L-O-F che cadono, accesso di prova automatico, scelta della lingua delle parole.
- **Round di allenamento** completo, giocato contro il server (`/v1/practice`, `/v1/plays/...`):
  - costruzione: tessera corrente con barra dei 3 secondi, anteprima, tocco su una colonna
    (la tessera cade subito, il server conferma); pose automatiche allo scadere del tempo;
  - caduta con rimbalzo, schiacciamento all'atterraggio, sbuffo di polvere e vibrazione;
  - conto alla rovescia 3-2-1-Via!;
  - unione: dito sulle tessere (8 direzioni, si torna indietro ripassando sulla penultima), scia
    luminosa, parola e punti in tempo reale; verde con coriandoli, giallo se già trovata, rosso con
    scossone se non valida; timer di 90 s e tasto Fine;
  - riepilogo: punteggio che sale, parole trovate su quelle possibili, migliori parole sfuggite.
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
  a ogni secondo negli ultimi 10 (con la musica abbassata). Interruttori di musica ed effetti in alto
  nella home; la musica si ferma in background e non parte se un'altra app sta già suonando.
- Tema a feltro con i colori del marchio, font Fredoka (tessere e titoli) e Inter (testi),
  entrambi con licenza OFL (`app/src/main/assets/licenses/`). Testi in italiano e inglese.

## Struttura

```
app/src/main/java/app/plof/game/
  MainActivity.kt          navigazione e contenitore delle dipendenze (PlofApp)
  core/game/Board.kt       regole della griglia condivise col server (caduta, adiacenza, punti)
  core/network/            client delle API (OkHttp + kotlinx.serialization), rinnovo del token
  core/data/Settings.kt    sessione, indirizzo del server, lingua, audio
  core/data/DictionaryStore.kt  dizionari scaricati e salvati sul telefono
  core/game/WordList.kt    elenco di parole compatto con ricerca binaria
  core/audio/Sounds.kt     effetti (SoundPool) e musica (MediaPlayer con dissolvenze)
  core/ui/                 tema, tessera, pulsanti, barra del tempo, particelle, vibrazione
  feature/home/            schermata iniziale
  feature/game/            ViewModel del round, griglia, schermata di gioco, riepilogo
```

Per ora un solo modulo e niente Hilt: con poche schermate un contenitore a mano è più semplice.
Si passerà ai moduli per funzionalità (spec §10.4) quando arriveranno match, negozio e profilo.

## Accesso di prova

Al primo avvio l'app genera un identificativo casuale e lo usa con `POST /v1/auth/dev`: ogni
telefono è un giocatore diverso, senza account Google. Il server lo accetta solo con
`PLOF_ENV=dev` o `PLOF_TEST_LOGIN=true` (mai in produzione).

## Indirizzo del server

Nelle build di prova l'indirizzo si cambia dall'app (in fondo alla home, "Server di prova") e
l'HTTP in chiaro è permesso (`src/debug/res/xml/network_security_config.xml`); nella build di
rilascio solo HTTPS. Il valore iniziale viene da `plof.apiUrl` in `gradle.properties`:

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

- Match 1v1 (lista, turni, resoconto animato), sfida giornaliera, contro il computer
- Negozio, inventario, profilo, amici, obiettivi
- Suoni (SoundPool) e musica, notifiche push (FCM), accesso Google
