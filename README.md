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
> **WORK IN PROGRESS.** C'è la base: journal, pagine, collegamenti (anche alle sezioni), immagini,
> tag, proprietà, riferimenti, recenti, vista grafo, barra di formattazione ed eliminazione. L'outliner a blocchi (comprimere, spostare,
> scrivere dentro il blocco) viene dopo.

<p align="center"><img src="docs/pagina.png" width="720" alt="Una pagina di TypLORE con la barra di formattazione"></p>

## Cosa fa

- **Journal di oggi** all'apertura, come in Logseq: un file per giorno. Si possono spegnere nelle
  impostazioni: allora si apre l'ultima pagina, e quelli già scritti restano tra le pagine.
- **Pagine impaginate da Typst**, nei colori di Plasma: titoli, elenchi, formule, tabelle, tutto
  quello che Typst sa fare. Sotto, i **collegamenti** della pagina e i **riferimenti**: le pagine
  che portano qui.
- **Collegamenti cliccabili** nella pagina: a un'altra pagina, a una sua sezione, a una sezione di
  questa (la pagina scorre fin lì) o a un indirizzo web, che si apre nel browser.
- **Immagini**: il pulsante della barra di formattazione chiede un file, lo copia in `assets/`
  nella wiki e scrive `#image(…)` dov'è il cursore.
- **Elimina la pagina** (menu ⋯ dell'intestazione, o tasto destro in Tutte le pagine), dopo una
  domanda che dice quante pagine portano lì: il file va nel cestino, da dove si recupera.
- **Modifica** (Ctrl+E): il testo Typst con l'anteprima che si aggiorna mentre scrivi. Un errore di
  Typst dice la riga del file e lascia l'ultima versione riuscita.
- **Barra di formattazione** (il pulsante prima del titolo, o Ctrl+Maiusc+F): ogni pulsante scrive il
  Typst giusto attorno alla selezione o all'inizio delle righe, così non serve ricordarlo:
  - grassetto, corsivo, sottolineato, barrato, codice;
  - titoli ed elenchi (premuti di nuovo, si tolgono);
  - `[[collegamento]]`, collegamento a una sezione, collegamento web, `#tag`, `#embed`, `#prop`,
    formule, tabelle e immagini.
- **Barra laterale**: Journal di oggi, Tutte le pagine, Tag, Vista grafo e le pagine **Recenti**
  (tasto destro per toglierne una). Il logo la riduce alle icone; in fondo ci sono le **Impostazioni**:
  cartella della wiki, journal sì o no, scorciatoie, programma typst, cache delle immagini e il
  preambolo `typlore.typ`.
- **Scorciatoie da cambiare**: Impostazioni → Scorciatoie → Modifica… apre una finestra con tutti i
  comandi; un clic e si premono i tasti nuovi (Esc annulla, Backspace toglie la scorciatoia), e se
  due comandi hanno la stessa lo dice.
- **Vista grafo** (Ctrl+G): pagine e tag come punti, i collegamenti come linee. Passando sopra a un
  punto si vedono i suoi vicini, con il clic si apre la pagina; i journal si mostrano a scelta.
- **Integrata in KDE Plasma** con [libchiyuki](https://github.com/Kasull-454/libchiyuki) (kiriGO):
  pulsanti della finestra e colori di Plasma, menu nel Menu globale, barra laterale alla Kirigami.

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

## La wiki su disco

```
~/Documenti/TypLORE/      # o la cartella data come argomento, o $TYPLORE_DIR
├── typlore.typ           # il preambolo comune: scritto la prima volta, poi è tuo
├── journals/2026_12_28.typ
├── pages/Anna.typ        # "Mondo/Città" → pages/Mondo___Città.typ, come in Logseq
├── assets/               # le immagini aggiunte alle pagine
└── .typlore/             # le pagine recenti; cestino/ se quello del sistema non c'è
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
| Ctrl+, | impostazioni |

## Struttura

- `core/wiki` — la wiki su disco e il suo indice: collegamenti, tag, proprietà, riferimenti; il
  preambolo `typlore.typ`.
- `core/render` — chiama `typst` e tiene le immagini SVG in cache, per contenuto.
- `cmd/typlore` — la finestra ([MyGo](https://github.com/egoist/mygo) e kiriGO), la barra di
  formattazione, la vista grafo, le impostazioni; `install.sh` e il launcher.
- `flatpak/` — il manifest e il metainfo.

```bash
go run ./cmd/typlore [cartella]
go test ./...       # i test che impaginano davvero si saltano se typst non c'è
```

Un `go.work` nella cartella (non versionato) serve solo a provare TypLORE con una copia locale di
libchiyuki non ancora pubblicata.

Licenza [MIT](LICENSE). Il programma `typst` incluso nel Flatpak è di [Typst](https://github.com/typst/typst),
con la sua licenza (Apache 2.0).
