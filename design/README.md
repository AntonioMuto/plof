# Design di Plof!

## Logo e icone (`logo/`)

Generati da `tools/build_icons.py` a partire dal disegno in `logo-source/Plof.dc.html`.
Le lettere sono convertite in tracciati: i file non dipendono dal font installato.

| File | Uso |
|---|---|
| `plof-icon.svg`, `plof-icon-1024.png` | Icona dell'app, angoli arrotondati |
| `plof-icon-small.svg` | Sotto i 48 px: tessera più grande, fessura rubino, niente linee di caduta |
| `plof-icon-mono.svg` | Versione a un colore |
| `plof-icon-store.svg`, `plof-icon-store-512.png` | Google Play: quadrato pieno 512x512, gli angoli li arrotonda lo store |
| `plof-wordmark.svg` | Scritta "plof!" per fondi chiari (inchiostro, punto esclamativo rubino) |
| `plof-wordmark-on-felt.svg` | Per fondo feltro (crema, punto esclamativo rubino chiaro) |
| `plof-wordmark-on-ink.svg` | Per fondo inchiostro (bianco, punto esclamativo oro) |
| `plof-wordmark-on-ruby.svg` | Per fondo rubino (tutto bianco) |
| `preview.png` | Foglio di controllo con tutte le versioni |

Le scritte hanno fondo trasparente.

**Regole d'uso**: sempre minuscolo, con il punto esclamativo. Spazio libero attorno pari
all'altezza della "p". Mai deformare, ruotare o aggiungere ombre.

**Colori**: Feltro #0D4F4B · Feltro scuro #093B38 · Tessera #FFF4DC · Rubino #E5384F ·
Oro #FFD166 · Inchiostro #1B1A2E. **Font**: Fredoka Bold (logo, tessere, titoli), Inter (testi).

## Rigenerare

```sh
pip install fonttools
# Fredoka (OFL): https://github.com/google/fonts/tree/main/ofl/fredoka
python design/tools/build_icons.py --font "Fredoka[wdth,wght].ttf"
bash design/tools/render_png.sh "/percorso/di/chrome"   # PNG con Chrome headless
```

## Sorgenti (`logo-source/`)

Esportazione del progetto "Logo del gioco di parole": `Plof.dc.html` (logo definitivo) e
`Main.dc.html` (le tre proposte iniziali: Plof!, Tocco, Tumblo). Per vederle serve un server
locale nella cartella (`python -m http.server`), come spiegato nel loro README.
