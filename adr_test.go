package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func demoReport(t *testing.T) Report {
	t.Helper()
	rep, err := scanDir(filepath.Join("examples"))
	if err != nil {
		t.Fatal(err)
	}
	return rep
}

func TestDemoDeterministico(t *testing.T) {
	rep := demoReport(t)
	if rep.Total != 6 || rep.NextNumber != 7 || rep.Score != 72 {
		t.Fatalf("total=%d proximo=%d nota=%d, esperado 6/7/72", rep.Total, rep.NextNumber, rep.Score)
	}
	if len(rep.Duplicates) != 1 || rep.Duplicates[0] != 5 {
		t.Fatalf("duplicados=%v, esperado [5]", rep.Duplicates)
	}
	if len(rep.Gaps) != 1 || rep.Gaps[0] != 4 {
		t.Fatalf("lacunas=%v, esperado [4]", rep.Gaps)
	}
	want := map[string]int{"aceita": 3, "proposta": 1, "substituida": 1, "desconhecido": 1}
	for _, sc := range rep.ByStatus {
		if want[sc.Status] != sc.Count {
			t.Fatalf("status %s=%d, esperado %d", sc.Status, sc.Count, want[sc.Status])
		}
		delete(want, sc.Status)
	}
	if len(want) != 0 {
		t.Fatalf("status faltando: %v", want)
	}
	codes := map[string]int{}
	for _, is := range rep.Issues {
		codes[is.Code]++
	}
	for _, code := range []string{"numero-duplicado", "lacuna-numeracao",
		"sem-secao-consequencias", "status-desconhecido", "sem-data"} {
		if codes[code] != 1 {
			t.Fatalf("achado %s=%d, esperado 1 (todos: %v)", code, codes[code], codes)
		}
	}
	if len(rep.Issues) != 5 {
		t.Fatalf("achados=%d, esperado 5: %+v", len(rep.Issues), rep.Issues)
	}
}

func TestParseStatusELinks(t *testing.T) {
	a := parseADR("docs/adr/0002-x.md", "# ADR 0002 — X\n\n- Status: substituída por ADR 0005\n- Data: 2025-01-20\n\n## Contexto\n\na\n\n## Decisão\n\nb\n\n## Consequências\n\nc\n")
	if a.Number != 2 || a.Title != "X" || a.Status != "substituida" || a.Date != "2025-01-20" {
		t.Fatalf("parse errado: %+v", a)
	}
	if len(a.SupersededBy) != 1 || a.SupersededBy[0] != 5 || len(a.Supersedes) != 0 {
		t.Fatalf("links errados: %+v", a)
	}
	b := parseADR("0005-y.md", "# 5. Y\n\n## Status\n\nAccepted\n\nSupersedes [ADR 0002](0002-x.md).\n\n## Context\n\na\n\n## Decision\n\nb\n\n## Consequences\n\nc\n")
	if b.Status != "aceita" || len(b.Supersedes) != 1 || b.Supersedes[0] != 2 {
		t.Fatalf("parse MADR errado: %+v", b)
	}
	if len(b.Sections) != 3 {
		t.Fatalf("seções em inglês não reconhecidas: %v", b.Sections)
	}
}

func TestAuditoriaLinksQuebradosECiclo(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tmpl := func(n int, status string) string {
		return "# ADR 000" + string(rune('0'+n)) + " — T\n\n- Status: " + status +
			"\n- Data: 2025-01-01\n\n## Contexto\n\na\n\n## Decisão\n\nb\n\n## Consequências\n\nc\n"
	}
	write("0001-a.md", tmpl(1, "substituída por ADR 0002"))
	write("0002-b.md", tmpl(2, "substituída por ADR 0001"))
	write("0003-c.md", tmpl(3, "substituída"))
	write("0004-d.md", tmpl(4, "aceita")+"\nSubstituída por ADR 0099.\n")
	rep, err := scanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	codes := map[string]int{}
	for _, is := range rep.Issues {
		codes[is.Code]++
	}
	if codes["ciclo-substituicao"] == 0 {
		t.Fatalf("ciclo não detectado: %v", codes)
	}
	if codes["substituida-sem-link"] != 1 {
		t.Fatalf("substituida-sem-link=%d", codes["substituida-sem-link"])
	}
	if codes["link-inexistente"] != 1 || codes["aceita-mas-substituida"] != 1 {
		t.Fatalf("link quebrado/conflito não detectados: %v", codes)
	}
}

