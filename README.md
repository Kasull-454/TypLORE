<p align="center"><img src="docs/icona.png" width="128" alt=""></p>

# TypLORE

*Una wiki come la vecchia Logseq, scritta in Typst.* Pagine e journal sono file su disco, scritti con
le stesse regole di formattazione di Typst (quelle di una sceneggiatura in Typesetter, per dire) e
impaginati da Typst: niente Markdown, niente due sintassi da ricordare.

> [!WARNING]
> **AI slop, per uso personale.** Il codice l'ha scritto quasi tutto un modello di intelligenza
> artificiale, seguendo le mie indicazioni. L'app è fatta per il mio PC (Fedora, KDE Plasma 6), è
> solo in italiano e non ha garanzie: niente supporto, niente roadmap, può cambiare o sparire.
> Se la usi, fallo a tuo rischio.

> [!NOTE]
> **WORK IN PROGRESS.** Journal, pagine, collegamenti (anche alle sezioni), immagini, tag, proprietà,
> riferimenti (anche non collegati), schede, ricerca, sezioni comprimibili, attività, preferiti,
> recenti, vista grafo, barra di formattazione, rinomina, eliminazione, modelli, importazione da
> Logseq e versioni con git.

<p align="center"><img src="docs/pagina.png" width="720" alt="Una pagina di TypLORE con la ricerca aperta e la barra di formattazione"></p>

## Cosa fa

- **Journal di oggi** all'apertura, come in Logseq: un file per giorno. Si possono spegnere nelle
  impostazioni: allora si apre l'ultima pagina, e quelli già scritti restano tra le pagine.
- **Pagine impaginate da Typst**, nei colori di Plasma: titoli, elenchi, formule, tabelle, tutto
  quello che Typst sa fare. Sotto, i **collegamenti** della pagina, i **riferimenti** (le pagine che
  portano qui) e i **riferimenti non collegati** (quelle che la nominano senza `[[ ]]`: **Collega**
  mette le parentesi).
- **Schede** sotto l'intestazione, quelle di kiriGO (`kirigo.App.Tabs`): **Ctrl+clic** su un
  collegamento apre la pagina in una scheda nuova, **Maiusc+clic** accanto (il pannello laterale);
  Ctrl+T, Ctrl+W, Ctrl+Tab, e si riordinano trascinandole. Ognuna ha il suo **indietro e avanti**
  (← → prima del titolo, Alt+← e Alt+→).
