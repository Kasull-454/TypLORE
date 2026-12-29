package main

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/wiki"
)

// taskRe is a task of a page: #task("TODO") and the rest of its line.
var taskRe = regexp.MustCompile(`#task\("([A-Z-]+)"\)\s*(.*)`)

// task is a task of the wiki, where it is: its page and line.
type task struct {
	page  *wiki.Page
	line  int
	state string
	text  string
}

func taskDone(state string) bool { return state == "DONE" || state == "CANCELED" }

// tasksOf is page p's tasks, in its order.
func tasksOf(p *wiki.Page, src string) []task {
	var out []task
	fence := false
	for i, l := range strings.Split(src, "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "```") {
			fence = !fence
		}
		if fence || strings.HasPrefix(strings.TrimSpace(l), "//") {
			continue
		}
		if m := taskRe.FindStringSubmatch(l); m != nil {
			text := strings.TrimSpace(plainText(m[2]))
			out = append(out, task{p, i, m[1], text})
		}
	}
	return out
}

// setTask writes task t's new state in its page's line.
func (a *app) setTask(t task, state string) error {
	src, err := t.page.Source()
	if err != nil {
		return err
	}
	lines := strings.Split(src, "\n")
	if t.line >= len(lines) || !strings.Contains(lines[t.line], `#task("`+t.state+`")`) {
		return fmt.Errorf("la pagina «%s» è cambiata: riapri le attività", t.page.Name)
	}
	lines[t.line] = strings.Replace(lines[t.line], `#task("`+t.state+`")`, `#task("`+state+`")`, 1)
	if err := a.w.Save(t.page, strings.Join(lines, "\n")); err != nil {
		return err
	}
	a.versioned(t.page.Path, "Attività: "+t.page.Name)
	return nil
}

// tasksPage is every task of the wiki, by page: the open ones, and the
// done ones too where asked. A click on the box makes one DONE, or TODO
// again.
func (a *app) tasksPage() *kirigo.Page {
	return &kirigo.Page{
		Title: "Attività",
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			pal := pc.Palette
			a.banners(c, pc)
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "Mostra anche le fatte").TextColor(pal.ViewText)
				ui.Switch(c, &a.tasksDone)
			})
			total := 0
			for _, p := range a.w.Pages() {
				src, err := p.Source()
				if err != nil || !strings.Contains(src, "#task(") {
					continue
				}
				var shown []task
				for _, t := range tasksOf(p, src) {
					if a.tasksDone || !taskDone(t.state) {
						shown = append(shown, t)
					}
				}
				if len(shown) == 0 {
					continue
				}
				total += len(shown)
				kirigo.Card(c.Key("tasks-"+p.Path), pc, func() {
					b := ui.ButtonBase(c.Key("name")).Cursor(ui.CursorPointer).Label(p.Name).
						Tooltip("Ctrl+clic: in una scheda nuova · Maiusc+clic: accanto")
					b.Children(func() { ui.Text(c, p.Name).Bold().TextColor(pal.Link) })
					if b.Clicked() {
						a.openWith(p, b.ClickModifiers())
					}
					for _, t := range shown {
						ui.Row(c.Key(fmt.Sprint("t", t.line))).Gap(8).AlignItems(ui.Center).Children(func() {
							done := taskDone(t.state)
							if ui.Checkbox(c, &done, "").Changed() {
								state := "TODO"
								if done {
									state = "DONE"
								}
								if err := a.setTask(t, state); err != nil {
									a.notice = err.Error()
								}
							}
							ui.Text(c, t.state).FontSize(11).Bold().TextColor(pal.Accent).Width(64)
							txt := ui.Text(c, t.text).TextColor(pal.ViewText).Grow(1).Shrink(1)
							if taskDone(t.state) {
								txt.TextColor(pal.MutedText)
							}
						})
					}
				})
			}
			if total == 0 {
				kirigo.PlaceholderMessage(c, pc, "view-task", "Nessuna attività aperta",
					`Scrivi #task("TODO") all'inizio di una riga, o importa le TODO di Logseq.`)
			}
		},
	}
}
