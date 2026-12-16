package main

import (
	"fmt"
	"strings"
)

// GraficoSVG: frases por fenômeno de pronúncia, byte a byte determinístico.
func GraficoSVG() string {
	cont := ContagemFenomenos()
	maior := 0
	for _, nome := range Fenomenos {
		if cont[nome] > maior {
			maior = cont[nome]
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="480" viewBox="0 0 760 480">` +
		`<defs><linearGradient id="g" x1="0" x2="1"><stop offset="0" stop-color="#9d174d"/>` +
		`<stop offset="1" stop-color="#f472b6"/></linearGradient></defs>` +
		`<rect width="760" height="480" rx="24" fill="#070a24"/>` +
		`<style>.tit{font:700 26px system-ui;fill:#fdf2f8}.rot{font:16px system-ui;fill:#fbcfe8}` +
		`.num{font:700 18px system-ui;fill:#f472b6}.sub{font:14px system-ui;fill:#f9a8d4}</style>` +
		`<text x="36" y="44" class="tit">ARA 156 · Francês Essencial</text>` +
		`<text x="36" y="68" class="sub">Frases por fenômeno de pronúncia (24 no total)</text>`)
	for i, nome := range Fenomenos {
		y := 86 + i*46
		w := 400 * cont[nome] / maior
		fmt.Fprintf(&b, `<text x="36" y="%d" class="rot">%s</text>`+
			`<rect x="190" y="%d" width="%d" height="28" rx="14" fill="url(#g)"/>`+
			`<text x="%d" y="%d" class="num">%d</text>`,
			y+19, nome, y, w, 206+w, y+19, cont[nome])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