- **Ricerca** (la lente nell'intestazione, o Ctrl+K): una barra sotto le schede, per pagine e testo,
  senza badare agli accenti; ↑ ↓, Invio apre, Ctrl+Invio in una scheda nuova, Maiusc+Invio accanto,
  Esc chiude.
- **Sezioni comprimibili**: la freccia accanto a un titolo Typst comprime la sua sezione, fino al
  titolo dopo dello stesso livello, senza bisogno di elenchi; menu ⋯ → Comprimi o Espandi tutte le
  sezioni. Resta in `.typlore/sezioni`, non nella pagina.
- **Collegamenti cliccabili** nella pagina: a un'altra pagina, a una sua sezione, a una sezione di
  questa (la pagina scorre fin lì) o a un indirizzo web, che si apre nel browser.
- **Immagini**: il pulsante della barra di formattazione chiede un file, lo copia in `assets/`
  nella wiki e scrive `#image(…)` dov'è il cursore.
- **Attività** (barra laterale, Ctrl+Maiusc+A): tutte le `#task` della wiki, per pagina; la casella
  le fa DONE, o di nuovo TODO, nel file.
- **Preferito**: la stella nell'intestazione (o Ctrl+D).
- **Rinomina** (menu ⋯): il nome nuovo, e tutti i collegamenti a lei (`[[…]]`, `#embed`, `#tag`)
  aggiornati, in un commit.
- **Elimina la pagina** (menu ⋯ dell'intestazione, o tasto destro in Tutte le pagine), dopo una
  domanda che dice quante pagine portano lì: il file va nel cestino, da dove si recupera.
- **Versioni con git**: la cartella della wiki è un repository, e ogni salvataggio (raccolti per
  qualche secondo) è un commit. Menu ⋯ → **Cronologia…** mostra le versioni della pagina, ognuna
  impaginata da Typst, e **Ripristina questa versione** la rimette (come versione nuova: le altre
  restano). Anche le pagine eliminate restano nella storia. È [go-git](https://github.com/go-git/go-git):
  non serve il programma `git`. Si spegne nelle impostazioni.
- **Importa da Logseq** (Impostazioni → Importa): sceglie il grafo, e volendo altre cartelle dove
  cercare le sue immagini per nome; converte pagine e journal in Typst e copia le immagini in
  `assets/`. Vedi [sotto](#importare-da-logseq).
- **Modifica** (Ctrl+E): il testo Typst con l'anteprima che si aggiorna mentre scrivi. Un errore di
  Typst dice la riga del file e lascia l'ultima versione riuscita.
- **Completamento mentre scrivi**: dopo `[[` le pagine, dopo `#tag("` i tag, anche senza accenti;
  ↑ ↓ per scegliere, Invio o Tab per mettere il nome (e chiudere `]]` o `")`), Esc per chiudere.
- **Barra di formattazione** (il pulsante prima del titolo, o Ctrl+Maiusc+F): ogni pulsante scrive il
  Typst giusto attorno alla selezione o all'inizio delle righe, così non serve ricordarlo:
  - grassetto, corsivo, sottolineato, barrato, codice;
  - titoli ed elenchi (premuti di nuovo, si tolgono);
  - `[[collegamento]]`, collegamento a una sezione, collegamento web, `#tag`, `#embed`, `#prop`,
    formule, tabelle e immagini;
  - **Inserisci un modello**: le pagine con `#prop(modello: "…")` (o il `template::` di Logseq), il
    cui testo va dov'è il cursore.
- **Barra laterale**: Journal di oggi, Tutte le pagine, Tag, Vista grafo, Attività, i **Preferiti**
  (quelli di Logseq arrivano con l'importazione) e le pagine **Recenti** (tasto destro per toglierne
  una). Il logo la riduce alle icone; in fondo **Impostazioni e info** (Ctrl+,) apre la finestra
  standard di kiriGO: Generale (cartella della wiki, journal sì o no, versioni, importazione,
  scorciatoie), l'**Aspetto** di kiriGO (stile, colori, trasparenza, pulsanti della finestra, lingua,
  in `chiyukiappsrc` per TypLORE), Typst (programma e cache delle immagini), Pagine (il preambolo
  `typlore.typ`) e le informazioni sull'app (versione, librerie, licenza, sorgenti).
- **Scorciatoie da cambiare**: Impostazioni → Generale → Scorciatoie → Modifica… apre una finestra con tutti i
  comandi; un clic e si premono i tasti nuovi (Esc annulla, Backspace toglie la scorciatoia), e se
  due comandi hanno la stessa lo dice.
- **Vista grafo** (Ctrl+G): pagine e tag come punti, i collegamenti come linee. Passando sopra a un
  punto si vedono i suoi vicini, con il clic si apre la pagina; i journal si mostrano a scelta.
- **Integrata in KDE Plasma** con [libchiyuki](https://github.com/Kasull-454/libchiyuki) (kiriGO):
  pulsanti della finestra e colori di Plasma (le scelte di `[App][typlore]` in `chiyukiappsrc` valgono
  dalla prima finestra), menu nel Menu globale, barra laterale alla Kirigami.

<p align="center"><img src="docs/grafo.png" width="720" alt="La vista grafo, con la barra laterale ridotta"></p>

<p align="center"><img src="docs/scorciatoie.png" width="720" alt="La finestra delle scorciatoie, sopra le impostazioni"></p>

## Scrivere una pagina

Solo Typst. Ogni pagina nuova comincia con l'import del preambolo, che dà le funzioni della wiki:

```typst
#import "/typlore.typ": *

#prop(stato: "bozza", personaggi: ("Anna", "Luca"))

= Scena 1
- [[Anna]] incontra [[Luca|il fratello]] #tag("idea")
  - un blocco dentro un altro: è un elenco Typst
- #embed("Mondo/Città")
- torna a [[> Scena 1]], o leggi [[Anna > Infanzia]]

#image("/assets/locandina.png", width: 60%)
```

| Scrivi | Cosa fa |
|---|---|
| `[[Pagina]]`, `[[Pagina\|testo]]` | collegamento (la pagina nasce quando la apri) |
| `[[Pagina > Sezione]]`, `[[> Sezione]]` | collegamento a un titolo di quella pagina, o di questa: il testo del titolo o la sua etichetta (`= Titolo <qui>`). Non `#Sezione`: in Typst `#` apre il codice |
| `#link(<etichetta>)[testo]`, `#link("https://…")[testo]` | i collegamenti di Typst, seguiti anche loro |
| `#image("/assets/foto.png", width: 60%)` | un'immagine della wiki (PNG, JPEG, GIF, SVG, WebP) |
| `#tag("nome")` | tag: non `#nome`, perché in Typst `#` apre il codice |
| `#prop(chiave: valore, …)` | proprietà, mostrate in cima alla pagina |
| `#embed("Pagina")` | include un'altra pagina |

Commenti e testo grezzo (`` `…` ``, ```` ``` ````) non contano come collegamenti o tag. Una pagina
compila anche in Typesetter così com'è; per avere l'aspetto di TypLORE si aggiunge `#show: typlore`.

## Importare da Logseq

L'importazione legge un grafo della vecchia Logseq (Markdown, `pages/` e `journals/`) e scrive ogni
pagina come la scriverebbe una persona in Typst:

| In Logseq | In TypLORE |
|---|---|
| `- ## Atto` (un blocco titolo) | `== Atto`: un titolo vero, e quello che ha sotto è la sua sezione |
| i blocchi di una sezione | paragrafi; elenchi solo dove un blocco ne ha altri sotto (o tutti elenchi, a scelta) |
| `**g**`, `*c*`, `~~b~~`, `==e==` | `*g*`, `_c_`, `#strike[b]`, `#highlight[e]` |
| `[[Pagina]]`, `[testo]([[Pagina]])`, `#tag`, `#[[tag lungo]]` | `[[Pagina]]`, `[[Pagina\|testo]]`, `#tag("tag")` |
| `chiave:: valore`, `tags::`, `title::` | `#prop(chiave: "valore")`, `#tag(…)`, il nome della pagina |
| `TODO`, `DOING`, `DONE`… | `#task("TODO")`, una casella con lo stato |
| `![](../assets/x.png){:width 300}` | `#image("/assets/x.png", width: 300pt)`, con l'immagine copiata |
| `{{embed [[P]]}}`, tabelle, `> citazioni`, codice | `#embed("P")`, `#table(…)`, `#quote(…)`, lo stesso codice |
| `id::`, `collapsed::`, `:LOGBOOK:` | tolti: servivano a Logseq |

Quello che in Typst non ha un equivalente (formule LaTeX, `((riferimenti a blocchi))`, query,
macro) resta come testo grezzo, e il resoconto dice in quante pagine. I caratteri che Typst legge
come comandi (`#`, `$`, `*`, `_`, `@`, `<`, `//`…) nel testo normale vengono protetti. Le pagine che
la wiki ha già non vengono toccate; due file con lo stesso nome a meno delle maiuscole (per Logseq
una pagina sola) diventano «Nome» e «Nome (2)». Con le versioni accese, l'importazione è un commit.

## La wiki su disco

```
~/Documenti/TypLORE/      # o la cartella data come argomento, o $TYPLORE_DIR
├── typlore.typ           # il preambolo comune: scritto la prima volta, poi è tuo
├── journals/2026_12_28.typ
├── pages/Anna.typ        # "Mondo/Città" → pages/Mondo___Città.typ, come in Logseq
├── assets/               # le immagini aggiunte alle pagine
├── .typlore/             # le pagine recenti; cestino/ se quello del sistema non c'è
└── .git/                 # le versioni delle pagine (con le versioni accese)
```

Sono file normali: si possono tenere in git, sincronizzare, aprire con un altro editor.
Una nuova versione di TypLORE aggiorna `typlore.typ` da sola solo se non l'hai mai modificato; se
l'hai cambiato resta il tuo, e «Ripristina l'originale» nelle impostazioni porta quello nuovo.

## Installazione

**Flatpak**, costruito dai sorgenti con [`flatpak/dev.moissanite.typlore.yml`](flatpak/dev.moissanite.typlore.yml)
(il runtime KDE 6.11 e l'estensione Go arrivano da Flathub; dentro c'è anche il programma `typst`
ufficiale):

```bash
flatpak-builder --user --install-deps-from=flathub --install --force-clean \
    build-dir flatpak/dev.moissanite.typlore.yml
flatpak run dev.moissanite.typlore
```

Il sandbox vede solo `~/Documenti/TypLORE` (la crea se manca), i temi di icone e quello che
libchiyuki legge della configurazione di KDE.

**Dai sorgenti** (Go 1.27, GTK 3 a runtime, e il programma
[`typst`](https://github.com/typst/typst): `brew install typst`, `cargo install typst-cli` o il
pacchetto della distribuzione):

```bash
cmd/typlore/install.sh              # programma in ~/.local/bin, launcher e icona: TypLORE in Ufficio
cmd/typlore/install.sh --uninstall  # toglie tutto, la wiki resta
```

TypLORE cerca `typst` nel PATH e dove lo mettono brew, cargo e pip; altrimenti
`TYPLORE_TYPST=/percorso/typst`. Senza, mostra il testo grezzo e un avviso.

## Scorciatoie

Quelle di partenza; si cambiano nelle impostazioni, e quelle cambiate vanno in
`~/.config/typlore/typlorerc` (KConfig, come i file di KDE).

| Tasti | |
|---|---|
| Ctrl+J | journal di oggi |
| Ctrl+P | tutte le pagine |
| Ctrl+G | vista grafo |
| Ctrl+E | modifica la pagina |
| Ctrl+S | salva |
| Ctrl+Maiusc+F | barra di formattazione |
| Ctrl+B | riduci la barra laterale |
| Alt+← / Alt+→ | indietro / avanti |
| Ctrl+K | cerca |
| Ctrl+T / Ctrl+W | nuova scheda / chiudi la scheda |
| Ctrl+Tab / Ctrl+Maiusc+Tab | scheda seguente / precedente |
| Ctrl+Maiusc+A | attività |
| Ctrl+D | aggiungi o togli dai preferiti |
| Ctrl+, | impostazioni |

## La prova: `typlore-dummy`

Un programma a parte, con pagine finte, che mostra **dove** andava quello che a TypLORE mancava di
Logseq: ogni pezzo ha un numero, e la guida a destra dice cos'è e dove sta. È servito a decidere la
GUI prima di scriverla; ora quei pezzi sono in TypLORE. La ricerca, invece che al centro
dell'intestazione, è una barra sotto le schede: al centro copriva il titolo nelle finestre strette.

```bash
go run ./cmd/typlore-dummy
```

<p align="center"><img src="docs/dummy.png" width="720" alt="typlore-dummy: le schede sotto l'intestazione, i numeri e la guida"></p>

| # | Cosa | Dove |
|---|---|---|
| 1 | Indietro e avanti | intestazione, prima del titolo |
| 2 | Ricerca (Ctrl+K) | al centro dell'intestazione |
| 3 | Preferito (stella) | intestazione, a destra |
| 4 | **Schede** | sotto l'intestazione della vista principale |
| 5 | Sezioni comprimibili | accanto ai titoli |
| 6 | Attività | barra laterale e pagina |
| 7 | Riferimenti non collegati | sotto i Riferimenti |
| 8 | Rinomina | menu ⋯, doppio clic sul titolo |
| 9 | Pannello laterale (Maiusc+clic) | a destra della pagina |
| 10 | Modelli | barra di formattazione |

Le **schede** funzionano davvero: Ctrl+clic su un collegamento ne apre una, Ctrl+T, Ctrl+W, Ctrl+Tab,
e si riordinano trascinandole; ognuna ha il suo indietro e avanti. Sono quelle di kiriGO
(`kirigo.App.Tabs`, libchiyuki v0.5.6 e successive): una barra sola con l'intestazione, nel suo colore. In fondo
alla barra laterale, sotto «Guida ai numeri», c'è **Impostazioni e info**, che si apre in una scheda.

## Struttura

- `core/wiki` — la wiki su disco e il suo indice: collegamenti, tag, proprietà, riferimenti; il
  preambolo `typlore.typ`.
- `core/render` — chiama `typst` e tiene le immagini SVG in cache, per contenuto; legge
  dall'SVG collegamenti e immagini.
- `core/importer` — il convertitore da Markdown di Logseq a Typst e l'importazione di un grafo.
- `core/history` — le versioni in git (go-git).
- `cmd/typlore` — la finestra ([MyGo](https://github.com/egoist/mygo) e kiriGO), la barra di
  formattazione, la vista grafo, le impostazioni; `install.sh` e il launcher.
- `cmd/typlore-dummy` — la prova della GUI, con le schede.
- `flatpak/` — il manifest e il metainfo.

```bash
go run ./cmd/typlore [cartella]
go test ./...       # i test che impaginano davvero si saltano se typst non c'è
```

Un `go.work` nella cartella (non versionato) serve solo a provare TypLORE con una copia locale di
libchiyuki non ancora pubblicata.

Licenza [MIT](LICENSE). Il programma `typst` incluso nel Flatpak è di [Typst](https://github.com/typst/typst),
con la sua licenza (Apache 2.0).
