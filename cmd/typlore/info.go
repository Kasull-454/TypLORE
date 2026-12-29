package main

import (
	"log"
	"runtime/debug"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

// version is TypLORE's, where the build does not say it.
const version = "0.2.0"

// homepage is where TypLORE's sources are.
const homepage = "https://github.com/Kasull-454/TypLORE"

// appVersion is the version of the package (the Flatpak's ldflags), else
// this one.
func appVersion() string {
	if v := mygo.App.Version(); v != "" && v != "0.0.0" {
		return v
	}
	return version
}

// libVersion is the version of module path the binary was built with.
func libVersion(path string) string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, d := range info.Deps {
		if d.Path == path {
			if d.Replace != nil {
				return d.Replace.Version + " (locale)"
			}
			return d.Version
		}
	}
	return ""
}

// infoRows are the settings' last section: what TypLORE is, with what,
// under which licence, and where its sources are.
func (a *app) infoRows(c *ui.Context, pc *kirigo.PageContext, f *kirigo.Form, typst string) {
	pal := pc.Palette
	text := func(s string) { ui.Text(c, s).TextColor(pal.ViewText).Shrink(1) }
	f.Section("Informazioni")
	f.Row("TypLORE", func() { text(appVersion() + " · una wiki come la vecchia Logseq, scritta in Typst") })
	f.Row("Typst", func() { text(typst) })
	var with []string
	for _, l := range [][2]string{
		{"libchiyuki (kiriGO)", "github.com/Kasull-454/libchiyuki"},
		{"MyGO", "github.com/egoist/mygo"},
		{"go-git", "github.com/go-git/go-git/v5"},
	} {
		if v := libVersion(l[1]); v != "" {
			with = append(with, l[0]+" "+v)
		} else {
			with = append(with, l[0])
		}
	}
	f.Row("Fatta con", func() { text(strings.Join(with, " · ")) })
	f.Row("Licenza", func() { text("MIT, per uso personale: AI slop, nessuna garanzia") })
	f.Row("Sorgenti", func() {
		text(homepage)
		ui.Spacer(c)
		if ui.Button(c, "Apri").Clicked() {
			go func() {
				if err := mygo.Shell.OpenExternal(homepage); err != nil {
					log.Print(err)
				}
			}()
		}
	})
}
