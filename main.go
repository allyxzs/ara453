// ARA 453 Caderno — gerador e auditor de ADRs (decisões arquiteturais),
// 100% local e offline, só com a biblioteca padrão do Go. Lê os arquivos
// Markdown das suas decisões, confere numeração, status e links de
// substituição, e gera a próxima página a partir de um template.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const slogan = "Cada decisão, na sua página"

func projectRoot() string {
	if r := os.Getenv("ARA453_ROOT"); r != "" {
		return r
	}
	if _, err := os.Stat(filepath.Join("examples", "docs", "adr")); err == nil {
		if wd, err := os.Getwd(); err == nil {
			return wd
		}
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		for _, cand := range []string{dir, filepath.Dir(dir)} {
			if _, err := os.Stat(filepath.Join(cand, "examples", "docs", "adr")); err == nil {
				return cand
			}
		}
	}
	wd, _ := os.Getwd()
	return wd
}

func resolveUserPath(p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	if cwd := os.Getenv("ARA453_CWD"); cwd != "" {
		cand := filepath.Join(cwd, p)
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
		// For paths that do not exist yet (novo), still anchor at the caller.
		return cand
	}
	return p
}

func printReport(rep Report) {
	fmt.Printf("ARA 453 Caderno — %s\n", slogan)
	fmt.Printf("Pasta auditada: %s\n", rep.Dir)
	fmt.Printf("ADRs encontrados: %d · próximo número livre: %04d · nota do caderno: %d/100\n",
		rep.Total, rep.NextNumber, rep.Score)
	parts := []string{}
	for _, sc := range rep.ByStatus {
		parts = append(parts, fmt.Sprintf("%s=%d", sc.Status, sc.Count))
	}
	fmt.Printf("Por status: %s\n", strings.Join(parts, " "))
	fmt.Println("\nPáginas do caderno:")
	for _, a := range rep.ADRs {
		extra := ""
		if len(a.SupersededBy) > 0 {
			extra += " → substituída por " + formatNums(a.SupersededBy)
		}
		if len(a.Supersedes) > 0 {
			extra += " → substitui " + formatNums(a.Supersedes)
		}
		fmt.Printf("  %04d [%s] %s (%s)%s\n", a.Number, statusOr(a.Status), a.Title, a.File, extra)
	}
	fmt.Printf("\nAchados da auditoria: %d\n", len(rep.Issues))
	for _, is := range rep.Issues {
		where := is.File
		if where == "" {
			where = "(sequência)"
		}
		fmt.Printf("  [%s] %s — %s: %s\n", is.Severity, is.Code, where, is.Message)
	}
	for _, w := range rep.Warnings {
		fmt.Printf("\naviso: %s\n", w)
	}
	fmt.Println("\nAuditoria 100% local: nenhum dado saiu desta máquina e nenhum arquivo foi alterado.")
}

func usage() {
	fmt.Println("ARA 453 Caderno — " + slogan)
	fmt.Println()
	fmt.Println("Uso:")
	fmt.Println("  bin/ara453 demo                  audita os ADRs de exemplo embutidos (examples/)")
	fmt.Println("  bin/ara453 scan <pasta> [--json] audita os ADRs da pasta indicada")
	fmt.Println(`  bin/ara453 novo "Título" [--pasta docs/adr] [--data AAAA-MM-DD] [--status proposta] [--substitui N]`)
	fmt.Println("                                   gera a próxima página de ADR (nunca sobrescreve)")
	fmt.Println("  bin/ara453 serve                 sobe a interface web em http://127.0.0.1:4530")
	fmt.Println("  bin/ara453 grafico [arquivo]     gera assets/grafico.svg a partir da demo")
	fmt.Println("  bin/ara453 help                  mostra esta ajuda")
}

func fail(code int, err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	os.Exit(code)
}

func cmdNovo(args []string) {
	var titleParts []string
	pasta, data, status := "docs/adr", "", "proposta"
	substitui := 0
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--pasta", "--data", "--status", "--substitui":
			if i+1 >= len(args) {
				fail(2, fmt.Errorf("falta o valor de %s", args[i]))
			}
			i++
			switch args[i-1] {
			case "--pasta":
				pasta = args[i]
			case "--data":
				data = args[i]
			case "--status":
				status = args[i]
			case "--substitui":
				n, err := strconv.Atoi(args[i])
				if err != nil || n < 1 {
					fail(2, fmt.Errorf("--substitui espera um número de ADR, recebi %q", args[i]))
				}
				substitui = n
			}
		default:
			if strings.HasPrefix(args[i], "--") {
				fail(2, fmt.Errorf("opção desconhecida: %s", args[i]))
			}
			titleParts = append(titleParts, args[i])
		}
	}
	title := strings.Join(titleParts, " ")
	if strings.TrimSpace(title) == "" {
		fail(2, fmt.Errorf(`informe o título — bin/ara453 novo "Usar fila para e-mails"`))
	}
	dir := resolveUserPath(pasta)
	next := 1
	if rep, err := scanDir(dir); err == nil {
		next = rep.NextNumber
		if substitui > 0 {
			found := false
			for _, a := range rep.ADRs {
				if a.Number == substitui {
					found = true
				}
			}
			if !found {
				fail(1, fmt.Errorf("ADR %04d não existe em %s — nada foi escrito", substitui, pasta))
			}
		}
	}
	filename, content, err := generateADR(next, NewADR{
		Title: title, Status: status, Date: data, Supersedes: substitui,
	})
	if err != nil {
		fail(2, err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		fail(1, err)
	}
	dest := filepath.Join(dir, filename)
	f, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		fail(1, fmt.Errorf("não escrevi nada: %s já existe", dest))
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		fail(1, err)
	}
	f.Close()
	fmt.Printf("Página nova no caderno: %s (ADR %04d, status %s)\n", dest, next, normalizeStatus(status))
	if substitui > 0 {
		fmt.Printf("Lembrete: marque o ADR %04d como \"substituída por ADR %04d\" para fechar o link dos dois lados.\n", substitui, next)
	}
}

func main() {
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "demo":
		rep, err := scanDir(filepath.Join(projectRoot(), "examples"))
		if err != nil {
			fail(1, err)
		}
		rep.Dir = "examples/"
		printReport(rep)
	case "scan":
		if len(args) < 2 {
			fail(2, fmt.Errorf("informe a pasta — bin/ara453 scan <pasta>"))
		}
		rep, err := scanDir(resolveUserPath(args[1]))
		if err != nil {
			fail(1, err)
		}
		if len(args) >= 3 && args[2] == "--json" {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(rep)
			return
		}
		printReport(rep)
	case "novo":
		cmdNovo(args[1:])
	case "serve":
		if err := serve(); err != nil {
			fail(1, err)
		}
	case "grafico":
		out := filepath.Join(projectRoot(), "assets", "grafico.svg")
		if len(args) >= 2 {
			out = resolveUserPath(args[1])
		}
		rep, err := scanDir(filepath.Join(projectRoot(), "examples"))
		if err != nil {
			fail(1, err)
		}
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			fail(1, err)
		}
		if err := os.WriteFile(out, []byte(generateGrafico(rep)), 0o644); err != nil {
			fail(1, err)
		}
		fmt.Println("gráfico escrito em", out)
	case "help", "-h", "--help":
		usage()
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", cmd)
		usage()
		os.Exit(2)
	}
}
