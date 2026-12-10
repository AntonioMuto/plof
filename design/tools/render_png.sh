#!/usr/bin/env bash
# Ricava i PNG del logo dalle pagine generate da build_icons.py, con Chrome headless.
# Uso: design/tools/render_png.sh [percorso di chrome]
set -euo pipefail

cd "$(dirname "$0")/../logo"
# Su Windows (Git Bash) Chrome vuole percorsi nativi
HERE="$(pwd -W 2>/dev/null || pwd)"
CHROME="${1:-${CHROME:-chrome}}"

shot() { # pagina, file di uscita, larghezza, altezza
  "$CHROME" --headless=new --disable-gpu --hide-scrollbars --force-device-scale-factor=1 \
    --default-background-color=00000000 --window-size="$3,$4" \
    --screenshot="$HERE/$2" "file:///$HERE/render/$1" >/dev/null 2>&1
  echo "  $2 (${3}x${4})"
}

shot store-512.html plof-icon-store-512.png 512 512   # Google Play: 512x512, quadrato pieno
shot icon-1024.html plof-icon-1024.png 1024 1024     # Icona con angoli arrotondati, uso generico
shot preview.html preview.png 1200 820                # Foglio di controllo