func TestScanPastaInexistenteEVazia(t *testing.T) {
	if _, err := scanDir(filepath.Join(t.TempDir(), "nao-existe")); err == nil {
		t.Fatal("pasta inexistente deveria dar erro")
	}
	rep, err := scanDir(t.TempDir())
	if err != nil || rep.Total != 0 || rep.NextNumber != 1 || rep.Score != 0 {
		t.Fatalf("pasta vazia: %+v err=%v", rep, err)
	}
}

func TestGerarADR(t *testing.T) {
	name, content, err := generateADR(7, NewADR{
		Title: "Usar fila para e-mails!", Status: "aceita",
		Date: "2026-12-14", Supersedes: 2, Decision: "Decidimos enfileirar.",
	})
	if err != nil {
		t.Fatal(err)
	}
	if name != "0007-usar-fila-para-e-mails.md" {
		t.Fatalf("nome=%s", name)
	}
	for _, want := range []string{"# ADR 0007 — Usar fila para e-mails!",
		"- Status: aceita", "- Data: 2026-12-14", "- Substitui: ADR 0002",
		"## Contexto e problema", "## Decisão", "Decidimos enfileirar.",
		"## Consequências", "## Alternativas consideradas"} {
		if !strings.Contains(content, want) {
			t.Fatalf("conteúdo sem %q:\n%s", want, content)
		}
	}
	// The generated page must pass its own audit cleanly (with its target).
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "0002-antiga.md"),
		[]byte("# ADR 0002 — Antiga\n\n- Status: substituída por ADR 0007\n- Data: 2025-01-01\n\n## Contexto\n\na\n\n## Decisão\n\nb\n\n## Consequências\n\nc\n"), 0o644)
	_ = os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
	rep, err := scanDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, is := range rep.Issues {
		if is.File == name {
			t.Fatalf("página gerada com achado: %+v", is)
		}
	}
	if _, _, err := generateADR(1, NewADR{Title: "  "}); err == nil {
		t.Fatal("título vazio deveria dar erro")
	}
	if _, _, err := generateADR(1, NewADR{Title: "X", Status: "talvez"}); err == nil {
		t.Fatal("status inválido deveria dar erro")
	}
	if _, _, err := generateADR(1, NewADR{Title: "X", Date: "14/12/2026"}); err == nil {
		t.Fatal("data inválida deveria dar erro")
	}
	if got := slugify("Decisão: çãõ & Ünïcode"); got != "decisao-cao-unicode" {
		t.Fatalf("slug=%s", got)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	rep := demoReport(t)
	a, b := generateGrafico(rep), generateGrafico(rep)
	if a != b {
		t.Fatal("gráfico não determinístico")
	}
	for _, want := range []string{"Caderno", "aceita", "achados altos", "nota 72/100"} {
		if !strings.Contains(a, want) {
			t.Fatalf("gráfico sem %q", want)
		}
	}
}

func TestAPI(t *testing.T) {
	srv := httptest.NewServer(newMux())
	defer srv.Close()
	check := func(method, path, body string, want int) string {
		t.Helper()
		var rdr *strings.Reader
		if body != "" {
			rdr = strings.NewReader(body)
		} else {
			rdr = strings.NewReader("")
		}
		req, _ := http.NewRequest(method, srv.URL+path, rdr)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		buf := make([]byte, 65536)
		n, _ := resp.Body.Read(buf)
		if resp.StatusCode != want {
			t.Fatalf("%s %s = %d, esperado %d: %s", method, path, resp.StatusCode, want, buf[:n])
		}
		return string(buf[:n])
	}
	if body := check("GET", "/api/saude", "", 200); !strings.Contains(body, `"ok":true`) {
		t.Fatalf("saúde: %s", body)
	}
	if body := check("GET", "/api/demo", "", 200); !strings.Contains(body, `"total":6`) {
		t.Fatalf("demo: %s", body)
	}
	check("GET", "/api/scan", "", 405)
	check("POST", "/api/demo", "{}", 405)
	check("POST", "/api/scan", `{}`, 400)
	check("POST", "/api/scan", `{invalido`, 400)
	check("POST", "/api/scan", `{"pasta":"/nao/existe/ara453"}`, 404)
	check("GET", "/api/nada", "", 404)
	check("GET", "/nada", "", 404)
	if body := check("POST", "/api/gerar", `{"titulo":"Nova decisão","data":"2026-12-14"}`, 200); !strings.Contains(body, "0001-nova-decisao.md") {
		t.Fatalf("gerar: %s", body)
	}
	check("POST", "/api/gerar", `{}`, 400)
	check("POST", "/api/gerar", `{"titulo":"X","status":"talvez"}`, 400)
	if body := check("GET", "/", "", 200); !strings.Contains(body, "Caderno") {
		t.Fatal("UI sem título")
	}
}
