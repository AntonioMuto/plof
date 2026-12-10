# Plof!

Gioco di parole "costruisci e unisci" per Android, in italiano e inglese.
Le 25 tessere cadono una alla volta in una griglia 5x5; poi si uniscono lettere adiacenti
per formare parole. Il cuore è il 1 vs 1 asincrono: stessa sequenza di tessere, griglie diverse.

La specifica completa è in [docs/specifica.md](docs/specifica.md).

## Struttura

| Cartella | Contenuto | Stato |
|---|---|---|
| [backend/](backend/) | Server Go: motore di gioco, dizionario, API, accesso, schema del database (spec §10-12) | Motore, accesso, round online, match 1v1, rubini e Sfida a rubini; con test |
| [android/](android/) | App Kotlin/Compose (spec §10.1) | Struttura e icona dell'app |
| [design/](design/) | Logo, icone, sorgenti del disegno e script per rigenerarli | Pronto |
| [docs/](docs/) | Specifica di progetto | v0.5 |

## Backend

Richiede Go 1.25.

```sh
cd backend
go test ./...                       # test del motore e del dizionario
go run ./cmd/plofsim -lang it       # genera una griglia con pose automatiche
go run ./cmd/plofsim -lang it -dict parole.txt          # ... e la risolve
go run ./cmd/plofsim -lang it -dict parole.txt -n 1000  # statistiche per la taratura
```

Il dizionario non è incluso: la scelta della fonte e la revisione sono ancora aperte (spec §14, §19.2).
Per le prove va bene un elenco con licenza MIT come
[paroleitaliane](https://github.com/napolux/paroleitaliane) (una parola per riga).

## Logo e icone

Gli asset in `design/logo/` e le icone Android in `android/app/src/main/res/` si rigenerano con:

```sh
pip install fonttools
python design/tools/build_icons.py --font "Fredoka[wdth,wght].ttf"
bash design/tools/render_png.sh "/percorso/di/chrome"
```

Dettagli in [design/README.md](design/README.md).
