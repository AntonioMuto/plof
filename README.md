# Plof!

Gioco di parole "costruisci e unisci" per Android, in italiano e inglese.
Le 25 tessere cadono una alla volta in una griglia 5x5; poi si uniscono lettere adiacenti
per formare parole. Il cuore è il 1 vs 1 asincrono: stessa sequenza di tessere, griglie diverse.

La specifica completa è in [docs/specifica.md](docs/specifica.md).

## Struttura

| Cartella | Contenuto | Stato |
|---|---|---|
| [backend/](backend/) | Server Go: motore di gioco, dizionario, API, accesso, schema del database (spec §10-12) | Completo per la v1: round, match, rubini, giornaliera, bot, negozio, social, rating, notifiche, obiettivi; con test |
| [deploy/](deploy/) | Docker Compose per la VPS | Pronto, da provare sulla VPS |
| [android/](android/) | App Kotlin/Compose (spec §10.1) | Home e round di allenamento completo contro il server, con animazioni ed effetti |
| [design/](design/) | Logo, icone, sorgenti del disegno e script per rigenerarli | Pronto |
| [docs/](docs/) | Specifica di progetto | v0.5 |

## Backend

Richiede Go 1.25.

```sh
cd backend
go test ./...                       # test del motore e del dizionario
go run ./cmd/plofsim -lang it       # genera una griglia con pose automatiche
go run ./cmd/plofsim -lang it -dict ../deploy/dict/it.txt          # ... e la risolve
go run ./cmd/plofsim -lang it -dict ../deploy/dict/it.txt -n 1000  # statistiche per la taratura
```

I dizionari si generano con `go run ./cmd/plofdict -out ../deploy/dict` (fonti e regole in
[deploy/dict/README.md](deploy/dict/README.md)); `go run ./cmd/plofdev` avvia tutto il backend sul PC.

## Logo e icone

Gli asset in `design/logo/` e le icone Android in `android/app/src/main/res/` si rigenerano con:

```sh
pip install fonttools
python design/tools/build_icons.py --font "Fredoka[wdth,wght].ttf"
bash design/tools/render_png.sh "/percorso/di/chrome"
```

Dettagli in [design/README.md](design/README.md).
