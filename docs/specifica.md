# Plof! – Specifica di progetto

Gioco di parole "costruisci e unisci" per Android, in italiano e inglese.

> Nome: **Plof!** · Store: "Plof! – Word Duel" (EN), "Plof! – Sfida di parole" (IT)
> Versione documento: 0.5, 10 dicembre 2026
> Prototipo giocabile di riferimento: artifact "Plof!, prototipo" (web). Logo: artifact "Logo del gioco di parole".

---

## Indice

1. [Visione](#1-visione)
2. [Nome e marchio](#2-nome-e-marchio)
3. [Regole di gioco](#3-regole-di-gioco)
4. [Modalità di gioco e lingue](#4-modalità-di-gioco-e-lingue)
5. [Equità e anti-cheat](#5-equità-e-anti-cheat)
6. [Economia: i rubini](#6-economia-i-rubini)
7. [Personalizzazione, grafica e audio](#7-personalizzazione-grafica-e-audio)
8. [Requisiti funzionali](#8-requisiti-funzionali)
9. [Requisiti non funzionali](#9-requisiti-non-funzionali)
10. [Architettura](#10-architettura)
11. [Modello dati](#11-modello-dati)
12. [API](#12-api)
13. [Flussi principali](#13-flussi-principali)
14. [Dizionario](#14-dizionario)
15. [Privacy, sicurezza e conformità](#15-privacy-sicurezza-e-conformità)
16. [Metriche e analytics](#16-metriche-e-analytics)
17. [Roadmap](#17-roadmap)
18. [Rischi](#18-rischi)
19. [Decisioni](#19-decisioni)

---

## 1. Visione

Un gioco di parole per Android, in **italiano e inglese**, che unisce due abilità:

1. **Strategia di costruzione**: il giocatore riceve 25 tessere-lettera, una alla volta, e deve farle cadere in una griglia 5x5 (stile Forza 4) con pochi secondi per decidere.
2. **Velocità di ricerca**: a griglia piena parte un round a tempo in cui si uniscono lettere adiacenti per formare parole (stile Ruzzle).

Il cuore competitivo è il **1 vs 1 asincrono**: entrambi gli sfidanti ricevono la stessa sequenza di tessere, ma ognuno costruisce la propria griglia. Vince chi costruisce meglio **e** trova più parole.

**Differenziazione rispetto ai concorrenti**

| Gioco | Costruzione griglia | Unione a percorso | 1v1 asincrono |
|---|---|---|---|
| Ruzzle | No (griglia data) | Sì | Sì |
| 5x5 / Word Grid (carta e penna) | Sì | No (parole in riga/colonna) | No |
| WordTactics | Sì | Sì | No (solo singolo) |
| **Plof!** | **Sì, a gravità e a tempo** | **Sì** | **Sì**, più sfida giornaliera e computer |

Il gioco si regge su tre motori di ritorno: **sfide con gli amici** (con il resoconto animato da mostrare), **sfida giornaliera** con classifica e premi, e **collezione** di oggetti sbloccati con i rubini guadagnati giocando.

**Pubblico**: adulti e ragazzi che giocano a Ruzzle, Wordle, Scarabeo/Scrabble, Paroliere/Boggle, prima in Italia e nei paesi di lingua inglese. Sessioni brevi (circa 2-3 minuti per round).

---

## 2. Nome e marchio

**Deciso: Plof!** Il suono della tessera che atterra nella colonna: onomatopea comprensibile in italiano e in inglese, corta, allegra, con un suono di marca già pronto (il "plof" di ogni tessera).

| Elemento | Valore |
|---|---|
| Nome | Plof! (con punto esclamativo nel logo; nei testi correnti si può scrivere Plof) |
| Nome sullo store | "Plof! – Word Duel" (inglese), "Plof! – Sfida di parole" (italiano) |
| Logo | Scritta "plof!" in Fredoka Bold minuscolo, punto esclamativo rosso rubino |
| Icona | Tessera crema con la P che cade in una fessura, su fondo verde feltro, con due piccoli segni rubino d'impatto |
| Colori | Feltro #0D4F4B · Feltro scuro #093B38 · Tessera #FFF4DC · Rubino #E5384F · Oro #FFD166 · Inchiostro #1B1A2E |
| Font | Fredoka (titoli, tessere, logo), Inter (testi) |
| Suono di marca | Il "plof" morbido di legno su feltro, usato anche all'avvio dell'app |
| Pacchetto Android | da definire, es. `app.plof.game` (dipende dal dominio registrato) |

Il processo di scelta resta qui sotto per riferimento.

### Criteri

- Corto (una parola, massimo due), facile da pronunciare **sia in italiano sia in inglese**.
- Evoca lettere, tessere, caduta o il duello.
- Inventato o poco comune: i nomi descrittivi (Wordfall, Letterfall, Word Drop, Tiles Fall, Tessera, Tessel…) sono già usati da altri giochi.
- Libero: nessun marchio registrato simile nella classe 9/41, nome del pacchetto e dominio disponibili.

### Nomi scartati

| Nome | Motivo |
|---|---|
| Tessere, Tessera, Tessel, Tesserae | Già usati da altri giochi di tessere e puzzle |
| Tesseract | Nome di un noto software di riconoscimento testi (OCR) e di un oggetto dei film Marvel: confusione e rischio marchio |
| TileLink | Descrittivo, poco memorabile, suona come un prodotto tecnico |
| Wordfall, Letterfall, Word Drop, Wordrop, Tiles Fall, Stackle, Lettrix | Già usati da giochi di parole esistenti |

### Candidati

| Nome | Idea | Pro | Contro |
|---|---|---|---|
| **Plof!** (consigliato) | Il suono della tessera che cade e "atterra" nella colonna | Onomatopea capita in tutte le lingue, cortissimo, allegro, si presta a un logo e a un suono di marca; il gioco fa davvero "plof" a ogni tessera | Esistono piccoli giochi con nomi simili (Plop, Ploop): serve un nome store distintivo, es. "Plof! Word Duel" |
| **Tocco** | La tessera si piazza e si unisce "toccando"; "toc" è anche il rumore del legno | Italiano ma facile in inglese, elegante | In inglese non ha significato: va spiegato con il sottotitolo |
| **Tumblo** | Le lettere che ruzzolano (tumble) | Inglese giocoso, suona bene anche in italiano | Ricorda Tumblr |

Nome sullo store suggerito: **"Plof! – Word Duel"** (inglese) e **"Plof! – Sfida di parole"** (italiano).

### Verifiche da fare prima di scegliere

- [ ] Ricerca sul Play Store e sull'App Store per nomi identici o simili.
- [ ] Ricerca marchi su EUIPO (eSearch plus), UIBM e, per i paesi anglofoni, WIPO Global Brand Database e USPTO, classi 9 e 41.
- [ ] Disponibilità del dominio (.com o .app, più .it) e degli account social.
- [ ] Verifica che il nome non abbia significati sgradevoli in inglese o in italiano (slang compreso).
- [ ] Test rapido con 10-20 potenziali giocatori: quale nome ricordano dopo un giorno?

---

## 3. Regole di gioco

Tutti i valori in **grassetto** sono parametri configurabili lato server (tabella `game_config`) per poterli bilanciare senza rilasciare un nuovo client.

### 3.1 Fase 1: costruzione

- Griglia **5x5** vuota.
- Il server genera una sequenza di **25** tessere dal seme della partita.
- Il giocatore vede la **tessera corrente** e **una sola tessera successiva** (anteprima di 1).
- Ha **3 secondi**, fissi per tutti i livelli, per toccare una colonna: la tessera cade nella cella libera più in basso di quella colonna.
- Le colonne piene sono disabilitate.
- **Allo scadere del tempo** la tessera viene piazzata dal server in una colonna libera casuale (casualità derivata dal seme, quindi riproducibile).
- Le tessere non si possono spostare né annullare.
- Una barra di tempo visibile si svuota sotto la tessera corrente.

**Perché il timer**: impedisce di prepararsi le parole con calma prima del round di unione e rende la costruzione istintiva.

### 3.2 Fase 2: unione

- Parte **automaticamente** dopo un conto alla rovescia di **3 secondi** dalla posa dell'ultima tessera.
- Durata **90 secondi**.
- Il giocatore trascina il dito su tessere adiacenti (8 direzioni, diagonali comprese) senza riusare una tessera nella stessa parola.
- Al rilascio la parola viene inviata:
  - valida e nuova: verde, punti assegnati;
  - già trovata: gialla, nessun punto;
  - non valida: rossa con un breve scossone, **nessuna penalità**.
- Lunghezza minima **3 lettere**.

### 3.3 Distribuzione delle lettere

- La **Q** compare solo come tessera unica **"QU"**: una tessera, due lettere. Nelle parole conta come 2 lettere (anche per il bonus di lunghezza). Peso 4 tra le consonanti; massimo 1 per sequenza.
- Alfabeto delle tessere: 20 lettere singole (A-Z senza J, K, Q, W, X, Y) più QU.
- Ogni sequenza contiene **12 vocali e 13 consonanti**, estratte con pesi basati sulla frequenza dell'italiano e poi mescolate.
- Pesi iniziali (da bilanciare con i dati di gioco):

| Gruppo | Pesi |
|---|---|
| Vocali | A 117 · E 118 · I 113 · O 98 · U 30 |
| Consonanti | N 69 · L 65 · R 64 · T 56 · S 50 · C 45 · D 37 · P 30 · M 25 · V 21 · G 16 · Z 12 · F 10 · B 9 · H 5 · QU 4 |

- Vincolo anti-sfortuna da valutare: nessuna lettera ripetuta più di **4** volte per sequenza.

### 3.4 Punteggio

- Valore delle lettere (stile Scarabeo italiano):
  A, E, I, O = 1 · C, R, S, T = 2 · L, M, N, U = 3 · B, D, F, G, P, V = 5 · H, Z = 8 · QU = 8
- **Punteggio parola** = somma dei valori + **5 punti per ogni lettera oltre la quarta**.
- Le **celle bonus** (DL/TL/DP/TP) e le tessere oro/rosse esistono **solo nella modalità Crazy** (§4.4). La modalità classica resta pulita.

### 3.5 Fine round

- Mostra: punteggio, parole trovate, **parole totali presenti nella griglia** e punteggio potenziale, le migliori parole mancate.
- Nei match contro un avversario (amico, casuale o computer) si apre il **resoconto animato** descritto in §3.6.

### 3.6 Resoconto del match animato

Schermata chiave per capire chi ha vinto e perché. Si apre alla fine di ogni round giocato da entrambi e a fine match.

**Layout (telefono in verticale)**

```
┌───────────────────────────────────────┐
│  [avatar] Marco 142   vs   118 Giulia [avatar] │
│  ███████████████░░░░   ░░░░██████████████ │  ← barre punteggio che crescono
├──────────────────┬────────────────────┤
│  griglia di Marco │ griglia di Giulia  │  ← mini griglie con le skin di ciascuno
├──────────────────┴────────────────────┤
│  In comune (12)                       │
│  CASA 6 · RETE 6 · ORE 4 · ...        │
│  Solo Marco (9)       Solo Giulia (6) │
│  PARETE 22            TORTA 13        │
│  ...                  ...             │
├───────────────────────────────────────┤
│  La migliore che vi è sfuggita: PRESTO 23 │
│  [Rivincita]  [Condividi]  [Chiudi]       │
└───────────────────────────────────────┘
```

**Sequenza dell'animazione (circa 4-6 secondi, saltabile con un tocco)**

1. Entrano i due avatar con nickname e skin delle tessere di ciascuno.
2. Le parole **in comune** volano al centro una alla volta e si annullano a vicenda (nessuno ci guadagna rispetto all'altro).
3. Le parole **solo mie** e **solo sue** cadono nelle rispettive colonne. Le barre dei punteggi salgono di pari passo, con il contatore che scorre.
4. La barra del vincitore supera l'altra: corona, coriandoli, avatar che salta; l'altro avatar si "sgonfia". In pareggio, stretta di mano.
5. Compaiono i rubini guadagnati (§6) che volano nel contatore del portafoglio.

**Dettagli**

- Tocco su una parola: viene evidenziato il percorso sulla griglia di chi l'ha trovata, più definizione se disponibile.
- Filtri: tutte / in comune / solo mie / solo sue; ordinamento per punti o per lunghezza.
- A fine match (3 round) c'è un riepilogo per round con lo stesso stile e il totale.
- **Condividi**: genera un'immagine del resoconto (punteggi, avatar, parola migliore) da inviare via app di messaggistica.
- Le animazioni rispettano l'impostazione di sistema "riduci animazioni" (in quel caso si mostra subito lo stato finale).
- Dati necessari dal server: le parole di entrambi con punti e percorsi, già classificate in comune / solo A / solo B, e le parole mancate migliori.

---

## 4. Modalità di gioco e lingue

| Modalità | Descrizione | Rubini | Priorità |
|---|---|---|---|
| **Sfida un amico** | 1v1 asincrono di 3 round. Invito dalla lista amici, con link o con codice. | Sì | MVP |
| **Avversario casuale** | 1v1 asincrono con un giocatore di livello simile (rating Glicko-2). | Sì | MVP |
| **Sfida a rubini** | Solo con avversari casuali (mai con amici): entrambi mettono in palio rubini guadagnati giocando, chi vince prende il piatto. Vedi §6.3. | Sì | MVP |
| **Crazy** | Celle bonus, tessere d'oro (x2) e rosse (-1) che si accendono durante l'unione. Vedi §4.4. | Sì | v1.1 |
| **Contro il computer** | 1v1 immediato contro un bot, 4 livelli di difficoltà. Vedi §4.2. | Poche | MVP |
| **Sfida giornaliera** | Stesse tessere per tutti, un tentativo, classifica del giorno con premi ai primi 3. Vedi §4.3. | Sì | MVP |
| **Allenamento** | Round singolo, anche offline, senza classifica. | No | MVP |
| **Tornei** | Settimanali, a punti o a eliminazione. | Sì | v2 |
| **1v1 in tempo reale** | Entrambi giocano lo stesso round in contemporanea. | Sì | v2 |

### 4.1 Struttura del match asincrono (3 round)

Come Ruzzle, per ridurre l'attesa:

1. A gioca il round 1.
2. B gioca il round 1 e il round 2.
3. A gioca il round 2 e il round 3.
4. B gioca il round 3, il match si chiude.

Il risultato di un round viene rivelato a un giocatore solo dopo che lui stesso lo ha giocato.

**Vittoria**: ogni round lo vince chi fa più punti in quel round. Il match lo vince chi vince **più round** (2 su 3). Se i round vinti sono pari (per via di round pareggiati), decide la **somma dei punti**; se anche quella è pari, il match è pari.

Il resoconto mostra il punteggio come round vinti (es. **2-1**) con i punti di ogni round sotto.

**Scadenza**: ogni turno scade dopo **48 ore**, con promemoria push a 24 h e a 2 h. Se il turno scade, il giocatore inattivo perde il match.

Un giocatore può avere più match in corso in parallelo (limite iniziale **20**).

### 4.2 Contro il computer

Serve per imparare, per giocare subito senza aspettare nessuno e per riempire i tempi morti tra un turno e l'altro.

- Il match è identico a quello umano (3 round, stesso resoconto animato), ma il bot gioca subito e non si aspetta.
- Ogni bot è un **personaggio cartoon animato** con nome, aspetto, carattere e frasi proprie. Reagisce durante il resoconto: esulta, si dispera, commenta le parole più belle.
- Il giocatore sceglie l'avversario da una galleria di personaggi ordinati per difficoltà; i più forti si sbloccano battendo quelli precedenti.

| Personaggio | Difficoltà | Carattere e animazioni | Come gioca |
|---|---|---|---|
| **Pino il Pulcino** | ★ | Pulcino appena uscito dal guscio con il guscio ancora in testa; saltella, pigola quando trova una parola | Colonne quasi casuali; 5-8% delle parole possibili, solo corte e comuni |
| **Nonna Rina** | ★★ | Nonna con gli occhiali sul naso e la penna dei cruciverba; sferruzza mentre aspetta, "Brava, cara!" | Alterna vocali e consonanti; 10-14%, parole da cruciverba |
| **Dottor Quark** | ★★★ | Scienziato pazzo con i capelli elettrici e il camice bruciacchiato; le provette esplodono a ogni parola lunga | Valuta le colonne con un calcolo rapido; 15-20% |
| **Vera Scaccomatto** | ★★★★ | Campionessa di scacchi, sguardo glaciale, orologio da torneo accanto; muove le tessere come pedoni | Pensa una mossa avanti usando l'anteprima; 20-26% |
| **Capitan Lessico** | ★★★★★ | Pirata con il pappagallo che ripete le parole; cerca "tesori" (parole rare e lunghe) | Strategia forte, predilige lettere di valore alto; 26-32% |
| **Il Professore** | ★★★★★★ | Gufo accademico con toga e tocco; sfoglia un enorme vocabolario; boss finale | Strategia migliore; 32-38%, parole lunghe |

- I nomi e i personaggi sono una proposta: l'elenco sta in configurazione e se ne possono aggiungere di nuovi (anche stagionali, es. un pupazzo di neve a Natale).
- Per sembrare umano, il bot "trova" le parole con tempi realistici e preferisce le parole frequenti (serve un indice di frequenza nel dizionario).
- Le partite col computer si giocano sul server come le altre: il bot è un giocatore virtuale con la stessa API, così il motore di gioco è uno solo.
- Rubini ridotti (§6.2) e un tetto giornaliero, per evitare che si "coltivino" rubini battendo sempre il bot facile.
- Animazioni dei personaggi realizzate con **Rive** (animazioni vettoriali interattive con stati: attesa, pensa, esulta, perde), leggere e controllabili dal codice.

### 4.3 Sfida giornaliera

- Ogni giorno a mezzanotte (fuso Europe/Rome) il server genera un seme unico: **tutti ricevono le stesse 25 tessere nello stesso ordine**.
- Un solo tentativo al giorno, un solo round (costruzione + unione), online.
- **Classifica del giorno** in tempo reale: posizione, nickname, avatar, punteggio. Il giocatore vede sempre la propria posizione, anche se non è tra i primi.
- Viste della classifica: tutti, solo amici.
- **Premi a fine giornata**:

| Posizione | Rubini |
|---|---|
| 1° | 1.000 + cornice "Campione del giorno" (valida 24 h) |
| 2° | 600 |
| 3° | 400 |
| Primo 10% | 100 |
| Partecipazione | 30 |

- Spareggio: a parità di punti vince chi ha trovato la parola più lunga; poi chi ha finito prima.
- I premi vengono assegnati **dopo un controllo anti-cheat** sui primi posti (§5.2), con una notifica "Hai vinto la sfida di ieri!".
- Dopo aver giocato si può vedere la griglia del vincitore e il resoconto affiancato "tu contro il 1°".
- Serie consecutiva di giorni giocati (streak) con bonus crescente.
- Archivio: le sfide passate si possono rigiocare come allenamento, senza premi.

### 4.4 Modalità Crazy

Variante caotica e spettacolare del 1v1, con regole extra in entrambe le fasi. Si gioca contro avversari casuali, amici o computer, con la stessa struttura a 3 round.

**Fase di costruzione: celle bonus**

- Alcune celle della griglia sono **celle bonus**, visibili fin dall'inizio: DL (lettera x2), TL (lettera x3), DP (parola x2), TP (parola x3).
- Disposizione generata dal seme del round, quindi **uguale per entrambi i giocatori**. Indicativamente 2 DL, 1 TL, 1 DP, 1 TP.
- La strategia cambia: conviene far cadere le lettere di valore alto sulle celle TL e organizzare parole lunghe che passino da DP e TP. Con la gravità, raggiungere una cella in alto richiede di "riempire" prima la colonna sotto.

**Fase di unione: tessere che cambiano colore**

Durante i 90 secondi, in momenti casuali, alcune tessere si accendono per qualche secondo:

| Effetto | Aspetto | Regola | Durata |
|---|---|---|---|
| **Oro** | Tessera dorata che luccica, scintille | Il valore della lettera vale **x2** | 6-10 s |
| **Rossa** | Tessera rossa che pulsa, leggera crepa | La lettera vale **-1** (al posto del suo valore) | 6-10 s |

- Conta lo stato della tessera nel momento in cui la parola viene **inviata** (rilascio del dito).
- Gli effetti si sommano con le celle bonus: una tessera d'oro su una TL vale valore x2 x3.
- Una parola non scende mai sotto **1 punto**, così trovare una parola non è mai peggio che non trovarla.
- Ritmo indicativo: un evento ogni 8-12 secondi, al massimo 3 tessere accese contemporaneamente, più eventi negli ultimi 20 secondi per un finale caotico.
- **Equità**: il programma degli eventi (quali celle, quando, per quanto) è generato dal seme e dipende dalla **posizione sulla griglia**, quindi è identico per i due giocatori anche se le loro griglie hanno lettere diverse. Il server lo conosce e ricalcola i punti dai timestamp delle parole; il client riceve ogni evento solo quando scatta.
- Segnali: suono e vibrazione leggera all'accensione (§7.7), barra circolare sulla tessera che mostra il tempo rimasto.
- **Ordine di calcolo**: prima il valore di ogni lettera con oro/rossa e DL/TL, poi la somma moltiplicata per DP/TP, infine il bonus di lunghezza (non moltiplicato).
- Nel resoconto Crazy le parole mostrano i moltiplicatori presi. Esempio: PARETE vale normalmente 22 (12 di lettere + 10 di lunghezza); con la P d'oro e una cella DP vale (17 × 2) + 10 = **44**.
- Rubini come nel 1v1 normale. In futuro: sfida giornaliera Crazy nel fine settimana.

### 4.5 Lingue: italiano e inglese

L'app nasce **internazionale**: al lancio si gioca in **italiano** e in **inglese**, con una struttura pronta ad aggiungere altre lingue.

**Due impostazioni distinte**

| Impostazione | A cosa serve | Esempio |
|---|---|---|
| **Lingua dell'interfaccia** | Testi di menu, notifiche, negozio, tutorial | Segue la lingua del telefono, modificabile |
| **Lingua di gioco** | Dizionario, lettere delle tessere, avversari, classifiche | Scelta al primo avvio, modificabile dal profilo |

Un italiano che vive a Londra può avere l'interfaccia in inglese e giocare in italiano, o viceversa.

**Regola d'oro: gli sfidanti giocano sempre nella stessa lingua**

- **Avversario casuale e Sfida a rubini**: il matchmaking accoppia solo giocatori con la **stessa lingua di gioco**. Le code sono separate per lingua.
- **Sfida un amico**: chi crea la sfida sceglie la lingua (di default la sua lingua di gioco); l'amico vede la bandierina nell'invito e gioca in quella lingua. Il match ha una lingua fissa dall'inizio alla fine.
- **Contro il computer**: il bot gioca nella lingua scelta.
- **Sfida giornaliera**: una per lingua, con seme, classifica e premi separati.
- **Classifiche e rating**: separati per lingua (un campione in italiano non è per forza forte in inglese). Il profilo mostra le statistiche per lingua, con un totale.
- Chi gioca in entrambe le lingue ha un solo account, un solo portafoglio di rubini e una sola collezione di oggetti.

**Cosa cambia da una lingua all'altra**

| Elemento | Italiano | Inglese |
|---|---|---|
| Alfabeto delle tessere | 20 lettere + QU (senza J, K, Q, W, X, Y) | 25 lettere + QU (la Q compare solo come QU) |
| Vocali per sequenza | 12 su 25 | 10 su 25 (l'inglese ha meno vocali) |
| Pesi delle lettere | Tabella §3.3 | Frequenze dell'inglese (E, T, A, O, I, N, S, R, H… in testa) |
| Valori delle lettere | Stile Scarabeo italiano (§3.4) | Stile Scrabble inglese: A E I L N O R S T U = 1 · D G = 2 · B C M P = 3 · F H V W Y = 4 · K = 5 · J X = 8 · QU = 10 · Z = 10 |
| Dizionario | Lista italiana con forme flesse (§14) | Lista inglese con licenza libera, es. ENABLE (pubblico dominio) o SCOWL; **non** le liste ufficiali dei tornei di Scrabble, che richiedono licenza |
| Personaggi bot | Nomi e frasi in italiano | Nomi e frasi adattati (es. Nonna Rina → Granny Rose) |
| Parole volgari/offensive | Lista nera italiana | Lista nera inglese |

Tutti questi valori stanno nella configurazione per lingua (`game_config` con campo `lang`), così aggiungere una terza lingua (spagnolo, francese, tedesco) richiede dizionario, pesi, valori e traduzioni, ma nessun cambio al motore di gioco.

**Localizzazione dell'interfaccia**
- Tutti i testi in risorse Android (`strings.xml`) e file di traduzione per il server; nessun testo scritto nel codice.
- Il server restituisce **codici** (errori, notifiche, obiettivi) che il client traduce; le notifiche push vengono composte nella lingua dell'interfaccia dell'utente.
- Scheda del Play Store, screenshot, informativa privacy e termini in entrambe le lingue.
- Traduzioni fatte da madrelingua, non automatiche, almeno per i testi visibili nello store e nel tutorial.
- Date, numeri e orari formattati secondo la lingua (es. 1.000 / 1,000).
- Sfida giornaliera: in tutte le lingue si rinnova a mezzanotte UTC, così il giorno è lo stesso per tutti nel mondo (decisione da confermare: in alternativa mezzanotte di Roma per l'italiano e UTC per l'inglese).

---

## 5. Equità e anti-cheat

Con rubini, classifiche e premi in palio, il **server è l'unica fonte di verità**. Il rischio principale sono i **risolutori automatici** (programmi che trovano tutte le parole in una griglia in millisecondi).

### 5.1 Regole architetturali

- **Il seme non lascia mai il server.** Il client riceve solo la tessera corrente e la successiva, una alla volta.
- **Tessere rilasciate a richiesta**: la tessera `i+2` viene rivelata solo dopo che il server ha ricevuto la posa della tessera `i`. Così è impossibile conoscere la sequenza in anticipo, neanche nei match asincroni o nella sfida giornaliera, dove altri hanno già giocato.
- **Timer lato server**: il server registra l'ora di rivelazione di ogni tessera. Se la posa arriva oltre **3 s + tolleranza di rete (1,5 s)**, la mossa del client viene ignorata e si applica la posa automatica.
- **Round di unione**: il client invia ogni parola con il **percorso** (indici delle celle) e il timestamp relativo. Il server ricontrolla adiacenza, unicità delle celle, dizionario e durata del round. Il punteggio lo calcola il server.
- **Il round è online** in tutte le modalità che danno rubini o classifica (circa 3 minuti). Solo l'allenamento può essere offline.

### 5.2 Rilevamento dei bot

- Velocità: parole al secondo, intervallo minimo tra parole, distribuzione dei tempi.
- Copertura: percentuale delle parole possibili trovate. Un umano raramente supera il 30-40% in 90 s.
- Lunghezza: frequenza anomala di parole lunghe e rare.
- Integrità del dispositivo: **Play Integrity API** all'avvio dei round che danno rubini o classifica.
- Controllo rinforzato sui primi posti della sfida giornaliera prima di assegnare i premi.
- Azioni: segnalazione, revisione, esclusione dalle classifiche, ban. I match annullati restituiscono i rubini in palio al giocatore onesto.

---

## 6. Economia: i rubini

### 6.1 Principio

Una sola valuta virtuale: i **Rubini**, gemme rosse sfaccettate (icona e animazioni in §7.6).

- Si **guadagnano solo giocando**.
- Si **spendono solo per sbloccare oggetti estetici**: tessere, tavoli, scie, immagini profilo, cornici.
- **Non si comprano con denaro reale**, non si convertono, non si scambiano tra giocatori e non hanno valore fuori dall'app.

Così il gioco resta lontano dalle regole sul gioco d'azzardo. Le politiche di Google Play vietano di puntare denaro reale, o oggetti comprati con denaro, per vincere premi con valore monetario reale. Con rubini solo guadagnati e spesi solo in oggetti estetici questo problema non si pone.

> Se in futuro si volesse vendere qualcosa (es. pacchetti di rubini o skin a pagamento), la "Sfida a rubini" (§6.3) andrebbe ripensata con un parere legale **prima** del rilascio. Le opzioni di guadagno compatibili sono in §6.5.

### 6.2 Come si guadagnano

| Fonte | Rubini (valori iniziali da tarare) |
|---|---|
| Benvenuto | 300 |
| Vittoria 1v1 (amico o casuale) | 60 |
| Sconfitta 1v1 a match completato | 15 |
| Vittoria contro il computer | 10 / 20 / 35 / 50 secondo il livello, massimo 10 vittorie premiate al giorno |
| Sfida giornaliera | Partecipazione 30, primo 10% 100, podio 400 / 600 / 1.000 (§4.3) |
| Serie di giorni consecutivi | +10 rubini per ogni giorno di serie, fino a +100 |
| Bonus giornaliero di accesso | 50 |
| Obiettivi (es. "trova una parola da 8 lettere") | 50-300, una volta sola |
| Salita di livello giocatore | 100 |
| Bonus "parola perfetta" (la migliore della griglia) | 25 |

Regole anti-abuso:
- Nessun rubino per i match abbandonati o scaduti senza giocare.
- Tetto ai match premiati contro lo stesso amico al giorno (es. 5), per evitare che due amici si passino vittorie a vicenda.

### 6.3 Sfida a rubini

Modalità disponibile **dal lancio**, per chi vuole più adrenalina, con rubini **guadagnati giocando**.

- **Solo contro avversari casuali**, mai con amici o tramite codice/link: così nessuno può organizzare match finti per passare rubini a un altro account.

- Fasce fisse di posta: **50, 100, 250, 500** rubini. Ognuno deve avere il saldo sufficiente.
- All'avvio le poste di entrambi vengono **bloccate** (escrow).
- Il vincitore riceve il piatto meno il **10%** (i rubini escono dal sistema e frenano l'inflazione). Pareggio: tutto restituito.
- Matchmaking solo tra giocatori della stessa fascia e di livello simile.
- **Contro la collusione**: niente accoppiamenti ripetuti tra gli stessi due giocatori nelle 24 ore; esclusi accoppiamenti tra account con lo stesso dispositivo, la stessa rete o legati da amicizia; controllo dei flussi di rubini anomali verso un singolo account (es. sconfitte rapide in serie).
- Requisiti per entrare: account con almeno 7 giorni e 20 round giocati.
- Posta massima legata al livello del giocatore.
- I rubini non si possono mai comprare: se questo cambiasse, vedi la nota in §6.1.

### 6.4 Come si spendono

Negozio con gli oggetti di §7, prezzi in rubini:

| Rarità | Prezzo indicativo | Note |
|---|---|---|
| Comune | 500-1.500 | Sbloccabili in pochi giorni di gioco |
| Rara | 3.000-6.000 | Circa 1-2 settimane |
| Epica | 10.000-20.000 | Obiettivo a lungo termine |
| Leggendaria | Non in vendita | Solo come premio (podio, tornei, obiettivi difficili, stagioni) |

- Rotazione settimanale del negozio con oggetti in evidenza e sconti.
- Anteprima di ogni oggetto su una griglia di prova prima di comprarlo.
- Monitoraggio della massa di rubini in circolazione: se cresce troppo, si aggiungono oggetti costosi o si riducono i premi.

### 6.5 Pubblicità e Premium

**Pubblicità** (AdMob, con mediazione in seguito)

| Formato | Dove | Note |
|---|---|---|
| Interstitial | Dopo il resoconto di un round, al massimo 1 ogni 3 round | Mai durante costruzione o unione |
| Video con premio | Facoltativo: "Guarda un video per +50 rubini", "raddoppia i rubini della vittoria" | Massimo 5 al giorno |
| Banner | Solo in menu, negozio e classifiche | Mai nelle schermate di gioco |

**Configurazione remota** (tabella `ads_config`, modificabile dal pannello admin senza nuova release):

- interruttore generale pubblicità on/off;
- interruttore per ogni formato e per ogni posizione (placement);
- frequenza (ogni quanti round, minuti minimi tra due interstitial);
- tetto giornaliero dei video con premio e rubini assegnati;
- esclusioni: nuovi utenti nei primi N round o giorni, utenti Premium (sempre esclusi), minori (solo pubblicità non personalizzata);
- possibilità di override per paese e per versione dell'app.

Il client legge la configurazione all'avvio e la tiene in cache; se non la riceve, **non mostra pubblicità** (meglio perdere un'impressione che disturbare).

**Premium (abbonamento)** con Google Play Billing:

- mensile e annuale, con eventuale prova gratuita;
- **niente pubblicità** (interstitial e banner); i video con premio restano disponibili se l'utente li vuole;
- vantaggi estetici e di comodità: cornice e badge Premium, un oggetto esclusivo al mese, statistiche avanzate, più match in parallelo (es. 40 invece di 20), archivio completo delle sfide giornaliere;
- **nessun rubino incluso** e nessun vantaggio di gioco. Se l'abbonamento desse rubini, i rubini diventerebbero acquistabili e la Sfida a rubini tornerebbe a rischio (§6.1);
- stato dell'abbonamento verificato dal server (Google Play Developer API + Real-time Developer Notifications per rinnovi, cancellazioni e rimborsi).

---

## 7. Personalizzazione, grafica e audio

### 7.1 Oggetti personalizzabili

| Categoria | Esempi | Visibile agli altri |
|---|---|---|
| **Tessere** | Legno, marmo, neon, vetro, pixel art, carta, biscotto | Sì (resoconto, profilo) |
| **Tavolo/sfondo** | Feltro, lavagna, spiaggia, notte stellata | Sì (profilo) |
| **Scia del dito** | Colori, fuoco, stelle, inchiostro | Sì (replay) |
| **Animazione di caduta** | Rimbalzo, dissolvenza, piuma | No |
| **Effetto parola lunga** | Coriandoli, fuochi d'artificio per parole da 7+ lettere | No |
| **Immagine profilo** | Avatar illustrati sbloccabili (§7.4) | Sì |
| **Cornice profilo** | Stagionali, del podio giornaliero, di livello | Sì |
| **Titolo** | Es. "Re delle vocali", "Cacciatore di Z" (da obiettivi) | Sì |

**Le personalizzazioni sono solo estetiche**: nessun vantaggio di gioco (niente tempo extra né suggerimenti).

### 7.2 Modi di sblocco

- Acquisto con rubini nel negozio.
- Obiettivi (es. "vinci 50 match" sblocca la tessera "Oro").
- Livello giocatore (un oggetto ogni 5 livelli).
- Premi della sfida giornaliera e dei tornei (oggetti esclusivi, non acquistabili).
- Eventi stagionali (Natale, Halloween, estate) a tempo limitato.

### 7.3 Requisiti tecnici

- Ogni oggetto è un pacchetto scaricabile (sprite, palette, eventuali suoni) con `item_id` e versione.
- Il client scarica i pacchetti dal CDN su richiesta e li tiene in cache.
- Ogni skin delle tessere deve mantenere le lettere **leggibili** (contrasto WCAG AA tra lettera e tessera).
- Nel resoconto ognuno vede la griglia dell'altro **con le skin dell'altro**: è la vetrina che fa venire voglia di sbloccarle.

### 7.4 Immagini profilo

- All'inizio ci sono 6-8 avatar gratuiti.
- Gli altri si sbloccano con rubini, obiettivi, livello, podio giornaliero, eventi.
- Stile coerente (illustrazioni dell'app: animali, personaggi-lettera, oggetti), **nessuna foto caricata dagli utenti** nella v1. Così si evita la moderazione delle immagini e si tutelano i minori.
- Raccolta visibile nel profilo: "12 / 60 avatar sbloccati".

### 7.5 Profilo giocatore

Ogni giocatore ha un profilo pubblico, apribile toccando il suo nome ovunque (resoconto, classifica, lista amici).

**Intestazione**: immagine profilo con cornice, nickname, titolo, livello, bandierina della lingua, pulsanti "Sfida" e "Aggiungi amico".

**Statistiche**

| Statistica | Dettaglio |
|---|---|
| Match giocati / vinti / persi / pareggiati | Totale e ultimi 30 giorni |
| % di vittoria | Totale e contro amici |
| Record di punteggio in un round | Con data e griglia apribile |
| Record di punteggio in un match | |
| Parola più lunga | Con punteggio e griglia |
| Parola con più punti | |
| Media parole per round, media punti per round | |
| Sfide giornaliere giocate, miglior posizione, podi | |
| Serie di giorni consecutivi attuale e massima | |
| Rating e fascia (es. Bronzo, Argento, Oro, Diamante) | |
| Lettera "preferita" (più usata nelle parole) | Curiosità |

**Altre sezioni**
- Vetrina: le personalizzazioni equipaggiate e la raccolta di avatar e tessere.
- Obiettivi e medaglie sbloccate.
- **Testa a testa**: quando apri il profilo di un amico vedi il vostro bilancio (es. "Tu 14 vinte, Giulia 11 vinte"), ultimo risultato e pulsante rivincita.
- Ultimi 10 match con esito.

**Privacy**: il profilo mostra solo nickname e dati di gioco. Opzione per nascondere il profilo a chi non è amico.

### 7.6 Direzione artistica

- **Stile**: cartoon morbido e colorato, con forme arrotondate e un po' di materia (legno, carta, feltro), come un gioco da tavolo illustrato. Tutto animato: nulla appare o scompare di colpo.
- **Tessere**: grandi, con lettera ben leggibile e valore in piccolo in basso a destra; leggero rimbalzo quando cadono, polvere quando toccano il fondo.
- **Logo e icona**: vedi §2; l'icona segue le regole delle icone adattive Android (contenuto nella zona sicura centrale, versione monocromatica per le icone a tema).
- **Rubini**: gemma rossa sfaccettata con riflesso che scorre; quando si guadagnano volano dal resoconto al contatore con una scia luccicante e un "tin" per ogni gemma.
- **Personaggi**: bot e avatar disegnati nello stesso stile, animati con Rive.
- **Microinterazioni**: tessere che si illuminano sotto il dito, scia del percorso, parola che "esplode" in punti, schermo che vibra appena per le parole lunghe.
- **Tema scuro e chiaro**, entrambi curati.
- **Font**: un font tondo e grassoccio per le lettere delle tessere e i titoli, un sans-serif leggibile per i testi.
- **Prestazioni**: animazioni a 60 fps su telefoni di fascia media; effetti pesanti (particelle) ridotti automaticamente sui dispositivi lenti.
- Serve un **illustratore/animatore** per personaggi, tessere e oggetti del negozio, e una piccola guida di stile per mantenere tutto coerente.

### 7.7 Audio

**Musica** (loop brevi, che non stancano):

| Schermata | Atmosfera |
|---|---|
| Menu e negozio | Allegra e rilassata, strumenti acustici (ukulele, glockenspiel) |
| Costruzione | Ritmata, con un tic-tac discreto che segue il timer delle tessere |
| Unione | Energica, accelera negli ultimi 10 secondi |
| Modalità Crazy | Versione più veloce e "pazza" della musica di unione |
| Resoconto | Jingle di vittoria, jingle di sconfitta, jingle di pareggio |
| Sfida giornaliera | Variante speciale del tema di unione |

**Effetti sonori**

| Evento | Suono |
|---|---|
| Tessera che cade | "Toc" di legno, più grave più in basso cade |
| Ultimo secondo del timer tessera | Tic più acuto |
| Posa automatica | Piccolo "boing" |
| Conto alla rovescia | 3 bip e un "via" |
| Lettera aggiunta al percorso | Nota musicale che sale di tono a ogni lettera |
| Parola valida | Campanellino; più ricco e lungo per le parole lunghe |
| Parola già trovata | Suono neutro, smorzato |
| Parola non valida | Ronzio morbido, mai fastidioso |
| Tessera d'oro / rossa (Crazy) | Scintillio / brontolio |
| Ultimi 10 secondi | Battito che accelera |
| Fine round | Gong o fischietto |
| Rubini guadagnati | Cascata di "tin" |
| Sblocco oggetto | Fanfara breve |

**Requisiti**
- Volumi separati per musica ed effetti, più interruttore vibrazione, nelle impostazioni.
- Rispetto del focus audio di Android (si abbassa se arriva una notifica o parte un'altra app) e pausa quando l'app va in background.
- Se il telefono è in modalità silenziosa, la musica parte spenta.
- Formato OGG; effetti con **SoundPool** (latenza minima), musica con **Media3/ExoPlayer**.
- Musiche ed effetti **originali su commissione** oppure da librerie con licenza commerciale scritta. Conservare le licenze.


---

## 8. Requisiti funzionali

Priorità MoSCoW: **M** = must (MVP), **S** = should, **C** = could, **W** = won't (per ora).

### 8.1 Account e profilo

| ID | Requisito | Priorità |
|---|---|---|
| ACC-01 | Accesso con Google (Credential Manager) | M |
| ACC-02 | Account ospite convertibile in account Google | S |
| ACC-03 | Nickname univoco, immagine profilo, cornice, titolo | M |
| ACC-04 | Profilo pubblico con statistiche (§7.5) | M |
| ACC-05 | Bilancio testa a testa con gli amici | S |
| ACC-06 | Obiettivi e medaglie | S |
| ACC-07 | Livello giocatore con esperienza | S |
| ACC-08 | Eliminazione account e dati dall'app (obbligatoria per Google Play) | M |
| ACC-09 | Dichiarazione dell'età; "Sfida a rubini" disabilitata per i minori (scelta prudente) | M |
| ACC-10 | Lingua dell'interfaccia e lingua di gioco separate, modificabili (§4.5) | M |

### 8.2 Gioco

| ID | Requisito | Priorità |
|---|---|---|
| GAM-01 | Fase di costruzione 5x5 a gravità, tessera corrente e successiva | M |
| GAM-02 | Timer di 3 s per tessera con posa automatica, applicato dal server | M |
| GAM-03 | Avvio automatico del round di unione dopo il conto alla rovescia | M |
| GAM-04 | Unione a trascinamento in 8 direzioni, feedback visivo e aptico | M |
| GAM-05 | Validazione parola immediata sul client e definitiva sul server | M |
| GAM-06 | Schermata di fine round con parole mancate | M |
| GAM-07 | Resoconto animato affiancato: comuni, solo mie, solo sue, vincitore (§3.6) | M |
| GAM-08 | Condivisione del resoconto come immagine | S |
| GAM-09 | Definizione della parola al tocco (fonte con licenza adeguata) | C |
| GAM-10 | Modalità Crazy: celle bonus, tessere d'oro (x2) e rosse (-1) con programma dal seme (§4.4) | S |
| GAM-11 | Musica per schermata ed effetti sonori (§7.7), volumi separati, vibrazione | M |
| GAM-12 | Animazioni e microinterazioni secondo la direzione artistica (§7.6) | M |

### 8.3 Modalità e social

| ID | Requisito | Priorità |
|---|---|---|
| MUL-01 | Sfida un amico (lista amici, link, codice) | M |
| MUL-02 | Avversario casuale con matchmaking per rating | M |
| MUL-03 | Match di 3 round con turni alternati e scadenza di 48 h | M |
| MUL-04 | Lista dei match: "tocca a te", "in attesa", conclusi | M |
| MUL-05 | Notifiche push: invito, tocca a te, turno in scadenza, risultato, premio giornaliero | M |
| MUL-06 | Contro il computer: 6 personaggi animati di difficoltà crescente (§4.2) | M |
| MUL-07 | Sfida giornaliera con classifica e premi ai primi 3 (§4.3) | M |
| MUL-08 | Classifica giornaliera tra amici | S |
| MUL-09 | Lista amici, richieste, rivincita con un tocco | M |
| MUL-10 | Sfida a rubini solo con avversari casuali, con controlli anti-collusione (§6.3) | M |
| MUL-11 | Blocco e segnalazione di un giocatore | M |
| MUL-12 | Messaggi predefiniti nel match ("Bella partita!", "Rivincita?") | C |
| MUL-13 | Matchmaking, Sfida a rubini, sfida giornaliera, classifiche e rating separati per lingua di gioco | M |
| MUL-14 | Lingua fissa per ogni match, scelta da chi crea la sfida tra amici | M |

### 8.4 Economia e personalizzazione

| ID | Requisito | Priorità |
|---|---|---|
| ECO-01 | Portafoglio rubini lato server con registro dei movimenti a sola aggiunta | M |
| ECO-02 | Assegnazione automatica dei rubini secondo §6.2, con tetti anti-abuso | M |
| ECO-03 | Negozio con anteprima, rotazione settimanale | M |
| ECO-04 | Inventario ed equipaggiamento (tessere, tavolo, scia, avatar, cornice, titolo) | M |
| ECO-05 | Sblocchi da obiettivi, livello, eventi | S |
| ECO-06 | Bonus giornaliero e serie | S |
| ECO-07 | Escrow e pagamento per la Sfida a rubini | M |
| ECO-08 | Pubblicità AdMob con configurazione remota per formato, posizione, frequenza e paese (§6.5) | M |
| ECO-09 | Abbonamento Premium con Play Billing, verifica lato server, niente pubblicità | M |

### 8.5 Classifiche

| ID | Requisito | Priorità |
|---|---|---|
| LDB-01 | Classifica della sfida giornaliera (tutti e amici), aggiornata in tempo reale | M |
| LDB-02 | Assegnazione automatica dei premi ai primi 3 dopo il controllo anti-cheat | M |
| LDB-03 | Classifica per rating globale e tra amici | S |
| LDB-04 | Classifica settimanale (somma delle sfide giornaliere) | C |

---

## 9. Requisiti non funzionali

| Area | Requisito |
|---|---|
| Piattaforma | Android 8.0+ (API 26), target all'ultima API richiesta da Google Play |
| Prestazioni client | 60 fps durante il trascinamento; risposta al tocco < 50 ms; avvio a freddo < 2 s su fascia media |
| Rete | Latenza API p95 < 200 ms in Europa; il round regge micro-disconnessioni (rinvio automatico) |
| Dimensione app | < 50 MB al download, dizionario compresso incluso; musiche e personaggi extra scaricati dopo l'installazione |
| Disponibilità backend | 99,5% nel primo anno (realistico con una sola VPS e backup ben fatti) |
| Scalabilità | Obiettivo iniziale 10.000 utenti attivi al giorno, architettura pronta a 100.000 |
| Accessibilità | Testi ridimensionabili, contrasto AA, modalità daltonici per i colori di feedback, alternativa al trascinamento (tocco lettera per lettera + conferma) |
| Localizzazione | Italiano e inglese dal lancio, sia interfaccia sia gioco (§4.5); struttura pronta per altre lingue |
| Sicurezza | TLS ovunque, token a breve scadenza, rate limiting, Play Integrity per i round che danno rubini o classifica |
| Osservabilità | Log strutturati, metriche, tracciamento, avvisi |

---

## 10. Architettura

### 10.1 Scelte consigliate

**Client Android**

| Ambito | Scelta |
|---|---|
| Linguaggio | Kotlin |
| UI | Jetpack Compose; griglia e scia disegnate con `Canvas` |
| Architettura | MVVM + Unidirectional Data Flow, moduli per feature |
| DI | Hilt |
| Rete | Retrofit + OkHttp (oppure Ktor client), kotlinx.serialization |
| Persistenza locale | Room (cache match e dizionario indicizzato), DataStore (preferenze) |
| Concorrenza | Coroutines + Flow |
| Push | Firebase Cloud Messaging |
| Acquisti | Google Play Billing Library (abbonamento Premium) |
| Integrità | Play Integrity API |
| Pubblicità | Google Mobile Ads SDK (AdMob) + UMP per il consenso GDPR |
| Audio | SoundPool (effetti), Media3/ExoPlayer (musica) |
| Animazioni | Compose Animation (resoconto, tessere), Rive per i personaggi, Lottie per gli effetti di vittoria |
| Crash e analytics | Firebase Crashlytics + Analytics (o alternativa europea) |

Perché nativo e non Flutter/Unity: il gioco è 2D, le animazioni sono semplici, e Compose dà il massimo controllo sul tocco e sulle prestazioni senza motori pesanti. Se in futuro serve iOS, la logica di gioco condivisa può migrare in **Kotlin Multiplatform**.

**Backend: Go, scelta giusta**

Go va benissimo per questo progetto: binario unico, ottima concorrenza, poca memoria, facile da distribuire. Il risolutore di griglie (DFS su trie) è veloce in Go.

| Ambito | Scelta |
|---|---|
| Linguaggio | Go 1.2x |
| API | REST JSON con router `chi` (o Connect-RPC se si preferisce un contratto tipizzato con protobuf) |
| Round in corso | Endpoint REST con stato del round in Redis; WebSocket solo per il futuro 1v1 in tempo reale |
| Database | PostgreSQL (accesso con `sqlc` + `pgx`), migrazioni con `goose` o `atlas` |
| Cache e stato effimero | Redis: round attivi, code di matchmaking, rate limiting, lock |
| Job in background | Code in Postgres (`river`) o Redis (`asynq`): scadenze turni, notifiche, missioni |
| Push | FCM HTTP v1 |
| Classifiche | Redis sorted set per la classifica del giorno; snapshot finale salvato in PostgreSQL |
| Pagamenti | Abbonamento Premium (§6.5): Google Play Developer API per verificarlo e Real-time Developer Notifications per rinnovi e cancellazioni |
| Autenticazione | Verifica del token Google, poi JWT proprio (accesso 15 min + refresh) |
| Asset | Object storage + CDN per le skin |
| Osservabilità | OpenTelemetry, Prometheus/Grafana, Sentry |
| Deploy | Docker Compose sulla VPS (vedi §10.5) |

**Alternativa più semplice da valutare**: solo Firebase (Firestore + Cloud Functions). Più rapido da avviare, ma rende difficile un server autorevole con rivelazione delle tessere e validazione anti-cheat in tempo reale. Con rubini e classifiche con premi in palio, **consiglio il backend Go**.

### 10.2 Diagramma dei componenti

```mermaid
flowchart LR
  subgraph Client Android
    UI[Compose UI] --> VM[ViewModel]
    VM --> Repo[Repository]
    Repo --> Room[(Room cache)]
    Repo --> API[Client HTTP]
    Dict[Dizionario locale] --> VM
  end
  API -->|HTTPS JSON| GW[API Go]
  GW --> Auth[Auth]
  GW --> Game[Motore di gioco]
  GW --> Match[Match e matchmaking]
  GW --> Wallet[Portafoglio]
  GW --> Shop[Negozio]
  GW --> Daily[Sfida giornaliera e classifiche]
  GW --> Prof[Profili e statistiche]
  GW --> Bot[Giocatore computer]
  Daily --> Redis
  Prof --> PG
  Bot --> Game
  Game --> Redis[(Redis)]
  Match --> Redis
  Game --> PG[(PostgreSQL)]
  Match --> PG
  Wallet --> PG
  Shop --> PG
  Jobs[Worker job] --> PG
  Jobs --> FCM[Firebase Cloud Messaging]
  CDN[(CDN skin)] --> UI
```

### 10.3 Moduli del backend

| Modulo | Responsabilità |
|---|---|
| `auth` | Accesso Google, JWT, sessioni, eliminazione account |
| `game` | Generazione sequenze dal seme, rivelazione tessere, timer, validazione parole, punteggio, risolutore |
| `match` | Ciclo di vita del match, turni, scadenze, matchmaking, Glicko-2 |
| `wallet` | Saldo rubini, premi, escrow della Sfida a rubini, registro dei movimenti (idempotente) |
| `shop` | Catalogo, rotazione, inventario, sblocchi, equipaggiamento |
| `bot` | Giocatore computer: strategie di costruzione e unione per livello, tempi realistici |
| `daily` | Seme del giorno, classifica (Redis sorted set), chiusura giornata, premi, serie |
| `profile` | Statistiche aggregate, record, testa a testa, obiettivi, livello |
| `social` | Amici, inviti, blocchi, segnalazioni |
| `notify` | Push FCM, preferenze di notifica |
| `antiCheat` | Calcolo delle metriche sospette, coda di revisione |
| `admin` | Pannello interno: config di gioco, utenti, segnalazioni, rimborsi |

### 10.4 Organizzazione del codice

```
backend/
  cmd/api/            main del server HTTP
  cmd/worker/         main dei job in background
  internal/auth/
  internal/game/      engine puro, senza I/O, testato a fondo
  internal/match/
  internal/wallet/
  internal/shop/
  internal/bot/
  internal/daily/
  internal/profile/
  internal/social/
  internal/notify/
  internal/anticheat/
  internal/platform/  db, redis, config, logging
  migrations/
  dict/               dizionario e build del trie

android/
  app/
  core/ui  core/network  core/data  core/dictionary
  feature/game  feature/recap  feature/matches  feature/daily  feature/shop  feature/profile  feature/friends  feature/auth
```

Il **motore di gioco** (`internal/game`) è una libreria pura: dato seme, pose e parole restituisce griglia e punteggio. È la parte da coprire con più test, inclusi test di proprietà (fuzzing) e test di regressione sui semi.

### 10.5 Deploy sulla VPS

**Risorse disponibili**: 3 vCPU AMD Ryzen 9 3900 a 3,1 GHz (60% fair share, quindi circa 1,8 core garantiti), 6 GB RAM DDR4, 120 GB NVMe in RAID.

**Basta per partire?** Sì. Il gioco è asincrono e le richieste sono leggere: con 10.000 utenti attivi al giorno si stimano circa 50 richieste al secondo di media e 250-300 nei picchi (sera, mezzanotte con la nuova sfida giornaliera). Un backend Go regge questi numeri con pochi core. Il risolutore di una griglia 5x5 richiede pochi millisecondi. Il limite arriverà prima dalla RAM per PostgreSQL che dalla CPU: oltre circa 30-50.000 utenti attivi al giorno conviene spostare il database su una macchina dedicata.

**Tutto in Docker Compose**

| Servizio | Ruolo | Limite memoria indicativo |
|---|---|---|
| `caddy` | Reverse proxy, HTTPS automatico (Let's Encrypt), compressione | 128 MB |
| `api` | Server Go (2 repliche dietro Caddy per i rilasci senza interruzioni) | 2 × 256 MB |
| `worker` | Job Go: scadenze turni, notifiche, bot, chiusura sfida giornaliera, premi | 256 MB |
| `postgres` | PostgreSQL 17, `shared_buffers` 1,5 GB, `effective_cache_size` 3 GB | 2,5 GB |
| `redis` | Round attivi, classifiche, code, rate limit; `maxmemory` 384 MB con persistenza AOF | 512 MB |
| `monitoring` | Netdata o Prometheus + Grafana leggero, più Uptime Kuma per gli allarmi | 512 MB |
| Margine | Sistema operativo, cache del disco, picchi | ~1,5 GB |

**Asset fuori dalla VPS**: skin, avatar, musiche e dizionario vanno su un object storage con **CDN** davanti (es. Cloudflare R2 o Bunny). Così la VPS non spreca banda e l'app scarica i file da un server vicino.

**Backup (indispensabile con un solo server)**
- Backup continuo di PostgreSQL con WAL archiving (pgBackRest o WAL-G) verso uno storage esterno, più un dump notturno completo.
- Conservazione 30 giorni; **prova di ripristino una volta al mese** su un'altra macchina.
- Snapshot della VPS settimanale, se il provider lo offre.

**Sicurezza del server**
- Accesso SSH solo con chiave, utente non root, porta SSH limitata; firewall con solo 80/443 aperte.
- fail2ban, aggiornamenti di sicurezza automatici.
- PostgreSQL e Redis raggiungibili solo dalla rete interna di Docker.
- Segreti in file `.env` con permessi ristretti (o `sops` per tenerli cifrati nel repository).

**Rilascio**
- GitHub Actions: test, build delle immagini Docker, push su GitHub Container Registry, deploy via SSH con `docker compose pull && up -d`.
- Migrazioni del database eseguite come passo separato prima dell'avvio della nuova versione.
- Ambiente di **staging** su una piccola VPS separata (o sulla stessa con un progetto Compose a parte e limiti bassi, solo all'inizio).

**Da tenere d'occhio**: con il 60% di fair share la CPU può essere rallentata quando altri clienti del provider la usano. Va monitorato il tempo di "steal" della CPU; se resta alto nei picchi, conviene un piano con core dedicati.

---

## 11. Modello dati

Schema PostgreSQL essenziale (campi principali).

```sql
users(id uuid pk, google_sub text unique, nickname text unique, avatar_id text,
      birth_year int, ui_lang text, game_lang text, created_at, deleted_at)

ratings(user_id fk, lang text, rating float, rating_dev float, pk(user_id, lang))

users_extra: is_bot bool, bot_level int null, level int, xp int, title_id text, profile_private bool

wallets(user_id pk fk, coins bigint check (coins >= 0), updated_at)

wallet_tx(id bigserial pk, user_id fk, currency text, amount bigint, reason text,
          ref_type text, ref_id uuid, idempotency_key text unique, created_at)

matches(id uuid pk, lang text, mode text,                    -- friend, random, bot, coins
        player_a fk, player_b fk null, status text,  -- pending, active, finished, expired, void
        stake int default 0, winner fk null, created_at, finished_at)

rounds(id uuid pk, match_id fk, round_no int, seed bytea, config_version int)

round_plays(id uuid pk, round_id fk, user_id fk, status text,   -- building, linking, done
            grid char(25), placements jsonb, words jsonb, score int,
            started_at, finished_at, suspicion float)

turns(match_id fk, user_id fk, due_at, notified_at)

items(id text pk, category text,                -- tile, table, trail, drop, effect, avatar, frame, title
      rarity text, price_coins int null, unlock_rule jsonb null, asset_url text, version int)
inventory(user_id fk, item_id fk, source text, acquired_at, pk(user_id, item_id))
equipped(user_id pk, tile, table_bg, trail, drop_anim, word_fx, avatar, frame, title)
shop_rotation(week date, item_id fk, discount_pct int)

daily_challenges(day date, lang text, seed bytea, config_version int, closed_at, prizes_paid_at, pk(day, lang))
daily_entries(day, lang, user_id fk, play_id fk, score int, longest_word int,
              finished_at, rank int null, prize int null, flagged bool, pk(day, lang, user_id))
streaks(user_id pk, current int, best int, last_day date)

user_stats(user_id, lang,   -- pk(user_id, lang); il totale si calcola sommando
           matches int, wins int, losses int, draws int,
           best_round_score int, best_round_play fk, best_match_score int,
           longest_word text, best_word text, best_word_points int,
           words_total bigint, rounds_total int, points_total bigint,
           daily_played int, daily_best_rank int, daily_podiums int)
head_to_head(user_a, user_b, wins_a, wins_b, draws, last_match fk, pk(user_a, user_b))
achievements(id text pk, rule jsonb, reward_item fk null, reward_coins int)
user_achievements(user_id, achievement_id, unlocked_at)

friends(user_id, friend_id, status, created_at)
reports(id, reporter_id, reported_id, match_id, reason, created_at, resolved_at)
game_config(version int, lang text, json jsonb, active bool, pk(version, lang))   -- timer, pesi lettere, rubini, parametri Crazy
ads_config(id serial pk, country text null, min_app_version int null, json jsonb, active bool)
subscriptions(user_id fk, product_id text, purchase_token text unique, state text,
              expires_at, auto_renew bool, updated_at)
bots(id text pk, user_id fk, name text, level int, rive_asset text, phrases jsonb, params jsonb)
crazy_events(round_id fk, cell int, kind text, start_ms int, end_ms int)   -- derivabili dal seme, salvati per audit
```

Regole:
- Ogni movimento di rubini passa da `wallet_tx` in una transazione insieme all'aggiornamento di `wallets`. Mai aggiornare un saldo senza registrare il movimento.
- Premi e pagamenti usano chiavi di idempotenza (es. `daily:2027-01-15:user`), così un job ripetuto non paga due volte.
- `user_stats` e `head_to_head` si aggiornano nella stessa transazione che chiude il match.
- I bot sono utenti con `is_bot = true`, esclusi da classifiche e statistiche globali.
- Il `seed` non viene mai restituito dalle API.

---

## 12. API

REST JSON, prefisso `/v1`, autenticazione `Authorization: Bearer <jwt>`.

### Autenticazione e profilo
| Metodo | Percorso | Descrizione |
|---|---|---|
| POST | `/auth/google` | Scambia il token Google con JWT |
| POST | `/auth/refresh` | Rinnova il token |
| GET | `/me` | Profilo, saldi, skin equipaggiate |
| PATCH | `/me` | Nickname, avatar, lingua interfaccia, lingua di gioco |
| DELETE | `/me` | Elimina account |

### Match
| Metodo | Percorso | Descrizione |
|---|---|---|
| POST | `/matches` | Crea sfida `{lang: it\|en, mode: friend\|random\|bot\|rubies, variant: classic\|crazy, opponent?, bot_id?, stake?}` (`rubies` rifiuta `opponent`) |
| POST | `/matches/{id}/accept` | Accetta (nella Sfida a rubini blocca la posta) |
| POST | `/matches/{id}/decline` | Rifiuta |
| GET | `/matches?status=` | Lista match |
| GET | `/matches/{id}` | Dettaglio con round e risultati visibili |
| GET | `/matches/{id}/recap?round=n` | Dati del resoconto: parole comuni / solo A / solo B con punti e percorsi, griglie, skin di entrambi, parole mancate migliori |

### Round (giocato online)
| Metodo | Percorso | Descrizione |
|---|---|---|
| POST | `/matches/{id}/rounds/{n}/start` | Avvia la costruzione, risponde con tessere `i=0` e `i=1` e `revealed_at` |
| POST | `/plays/{playId}/place` | `{index, column}` → posa confermata (o automatica) + tessera successiva |
| POST | `/plays/{playId}/words` | Lotto di parole `{word, path[], t_ms}` → esito per ciascuna |
| POST | `/plays/{playId}/finish` | Chiude il round, risponde con punteggio ufficiale e parole mancate |

### Sfida giornaliera
| Metodo | Percorso | Descrizione |
|---|---|---|
| GET | `/daily?lang=` | Stato di oggi nella lingua indicata: già giocata?, posizione, premi in palio, serie |
| POST | `/daily/start` | Avvia il round del giorno (poi stessi endpoint `/plays/...`) |
| GET | `/daily/{day}/leaderboard?lang=&scope=all\|friends&cursor=` | Classifica paginata + la mia riga |
| GET | `/daily/{day}/recap/vs-top` | Resoconto "tu contro il 1°" |

### Profili
| Metodo | Percorso | Descrizione |
|---|---|---|
| GET | `/users/{id}/profile` | Profilo pubblico, statistiche, vetrina, obiettivi |
| GET | `/users/{id}/head-to-head` | Bilancio con me |
| GET | `/users/{id}/matches?limit=10` | Ultimi match |

### Negozio e portafoglio
| Metodo | Percorso | Descrizione |
|---|---|---|
| GET | `/shop/catalog` | Oggetti, prezzi, rotazione della settimana |
| POST | `/shop/buy` | Sblocco con rubini `{item_id}` |
| GET | `/me/inventory` | Oggetti posseduti |
| POST | `/me/equip` | Equipaggia `{slot, item_id}` |
| GET | `/config/ads` | Configurazione pubblicità per paese/versione |
| POST | `/subscriptions/verify` | Verifica l'abbonamento Premium |
| POST | `/rewards/login` | Riscatta il bonus giornaliero |
| GET | `/me/wallet/history` | Movimenti di rubini |

### Social
`GET/POST/DELETE /friends`, `POST /blocks`, `POST /reports`.

Errori: formato unico `{code, message}`; codici stabili (`COINS_INSUFFICIENT`, `DAILY_ALREADY_PLAYED`, `TURN_EXPIRED`, `PLACEMENT_LATE`, `WORD_INVALID_PATH`…).

---

## 13. Flussi principali

### 13.1 Costruzione con tessere rivelate dal server

```mermaid
sequenceDiagram
  participant C as Client
  participant S as Server Go
  participant R as Redis
  C->>S: start round
  S->>R: salva stato (seme, i=0, revealed_at)
  S-->>C: tessera 0, anteprima 1
  loop 25 volte
    C->>S: place(i, colonna)
    S->>S: controlla tempo (≤ 3 s + tolleranza)
    alt in tempo
      S->>R: posa nella colonna scelta
    else in ritardo
      S->>R: posa automatica (casuale dal seme)
    end
    S-->>C: conferma + tessera i+2
  end
  S-->>C: griglia completa, conto alla rovescia, inizio unione
```

Nota: il client avvia anche un suo timer locale e, se scade, invia la posa automatica da solo, così la UI resta fluida. Il server resta l'arbitro finale.

### 13.2 Unione e chiusura

1. Il client valida subito la parola con il dizionario locale (feedback istantaneo).
2. Invia le parole in piccoli lotti ogni 2-3 secondi e alla fine.
3. Il server ricontrolla tutto, calcola il punteggio ufficiale e lo salva.
4. Se il round chiude il turno, il server aggiorna il match e manda la notifica all'avversario.
5. A fine match: vedi §13.3.

### 13.3 Fine match e premi

1. L'ultimo round chiude il match: in una sola transazione il server fissa il vincitore, accredita i rubini (§6.2), aggiorna `user_stats`, `head_to_head`, rating e obiettivi.
2. Per la Sfida a rubini: le poste bloccate all'avvio vanno al vincitore meno il 10%.
3. Notifica push a entrambi; all'apertura parte il resoconto animato (§3.6) e i rubini volano nel portafoglio.

### 13.4 Chiusura della sfida giornaliera

1. A mezzanotte (Europe/Rome) un job chiude la classifica del giorno e apre quella nuova con un nuovo seme.
2. Il job ricalcola i primi 50 posti con il controllo anti-cheat; i sospetti vengono esclusi e la classifica scala.
3. Assegna i premi (podio, primo 10%, partecipazione) con chiavi di idempotenza e salva lo snapshot della classifica.
4. Invia le notifiche ai premiati: "Sei arrivato 2° nella sfida di ieri: +600 rubini".

### 13.5 Match contro il computer

1. Il client crea il match con `mode: bot` e il livello.
2. Il server associa il bot e fa giocare subito i suoi round in background con la strategia del livello.
3. Il giocatore gioca senza attese: a ogni round vede subito il resoconto contro il bot.

---

## 14. Dizionario

### 14.1 Cosa vuol dire "fonte e licenza"

Il gioco ha bisogno di un elenco di tutte le parole italiane valide (con plurali, femminili e coniugazioni dei verbi). Nessuno lo scrive da zero: si parte da un elenco già fatto da qualcun altro, la **fonte**. Chi lo ha creato decide a quali condizioni si può riusare, cioè la **licenza**. Siccome l'app guadagna con pubblicità e abbonamento, la licenza deve permettere l'**uso commerciale**.

| Tipo di licenza | Cosa comporta per noi |
|---|---|
| MIT, BSD, CC0 | Uso libero anche commerciale; basta citare l'autore nei crediti. **Ideale.** |
| CC BY | Uso commerciale consentito citando l'autore. |
| CC BY-SA | Uso commerciale consentito, ma il dizionario derivato (la nostra versione pulita) va ridistribuito con la stessa licenza. Accettabile: l'app resta nostra, solo l'elenco di parole diventa pubblico. |
| GPL / LGPL | Pensate per il software; incluse nell'app possono imporre obblighi sul codice. Da evitare o da far valutare. |
| Nessuna licenza indicata | Non si può usare: di default è tutto riservato. |
| Dizionario editoriale (Zingarelli, Treccani, ecc.) | Serve un contratto a pagamento con l'editore. |

### 14.2 Scelta consigliata

1. Base: elenchi italiani con licenza **MIT** (il prototipo usa già, per esempio, la raccolta "paroleitaliane" di Francesco Napoletano, licenza MIT) eventualmente uniti a liste con licenza CC BY/CC BY-SA, tenendo traccia della provenienza di ogni parola.
2. **Pulizia**: togliere nomi propri, sigle, parole straniere non adattate, errori e parole inventate; lista nera per volgarità e insulti.
3. **Indice di frequenza** per ogni parola (serve ai bot per giocare in modo realistico e per le parole "rare" che valgono un bonus estetico).
4. **Revisione manuale** delle parole che compaiono più spesso nelle partite (le prime 20.000 coprono quasi tutte le partite reali).
5. Pagina "Crediti e licenze" nell'app con le fonti usate.

### 14.3 Requisiti tecnici

- **Lunghezza**: da 3 a 25 lettere (in pratica fino a 10-12).
- **Formato**: trie/DAWG compresso; stesso file sul server e nel client, con versione. Il client lo aggiorna in background dal CDN.
- **Segnalazioni**: pulsante "questa parola dovrebbe valere" / "questa non è una parola" per migliorare il dizionario nel tempo; revisione dal pannello admin.
- Il prototipo usa liste open source unite: circa 220.000 parole, buona copertura ma con qualche intruso. Non è pronto per la produzione.

---

## 15. Privacy, sicurezza e conformità

- **GDPR**: informativa privacy, base giuridica per ogni trattamento, consenso per analytics e pubblicità personalizzata (CMP certificata se si usa AdMob), registro dei trattamenti, server in UE.
- **Google Play**: sezione "Sicurezza dei dati" compilata; eliminazione account dall'app e via web; politica sui giochi con soldi veri (vedi §6.1).
- **Classifica con premi**: pubblicare il regolamento della sfida giornaliera nell'app (criteri, spareggi, esclusioni). I premi sono solo rubini virtuali senza valore reale.
- **Minori**: dichiarazione dell'età; sotto i 18 anni niente Sfida a rubini e niente pubblicità personalizzata. Valutare la classificazione IARC in modo coerente.
- **Sicurezza**: segreti in un vault, nessuna logica di punteggio affidata al client, rate limit per utente e IP, protezione dagli attacchi di replay sulle mosse (numero di sequenza per posa), backup giornalieri del database con test di ripristino.
- **Termini di servizio**: valute senza valore monetario, nessun rimborso dei rubini, regole su cheat e ban.

---

## 16. Metriche e analytics

| Metrica | Obiettivo iniziale |
|---|---|
| Ritenzione D1 / D7 / D30 | 40% / 15% / 6% |
| Match completati / match iniziati | > 70% |
| Tempo medio per rispondere al turno | < 6 ore |
| Round al giorno per utente attivo | ≥ 5 |
| Percentuale di pose automatiche (timer scaduto) | < 10% (se più alta, il timer è troppo corto) |
| Parole trovate / parole possibili | 15-30% (indicatore di difficoltà) |
| Partecipanti alla sfida giornaliera / utenti attivi del giorno | > 35% |
| Utenti che sbloccano un oggetto entro 7 giorni | > 50% |
| Resoconti condivisi / match conclusi | > 3% |
| Abbonati Premium / utenti attivi del mese | 1-3% |
| Interstitial per utente al giorno | ≤ 4 (oltre, rischio abbandono) |
| Partite Crazy / partite totali | da osservare |

Eventi da tracciare: `round_start{mode}`, `tile_placed{auto}`, `link_start`, `word_submit{result}`, `round_end{score, found, possible}`, `match_create{mode, stake}`, `match_end`, `recap_view{skipped}`, `recap_share`, `daily_start`, `daily_rank`, `shop_view`, `item_unlock{source}`, `item_equip`, `profile_view{own}`, `crazy_event{kind}`, `ad_shown{format, placement}`, `ad_reward`, `premium_start`, `premium_cancel`, `audio_settings`.

---

## 17. Roadmap

| Fase | Contenuto | Durata indicativa (1-2 sviluppatori) |
|---|---|---|
| **0. Prototipo e test** | Prototipo web (fatto), test con 20-30 persone, taratura di timer, griglia e distribuzione | 2-3 settimane |
| **1. Fondamenta** | Motore di gioco Go con test, dizionari italiano e inglese puliti, configurazione per lingua, schema DB, auth | 3-4 settimane |
| **2. MVP giocabile** | App Android: allenamento, 1v1 asincrono con amici e casuale, contro il computer (personaggi base), notifiche, audio di base | 6-8 settimane |
| **3. Resoconto e profili** | Resoconto animato affiancato, profilo pubblico con statistiche, testa a testa | 3-4 settimane |
| **4. Rubini e sfida giornaliera** | Portafoglio, premi, negozio con tessere/tavoli/avatar, sfida giornaliera con classifica e premi, Sfida a rubini con anti-collusione, anti-cheat | 5-6 settimane |
| **4b. Grafica, animazioni e audio** | Personaggi Rive, musiche ed effetti definitivi, rifinitura delle animazioni (in parallelo alle fasi 2-4 se c'è un artista) | 4-6 settimane |
| **5. Beta chiusa** | Play Console test chiuso, bilanciamento di rubini e prezzi | 3-4 settimane |
| **6. Lancio** | Traduzioni definitive e scheda dello store in italiano e inglese, pubblicità con configurazione remota, abbonamento Premium, scheda dello store, deploy di produzione sulla VPS | 2-3 settimane |
| **7. Dopo il lancio** | Modalità Crazy, tornei, stagioni, sfida giornaliera Crazy, 1v1 in tempo reale, iOS (KMP) | continuo |

---

## 18. Rischi

| Rischio | Impatto | Mitigazione |
|---|---|---|
| Rubini venduti in futuro con la Sfida a rubini attiva | Rischio gioco d'azzardo, rimozione dallo store | Rubini mai acquistabili; se cambia, parere legale prima; Sfida a rubini disattivabile con un flag |
| Classifica giornaliera falsata da cheater | Premi rubati, sfiducia | Controllo dei primi posti prima dei premi, Play Integrity, revisione manuale dei podi sospetti |
| Rubini "coltivate" contro il bot o tra amici | Inflazione | Tetti giornalieri, premi ridotti, monitoraggio |
| Bot e risolutori | Fuga dei giocatori onesti | Server autorevole, tessere rivelate a richiesta, metriche anti-cheat, Play Integrity |
| Dizionario scadente | Frustrazione, recensioni negative | Pulizia, segnalazioni, aggiornamenti senza nuova release |
| Griglie sfortunate | Senso di ingiustizia | Vincoli sulla distribuzione; nel 1v1 la sequenza è uguale per entrambi |
| Timer di 3 s troppo stretto | Abbandoni | Resta fisso per tutti, ma è un parametro di configurazione: se le pose automatiche superano il 10%, si alza per tutti |
| Turni lenti | Match che non finiscono | Scadenza 48 h, promemoria push, più match in parallelo |
| Premium che include rubini | Rubini di fatto acquistabili, Sfida a rubini a rischio | Il Premium non dà mai rubini; ogni nuova offerta a pagamento va rivista con §6.1 |
| Collusione nella Sfida a rubini | Passaggio di rubini tra account | Solo avversari casuali, controlli su dispositivo/rete/accoppiamenti ripetuti |
| Un solo server | Fermo totale in caso di guasto | Backup continui esterni, prova di ripristino mensile, procedura scritta per ripartire su una nuova VPS |
| Troppa pubblicità | Recensioni negative, abbandoni | Configurazione remota, tetti di frequenza, mai durante il gioco |
| Inflazione dei rubini | Oggetti troppo facili da sbloccare | Commissione, prezzi delle skin, monitoraggio della massa monetaria |

---

## 19. Decisioni

### 19.1 Prese

| Tema | Decisione |
|---|---|
| Nome | **Plof!** (§2) |
| Lettera Q | Solo come tessera unica **QU** (§3.3) |
| Timer tessera | **3 secondi fissi** per tutti |
| Anteprima | **1 tessera** successiva |
| Parole non valide | **Nessuna penalità** |
| Vittoria del match | Chi vince **più round**; il round lo vince chi fa più punti; spareggio sulla somma (§4.1) |
| Celle bonus | **Solo nella modalità Crazy** (§4.4), insieme alle tessere d'oro (x2) e rosse (-1) |
| Valuta | **Rubini** (gemme rosse), solo guadagnati giocando |
| Sfida a rubini | **Dal lancio**, solo con avversari casuali, mai con amici (§6.3) |
| Sostenibilità | **Pubblicità** con configurazione remota + **abbonamento Premium** senza pubblicità (§6.5) |
| Bot | Personaggi cartoon animati di difficoltà crescente (§4.2) |
| Hosting | **VPS** 3 vCPU / 6 GB / 120 GB NVMe con Docker Compose (§10.5) |
| Audio | Musiche per schermata ed effetti sonori curati (§7.7) |
| Modalità Crazy | Come descritta in §4.4 |
| Lingue | Italiano e inglese; gli sfidanti giocano sempre nella stessa lingua (§4.5) |

### 19.2 Ancora aperte

- [ ] Verifiche su marchio, dominio e account social per "Plof" (§2) prima del deposito.
- [ ] Fonte definitiva dei dizionari italiano e inglese e revisione (§14, §4.5).
- [ ] Orario di rinnovo della sfida giornaliera per lingua (UTC per tutti o mezzanotte locale).
- [ ] Prezzi del Premium (mensile, annuale, prova gratuita).
- [ ] Illustratore/animatore e compositore: su commissione o librerie con licenza.
- [ ] Valori finali di rubini, premi e prezzi del negozio (dopo la beta).
- [ ] Parametri della modalità Crazy (frequenza e durata degli eventi, numero di celle bonus) da tarare nei test.
