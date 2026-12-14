package main

import (
	"fmt"
	"strings"
)

// generateGrafico renders a deterministic SVG in the same identity as the
// web interface: a spiral notebook page with rings, blue ruled lines, the
// red margin and status stickers as bars. No timestamps, so the committed
// assets/grafico.svg can be checked byte for byte.
func generateGrafico(rep Report) string {
	type bar struct {
		label string
		value int
		color string
	}
	colors := map[string]string{
		"aceita": "#16a34a", "proposta": "#d97706", "substituida": "#6b7280",
		"rejeitada": "#7c3aed", "obsoleta": "#7c3aed", "rascunho": "#2563eb",
		"desconhecido": "#b91c1c", "sem-status": "#b91c1c",
	}
	var bars []bar
	for _, sc := range rep.ByStatus {
		c := colors[sc.Status]
		if c == "" {
			c = "#475069"
		}
		bars = append(bars, bar{sc.Status, sc.Count, c})
	}
	altas, medias, baixas := 0, 0, 0
	for _, is := range rep.Issues {
		switch is.Severity {
		case "alta":
			altas++
		case "media":
			medias++
		case "baixa":
			baixas++
		}
	}
	bars = append(bars,
		bar{"achados altos", altas, "#b91c1c"},
		bar{"achados médios", medias, "#b45309"},
		bar{"achados baixos", baixas, "#5b6478"},
	)
	max := 1
	for _, b := range bars {
		if b.value > max {
			max = b.value
		}
	}

	var sb strings.Builder
	sb.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460" role="img" aria-label="Gráfico do ARA 453 Caderno">` + "\n")
	// Desk and notebook page.
	sb.WriteString(`<rect width="820" height="460" fill="#7a5c3e"/>` + "\n")
	sb.WriteString(`<rect x="36" y="20" width="752" height="420" rx="6" fill="#fdfcf4"/>` + "\n")
	for y := 52; y < 440; y += 31 {
		fmt.Fprintf(&sb, `<line x1="36" y1="%d" x2="788" y2="%d" stroke="#b9cfe8"/>`+"\n", y, y)
	}
	// Red margin and spiral rings with holes.
	sb.WriteString(`<line x1="118" y1="20" x2="118" y2="440" stroke="#d64541" stroke-opacity="0.65" stroke-width="2"/>` + "\n")
	sb.WriteString(`<line x1="123" y1="20" x2="123" y2="440" stroke="#d64541" stroke-opacity="0.4"/>` + "\n")
	for y := 52; y < 440; y += 42 {
		fmt.Fprintf(&sb, `<circle cx="94" cy="%d" r="7" fill="#7a5c3e"/>`+"\n", y)
		fmt.Fprintf(&sb, `<ellipse cx="62" cy="%d" rx="30" ry="11" fill="none" stroke="#8b95a1" stroke-width="5"/>`+"\n", y)
	}

	sb.WriteString(`<text x="146" y="72" font-family="Segoe Print, Bradley Hand, cursive" font-size="40" fill="#1e3a8a">Caderno ★ ARA 453</text>` + "\n")
	fmt.Fprintf(&sb, `<text x="148" y="102" font-family="Segoe Print, Bradley Hand, cursive" font-size="19" fill="#b91c1c">%s — %d páginas, nota %d/100, próxima %04d</text>`+"\n",
		slogan, rep.Total, rep.Score, rep.NextNumber)

	y := 148
	for _, b := range bars {
		w := b.value * 330 / max
		fmt.Fprintf(&sb, `<text x="148" y="%d" font-family="Georgia, serif" font-size="16" fill="#2b3245">%s</text>`+"\n", y, b.label)
		if w > 0 {
			fmt.Fprintf(&sb, `<rect x="330" y="%d" width="%d" height="18" rx="9" fill="%s"/>`+"\n", y-15, w, b.color)
		}
		fmt.Fprintf(&sb, `<text x="688" y="%d" font-family="Segoe Print, cursive" font-size="19" fill="#1e3a8a">%d</text>`+"\n", y, b.value)
		y += 38
	}
	// A sticker in the corner, stuck at an angle.
	sb.WriteString(`<g transform="rotate(6 690 96)">` + "\n")
	sb.WriteString(`<rect x="612" y="76" width="156" height="40" rx="20" fill="#fde68a" stroke="#d97706" stroke-width="2" stroke-dasharray="5 4"/>` + "\n")
	sb.WriteString(`<text x="690" y="103" text-anchor="middle" font-family="Segoe Print, cursive" font-size="18" fill="#713f12">conferido ★</text>` + "\n")
	sb.WriteString("</g>\n")
	fmt.Fprintf(&sb, `<text x="148" y="424" font-family="Courier New, monospace" font-size="13" fill="#5b6478">gerado pelo comando grafico · examples/ · 100%% local</text>`+"\n")
	sb.WriteString("</svg>\n")
	return sb.String()
}
