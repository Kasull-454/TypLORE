package main

import (
	"log"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
)

func (a *app) savePrefs() {
	if err := a.opts.save(); err != nil {
		log.Print(err)
	}
}

// keyNames are the accelerator names of the keys a shortcut can have,
// besides letters, digits and F1–F12.
var keyNames = map[ui.Key]string{
	ui.KeyComma: ",", ui.KeyPeriod: ".", ui.KeySlash: "/", ui.KeyMinus: "-", ui.KeyEqual: "=",
	ui.KeySemicolon: ";", ui.KeyQuote: "'", ui.KeyBracketLeft: "[", ui.KeyBracketRight: "]",
	ui.KeyBackslash: `\`, ui.KeyBackquote: "`", ui.KeySpace: "Space", ui.KeyEnter: "Enter",
	ui.KeyTab: "Tab", ui.KeyDelete: "Delete", ui.KeyInsert: "Insert", ui.KeyHome: "Home",
	ui.KeyEnd: "End", ui.KeyPageUp: "PageUp", ui.KeyPageDown: "PageDown", ui.KeyUp: "Up",
	ui.KeyDown: "Down", ui.KeyLeft: "Left", ui.KeyRight: "Right",
}

// accelerator is the shortcut of key with mods, as the menu writes it
// ("CmdOrCtrl+Shift+F"); "" for a key that cannot be one: alone, without
// Ctrl, Alt or Meta, save the F keys.
func accelerator(key ui.Key, mods ui.Modifiers) string {
	name := ""
	switch {
	case key >= ui.KeyA && key <= ui.KeyZ:
		name = string(rune('A' + int(key-ui.KeyA)))
	case key >= ui.Key0 && key <= ui.Key9:
		name = string(rune('0' + int(key-ui.Key0)))
	case key >= ui.KeyF1 && key <= ui.KeyF12:
		name = "F" + itoa(int(key-ui.KeyF1)+1)
	default:
		name = keyNames[key]
	}
	fkey := strings.HasPrefix(name, "F") && len(name) > 1
	if name == "" || (mods&(ui.Ctrl|ui.Alt|ui.Super) == 0 && !fkey) {
		return ""
	}
	var parts []string
	if mods&ui.Ctrl != 0 {
		parts = append(parts, "CmdOrCtrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Super != 0 {
		parts = append(parts, "Super")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	return strings.Join(append(parts, name), "+")
}

// keysDialog is the dialog of the shortcuts, over the settings: one row a
// command, with its shortcut; a click on it records the next one pressed.
func (a *app) keysDialog(c *ui.Context, pc *kirigo.PageContext) {
	if !a.keysOpen {
		if a.capturing != "" {
			a.stopCapture()
		}
		return
	}
	pal := pc.Palette
	ui.Modal(c.Key("keys-dialog"), &a.keysOpen, func() {
		// the Modal draws the panel: this is what goes in it
		ui.Column(c).Width(540).MaxWidth(pc.Width - 64).Gap(12).Children(func() {
			ui.Text(c, "Scorciatoie").FontSize(17).Bold().TextColor(pal.Text)
			ui.Text(c, "Fai clic su una scorciatoia e premi i tasti nuovi. Esc annulla, Backspace la toglie.").
				TextColor(pal.MutedText)
			for _, cmd := range commands {
				ui.Row(c.Key("row-" + cmd.id)).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, cmd.label).TextColor(pal.Text).Grow(1)
					if a.capturing == cmd.id {
						a.captureField(c, cmd.id)
					} else {
						k := a.opts.key(cmd.id)
						b := ui.Button(c.Key("set-"+cmd.id), shownKey(k)).MinWidth(150)
						if k != defaultKey(cmd.id) {
							b.Bold()
						}
						if b.Clicked() {
							a.startCapture(cmd.id)
						}
					}
					reset := ui.Button(c.Key("reset-"+cmd.id), "Predefinita").Tooltip(shownKey(defaultKey(cmd.id)))
					if a.opts.key(cmd.id) == defaultKey(cmd.id) {
						reset.Opacity(0.4)
					} else if reset.Clicked() {
						a.setShortcut(cmd.id, defaultKey(cmd.id))
					}
				})
				if other := a.opts.clash(cmd.id, a.opts.key(cmd.id)); other != "" {
					ui.Text(c.Key("clash-"+cmd.id), "Anche «"+other+"» ha "+shownKey(a.opts.key(cmd.id))+": vale solo per una delle due.").
						FontSize(12).TextColor(pal.Negative)
				}
			}
			ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
				all := ui.Button(c, "Ripristina tutte")
				if len(a.opts.keys) == 0 {
					all.Opacity(0.4)
				} else if all.Clicked() {
					a.opts.keys = map[string]string{}
					a.savePrefs()
					a.stopCapture()
				}
				if ui.Button(c, "Chiudi").Clicked() {
					a.keysOpen = false
					a.stopCapture()
				}
			})
		})
	})
}

// captureField is where the keys of command id's new shortcut go: a field
// with the focus, reading each key before it types.
func (a *app) captureField(c *ui.Context, id string) {
	// what the keys would type goes nowhere: the field is new every frame
	var none string
	ui.TextInput(c.Key("capture-"+id), &none).Width(150).Placeholder("Premi i tasti…").
		Focus().OnTextKey(func(k ui.TextKey) bool {
		switch {
		case k.Key == ui.KeyEscape && k.Mods == 0:
			a.stopCapture()
		case k.Key == ui.KeyBackspace && k.Mods == 0:
			a.setShortcut(id, "")
		default:
			acc := accelerator(k.Key, k.Mods)
			if acc == "" {
				return true // a key that cannot be a shortcut: wait for another
			}
			a.setShortcut(id, acc)
		}
		return true
	})
}

func (a *app) startCapture(id string) {
	a.capturing = id
	a.remenu() // the menu's shortcuts off, so that the keys come here
}

func (a *app) stopCapture() {
	a.capturing = ""
	a.remenu()
}

// setShortcut gives command id its shortcut k ("" none), keeps it in
// typlorerc and puts it in the menu.
func (a *app) setShortcut(id, k string) {
	a.opts.setKey(id, k)
	a.savePrefs()
	a.stopCapture()
}
