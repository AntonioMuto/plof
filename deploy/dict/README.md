Elenchi di parole letti dall'API: `it.txt` (italiano) e `en.txt` (inglese), una parola per riga.

**Sulla VPS non servono qui**: l'immagine Docker li genera durante la build e li contiene già in
`/dict`. Questa cartella serve per le prove sul proprio computer (`plofdev`, `plofsim`) e, se si
vuole, per montare elenchi diversi senza ricostruire (riga commentata in `compose.yaml`).

```sh
cd backend
go run ./cmd/plofdict -out ../deploy/dict
```

Una lingua senza file non è disponibile (le richieste rispondono `LANG_UNAVAILABLE`). L'API
legge i dizionari all'avvio.

## Fonti e regole

| Lingua | Fonte | Licenza |
|---|---|---|
| Italiano | [napolux/paroleitaliane](https://github.com/napolux/paroleitaliane), commit `2951524` | MIT (il testo è in testa a `it.txt`) |
| Inglese | ENABLE, copia in [dolph/dictionary](https://github.com/dolph/dictionary), commit `233d25a` | Pubblico dominio |

Le fonti sono fissate a un commit: rigenerando si ottiene sempre lo stesso risultato. Regole:

- parole normalizzate come fa il server: maiuscole, accenti tolti, solo A-Z;
- almeno 3 lettere;
- solo parole componibili con le tessere della lingua: la Q solo dentro la tessera QU, niente
  lettere assenti dal sacchetto (in italiano J, K, W, X, Y), non più ripetizioni di quante il
  sacchetto ne consenta (in inglese una sola Z, J, X e QU: niente JAZZ né PIZZA);
- italiano: le liste di sole parole (660.000, 60.000, 1.000 comuni), più le forme flesse della
  lista da 280.000 che non sono nomi o cognomi. Le liste "con nomi propri" contengono anche parole
  comuni assenti altrove ("case"), ma pure città e persone: da lì una parola entra solo se è la
  flessione di una parola già nota (casa → case) e non è un nome. Parolacce escluse.
  Esclusa la lista delle coniugazioni (licenza CC BY-SA): le altre ne coprono già l'85%.

Risultato attuale: 687.453 parole italiane, 171.328 inglesi. Su 300 griglie simulate
(`go run ./cmd/plofsim -dict ../deploy/dict/it.txt -n 300`) la mediana è di circa 500 parole
possibili per griglia in italiano e 250 in inglese.

Limiti noti: qualche nome di città resta (ROMA), e mancano le frequenze d'uso, che serviranno
ai bot per preferire le parole comuni.
