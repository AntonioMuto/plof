# Backend di Plof!

Server Go, unica fonte di verità per tessere, tempi e punteggi (spec §5, §10).

## Pacchetti

| Pacchetto | Cosa fa |
|---|---|
| `internal/game` | Motore puro, senza I/O: configurazione per lingua, seme e generatore riproducibile, sequenza delle 25 tessere, griglia a gravità, pose manuali e automatiche, replay, percorsi, punteggio, fase di unione, risolutore, vincitore del match, confronto parole per il resoconto |
| `internal/dict` | Normalizzazione (accenti rimossi, solo A-Z), trie compatto in array piatti, caricamento da elenco |
| `cmd/plofsim` | Simulatore da riga di comando per provare il motore e tarare la distribuzione delle lettere |

### Scelte nel motore

- **Seme mai al client.** `Build.Revealed()` restituisce solo le tessere posate, la corrente e la successiva.
- **Riproducibilità.** Ogni uso del seme ha un flusso separato (`tiles`, `auto`/indice): aggiungere gli eventi Crazy non cambierà le sequenze esistenti. Il flusso è ChaCha8 con riduzione a intervallo fatta a mano, quindi non dipende dalla versione di Go. `TestSequenceGolden` blocca la sequenza di un seme noto.
- **Il tempo lo misura il servizio.** Il motore non legge l'orologio: il servizio decide se chiamare `Place` (in tempo) o `PlaceAuto` (oltre `TileTimeoutMs` + `NetworkGraceMs`). Le pose automatiche dipendono solo da seme e indice.
- **Ordine delle pose.** `Place` accetta solo l'indice atteso: un messaggio ripetuto o fuori ordine viene rifiutato (`ErrWrongIndex`).
- **Unione.** `Link.Submit` ricalcola la parola dal percorso, rifiuta se non coincide con quella dichiarata dal client, controlla lunghezza, dizionario, duplicati e tempo. Esiti e motivi sono codici stabili (`valid`/`duplicate`/`invalid`, `bad_path`, `too_short`, `not_in_dictionary`, `word_mismatch`, `late`).
- **Accenti.** Le parole accentate si giocano senza accento (CITTÀ → CITTA).
- **Configurazione.** `Config` ha i tag JSON per la tabella `game_config`; `Validate()` va chiamata quando la si carica.

## Comandi

```sh
go test ./...
go test -bench . ./internal/game
go run ./cmd/plofsim -lang it -dict parole.txt -n 1000
```

## Prossimi passi (spec §17, fase 1)

- `cmd/api`, `cmd/worker` e i moduli `auth`, `match`, `wallet`, `daily`… (spec §10.3-10.4)
- Schema PostgreSQL e migrazioni (spec §11)
- Dizionari italiano e inglese puliti, con indice di frequenza; formato binario condiviso con il client (spec §14)
- Modalità Crazy: celle bonus ed eventi oro/rossi dal seme (spec §4.4)
