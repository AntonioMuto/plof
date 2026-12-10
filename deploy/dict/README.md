Qui vanno gli elenchi di parole letti dall'API (montati in sola lettura su `/dict`):

- `it.txt` — italiano, una parola per riga
- `en.txt` — inglese, una parola per riga

Non sono nel repository: si copiano sulla VPS (es. `scp it.txt vps:~/plof/deploy/dict/`).
Una lingua senza file non è disponibile (le richieste rispondono `LANG_UNAVAILABLE`).
