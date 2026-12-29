package importer

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Kasull-454/typlore/core/render"
	"github.com/Kasull-454/typlore/core/wiki"
)

const sample = "title:: Il faro / Atto I\n" +
	"tags:: giallo, [[bozza]]\n" +
	"stato:: in corso\n" +
	"\n" +
	"- ## Atto primo\n" +
	"  collapsed:: true\n" +
	"\t- Una notte, **Anna** incontra [[Luca]] al *molo*. #idea\n" +
	"\t- TODO riscrivere la scena\n" +
	"\t  SCHEDULED: <2024-05-01 Wed>\n" +
	"\t- DONE scegliere il titolo\n" +
	"\t  :LOGBOOK:\n" +
	"\t  CLOCK: [2024-04-26 Fri 17:00]\n" +
	"\t  :END:\n" +
	"\t- Personaggi\n" +
	"\t\t- [[Anna]]: 30 anni, #[[ex poliziotta]]\n" +
	"\t\t- Luca\n" +
	"\t\t  id:: 662bd9c8-1111-2222-3333-444455556666\n" +
	"\t- ![locandina](../assets/locandina_1714.png){:height 200, :width 320}\n" +
	"- ## Note\n" +
	"\t- Costo: 5$ e 10 * 2 = 20, email a@b.it, C# e snake_case, // non un commento\n" +
	"\t- ==evidenziato== e ~~barrato~~ e `codice #raw`\n" +
	"\t- vedi [qui](https://typst.app/docs) o https://logseq.com.\n" +
	"\t- [la scena]([[Atto II]]) e {{embed [[Personaggi]]}} e ((662bd9c8-1111-2222-3333-444455556666))\n" +
	"\t- | Chi | Cosa |\n" +
	"\t  |-----|------|\n" +
	"\t  | Anna | **ex** poliziotta |\n" +
	"\t  | Luca | fratello [[Luca]] |\n" +
	"\t- > Una citazione\n" +
	"\t  > su due righe\n" +
	"\t- ```go\n" +
	"\t  fmt.Println(\"- non un blocco\")\n" +
	"\t  ```\n" +
	"\t- prima riga\n" +
	"\t  seconda riga\n" +
	"\t- 1. non un elenco\n" +
	"\t- = non un titolo\n" +
	"\t- [[Nome con # e *]] e $x^2$ e {{query (todo now)}}\n"

func TestConvert(t *testing.T) {
	p := Convert(sample, Options{Page: func(n string) bool { return n == "Personaggi" }})
	for _, want := range []string{
		`#import "/typlore.typ": *`,
		`#prop(stato: "in corso")`,
		`#tag("giallo") #tag("bozza")`,
		"\n== Atto primo\n",
		"Una notte, *Anna* incontra [[Luca]] al _molo_. #tag(\"idea\")",
		`- #task("TODO") riscrivere la scena`,
		`- #task("DONE") scegliere il titolo`,
		"- Personaggi\n  - [[Anna]]: 30 anni, #tag(\"ex poliziotta\")\n  - Luca\n",
		`#image("/assets/locandina_1714.png", width: 320pt)`,
		`Costo: 5\$ e 10 \* 2 = 20, email a\@b.it, C\# e snake\_case, \// non un commento`,
		"#highlight[evidenziato] e #strike[barrato] e `codice #raw`",
		`#link("https://typst.app/docs")[qui] o #link("https://logseq.com")\.`,
		`[[Atto II|la scena]] e #embed("Personaggi") e ` + "`((662bd9c8-1111-2222-3333-444455556666))`",
		"table.header([*Chi*], [*Cosa*])",
		"[Anna], [*ex* poliziotta],",
		"#quote(block: true)[Una citazione \\ su due righe]",
		"```go\nfmt.Println(\"- non un blocco\")\n```",
		"prima riga \\\nseconda riga",
		`1\. non un elenco`,
		`\= non un titolo`,
		`#wikilink("Nome con # e *")`,
		"`$x^2$`",
		"`{{query (todo now)}}`",
	} {
		if !strings.Contains(p.Typst, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, not := range []string{"collapsed", "id::", "LOGBOOK", "CLOCK", "662bd9c8-1111-2222-3333-444455556666\n"} {
		if strings.Contains(p.Typst, not) {
			t.Errorf("kept %q", not)
		}
	}
	if p.Title != "Il faro / Atto I" {
		t.Errorf("title %q", p.Title)
	}
	if len(p.Assets) != 1 || p.Assets[0] != "../assets/locandina_1714.png" {
		t.Errorf("assets %q", p.Assets)
	}
	if strings.Contains(p.Typst, "- #task(\"DONE\")") && strings.Contains(p.Typst, "Wed\\>\n\n- #task") {
		t.Error("a blank line inside a list")
	}
	missing := Convert("- {{embed [[Nessuna]]}} ![x](../assets/manca.png)", Options{Page: func(string) bool { return false }, Asset: func(string) bool { return false }})
	if !strings.Contains(missing.Typst, "[[Nessuna]]") || !strings.Contains(missing.Typst, "`manca.png`") {
		t.Errorf("missing page and asset:\n%s", missing.Typst)
	}
	if len(p.Warnings) == 0 {
		t.Error("no warnings for LaTeX, macros, block references")
	}
	if t.Failed() {
		t.Log(p.Typst)
	}

	// and typst lays it out
	root := t.TempDir()
	if _, err := wiki.Open(root); err != nil {
		t.Fatal(err)
	}
	r := render.New(root)
	r.Cache = filepath.Join(root, ".cache")
	if !r.Available() {
		t.Skip("typst non installato")
	}
	os.WriteFile(filepath.Join(root, "pages", "Personaggi.typ"), []byte(wiki.ImportLine+"\nAnna, Luca\n"), 0o644)
	if _, err := r.Render(context.Background(), strings.ReplaceAll(p.Typst, `#image("/assets/locandina_1714.png", width: 320pt)`, ""), nil); err != nil {
		t.Errorf("typst: %v\n%s", err, p.Typst)
	}
}

func TestConvertParagraphsAndLists(t *testing.T) {
	md := "- primo paragrafo\n- secondo\n\t- con un figlio\n- terzo\n"
	if got := Convert(md, Options{}).Typst; !strings.Contains(got, "\nprimo paragrafo\n\n- secondo\n  - con un figlio\n\nterzo\n") {
		t.Errorf("paragraphs:\n%s", got)
	}
	if got := Convert(md, Options{Lists: true}).Typst; !strings.Contains(got, "- primo paragrafo\n- secondo\n  - con un figlio\n- terzo\n") {
		t.Errorf("lists:\n%s", got)
	}
}
