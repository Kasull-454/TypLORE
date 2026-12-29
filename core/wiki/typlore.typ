// typlore.typ: il preambolo comune delle pagine di TypLORE.
//
// TypLORE compila ogni pagina come
//
//   #import "/typlore.typ": *
//   #show: typlore
//   <la pagina>
//
// con --root nella cartella della wiki, quindi la pagina resta Typst puro.
// Le pagine nuove cominciano con la riga dell'import, così le funzioni qui
// sotto valgono anche in una pagina inclusa con #embed e in Typesetter (dove
// si aggiunge #show: typlore per avere anche l'aspetto).
//
// I colori e il titolo arrivano da TypLORE con --input (sys.inputs); fuori
// da TypLORE valgono quelli scritti qui sotto.

#let _in(key, default) = sys.inputs.at(key, default: default)

#let fg = rgb(_in("fg", "#232627"))
#let muted = rgb(_in("muted", "#707d8a"))
#let accent = rgb(_in("accent", "#3daee9"))
#let linkcolor = rgb(_in("link", "#2980b9"))
#let title = _in("title", none)

// Il nome del file di una pagina, come nella vecchia Logseq: "/" diventa
// "___" (i namespace) e i caratteri vietati nei nomi dei file "%xx".
#let page-file(name) = {
  let s = name.replace("/", "___")
  for (c, code) in (("\\", "%5C"), (":", "%3A"), ("*", "%2A"), ("?", "%3F"),
                    ("\"", "%22"), ("<", "%3C"), (">", "%3E"), ("|", "%7C")) {
    s = s.replace(c, code)
  }
  "/pages/" + s + ".typ"
}

// [[Pagina]] e [[Pagina|testo]]: un collegamento a un'altra pagina. Si
// scrive come in Logseq; per Typst sono solo parentesi quadre nel testo.
// [[Pagina > Sezione]] porta a un titolo di quella pagina, [[> Sezione]] a uno
// di questa: Sezione è il testo del titolo, o la sua etichetta (= Titolo <qui>).
// Non "#Sezione": in Typst # apre il codice anche qui.
#let wikilink(target, label: none) = {
  let (page, section) = if target.contains(">") {
    let i = target.position(">")
    (target.slice(0, i).trim(), target.slice(i + 1).trim())
  } else { (target, none) }
  let shown = if label != none { label }
    else if section == none { target }
    else if page == "" { section }
    else { page + " › " + section }
  let dest = if section == none { page } else { page + "#" + section }
  link("typlore:" + dest, text(fill: linkcolor)[#shown])
}

// il testo semplice di un contenuto, come il titolo di una sezione
#let _plain(c) = {
  if type(c) == str { c }
  else if c.has("text") { c.text }
  else if c.has("children") { c.children.map(_plain).join() }
  else if c.has("body") { _plain(c.body) }
  else if c == [ ] { " " }
  else { "" }
}

// #ancora("nome"): un punto della pagina a cui porta [[> nome]]. Ogni titolo
// ne ha uno, con il suo testo e la sua etichetta.
#let ancora(name) = place(top + left, link("typlore-anchor:" + name, box(width: 1pt, height: 1pt)))

// #tag("idea"): un tag. Non può essere #idea, perché # apre il codice.
#let tag(name) = box(
  inset: (x: 0.3em), outset: (y: 0.15em), radius: 0.25em,
  fill: accent.transparentize(85%),
  link("typlore:" + name, text(fill: accent)[\##name]),
)

// #prop(stato: "bozza", personaggi: ("Anna", "Luca")): le proprietà della
// pagina, mostrate in cima come in Logseq. Un valore stringa che è il nome
// di una pagina resta testo: per un collegamento si scrive [[...]].
#let prop(..args) = {
  let cells = ()
  for (k, v) in args.named() {
    let shown = if type(v) == array { v.map(x => [#x]).join([, ]) } else [#v]
    cells += (text(fill: muted)[#k], shown)
  }
  block(
    inset: (x: 0.6em, y: 0.4em), radius: 0.3em, width: 100%,
    fill: fg.transparentize(94%),
    grid(columns: (auto, 1fr), column-gutter: 1em, row-gutter: 0.5em, ..cells),
  )
}

// #task("TODO"): un'attività, come in Logseq: TODO, DOING, DONE, LATER, NOW,
// WAITING, CANCELED. Le fatte e le annullate hanno la casella spuntata.
#let task(state) = {
  let done = state == "DONE"
  let off = state == "CANCELED"
  let mark = if done or off { "☑" } else { "☐" }
  let color = if done { muted } else if off { muted } else { accent }
  box(
    inset: (x: 0.25em), outset: (y: 0.15em), radius: 0.25em,
    fill: color.transparentize(85%),
    text(fill: color, size: 0.85em, weight: "bold")[#mark #state],
  )
}

// #embed("Altra pagina"): include un'altra pagina, in un riquadro.
#let embed(name) = block(
  inset: (left: 0.8em, y: 0.3em), width: 100%,
  stroke: (left: 2pt + accent.transparentize(50%)),
  include page-file(name),
)

// typlore: le regole di tutte le pagine.
#let typlore(body) = {
  set page(width: 16cm, height: auto, margin: (x: 0pt, y: 0.5em), fill: none)
  set text(lang: "it", size: 11pt, fill: fg)
  set par(justify: false)
  set table(stroke: 0.5pt + fg.transparentize(55%), inset: 0.45em)
  set line(stroke: fg.transparentize(55%))
  set list(indent: 0.4em, body-indent: 0.6em, marker: ([•], [◦], [‣]))
  show heading: set text(fill: fg)
  show heading: it => {
    ancora(_plain(it.body).trim())
    let l = it.at("label", default: none)
    if l != none { ancora(str(l)) }
    it
  }
  show link: set text(fill: linkcolor)
  // #link(<etichetta>)[…]: anche lui un collegamento che TypLORE segue
  show link: it => if type(it.dest) == label {
    link("typlore:#" + str(it.dest), it.body)
  } else { it }

  show regex("\[\[[^\[\]]+\]\]"): it => {
    let inner = it.text.slice(2, -2)
    let parts = inner.split("|")
    if parts.len() > 1 { wikilink(parts.at(0).trim(), label: parts.slice(1).join("|").trim()) }
    else { wikilink(inner.trim()) }
  }

  if title != none {
    text(size: 1.6em, weight: "bold")[#title]
    v(0.4em)
  }
  body
}
