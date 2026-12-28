#!/usr/bin/env bash
# Installa TypLORE per l'utente: il programma, il launcher del menu e l'icona.
#
#   cmd/typlore/install.sh             # in ~/.local
#   PREFIX=/usr/local cmd/typlore/install.sh
#   cmd/typlore/install.sh --uninstall
#
# L'icona va nel tema hicolor come PNG, una per misura, più l'SVG.
set -euo pipefail

here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
root="$(cd "$here/../.." && pwd)"
prefix="${PREFIX:-$HOME/.local}"
bin="$prefix/bin/typlore"
desktop="$prefix/share/applications/typlore.desktop"
icons="$prefix/share/icons/hicolor"
sizes=(16 22 24 32 48 64 128 256 512)

refresh() {
	command -v update-desktop-database >/dev/null && update-desktop-database -q "$prefix/share/applications" || true
	command -v gtk-update-icon-cache >/dev/null && [ -f "$icons/index.theme" ] && gtk-update-icon-cache -q -t "$icons" || true
	command -v kbuildsycoca6 >/dev/null && kbuildsycoca6 >/dev/null 2>&1 || true
}

if [ "${1:-}" = "--uninstall" ]; then
	rm -f "$bin" "$desktop" "$icons/scalable/apps/typlore.svg"
	for n in "${sizes[@]}"; do rm -f "$icons/${n}x${n}/apps/typlore.png"; done
	refresh
	echo "Rimosso TypLORE da $prefix (la wiki in ~/Documenti/TypLORE resta)"
	exit 0
fi

echo "Compilo in $bin"
mkdir -p "$(dirname "$bin")"
# con il go.work della cartella, se c'è: la copia locale di libchiyuki
(cd "$root" && go build -trimpath -o "$bin" ./cmd/typlore)

echo "Launcher in $desktop"
mkdir -p "$(dirname "$desktop")"
# Exec con il percorso completo: il menu lo trova anche se $prefix/bin non è nel PATH della sessione.
sed "s|^Exec=typlore|Exec=$bin|" "$here/typlore.desktop" >"$desktop"
command -v desktop-file-validate >/dev/null && desktop-file-validate "$desktop"

echo "Icone in $icons"
mkdir -p "$icons/scalable/apps"
cp "$here/icons/typlore-app.svg" "$icons/scalable/apps/typlore.svg"
for n in "${sizes[@]}"; do
	dir="$icons/${n}x${n}/apps"
	mkdir -p "$dir"
	if command -v magick >/dev/null; then
		magick -background none -density 384 "$here/icons/typlore-app.svg" -resize "${n}x${n}" "$dir/typlore.png"
	else
		cp "$here/icons/typlore-256.png" "$dir/typlore.png" # una misura sola, scalata dal menu
	fi
done

if ! command -v typst >/dev/null && [ ! -x /home/linuxbrew/.linuxbrew/bin/typst ] && [ ! -x "$HOME/.cargo/bin/typst" ]; then
	echo "Attenzione: il programma typst non c'è. Installalo (brew install typst) o indica dov'è con TYPLORE_TYPST."
fi

refresh
echo "Fatto: TypLORE è nel menu, in Ufficio."
