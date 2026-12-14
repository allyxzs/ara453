package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// ADR is one parsed architectural decision record.
type ADR struct {
	Number       int      `json:"numero"`
	Title        string   `json:"titulo"`
	File         string   `json:"arquivo"`
	StatusRaw    string   `json:"status_bruto"`
	Status       string   `json:"status"` // proposta|aceita|rejeitada|substituida|obsoleta|rascunho|desconhecido|""
	Date         string   `json:"data"`
	Supersedes   []int    `json:"substitui"`
	SupersededBy []int    `json:"substituida_por"`
	Sections     []string `json:"secoes"`
}

type Issue struct {
	Severity string `json:"gravidade"` // alta|media|baixa
	Code     string `json:"codigo"`
	File     string `json:"arquivo"`
	Message  string `json:"mensagem"`
}

type StatusCount struct {
	Status string `json:"status"`
	Count  int    `json:"quantidade"`
}

type Report struct {
	Dir        string        `json:"pasta"`
	Total      int           `json:"total"`
	ADRs       []ADR         `json:"adrs"`
	ByStatus   []StatusCount `json:"por_status"`
	Issues     []Issue       `json:"achados"`
	Gaps       []int         `json:"lacunas"`
	Duplicates []int         `json:"duplicados"`
	NextNumber int           `json:"proximo_numero"`
	Score      int           `json:"nota"`
	Warnings   []string      `json:"avisos"`
}

var (
	reFileNum   = regexp.MustCompile(`(?i)^(?:adr[-_ ]?)?0*(\d{1,5})(?:[-_ .]|$)`)
	reTitleNum  = regexp.MustCompile(`(?i)^(?:adr\s*)?0*(\d{1,5})\s*[:.\-—–]\s*(.+)$`)
	reStatusLn  = regexp.MustCompile(`(?im)^\s*[-*]?\s*(?:\*\*)?(?:status|estado)(?:\*\*)?\s*[:\-]\s*(.+?)\s*$`)
	reDateLn    = regexp.MustCompile(`(?im)^\s*[-*]?\s*(?:\*\*)?(?:data|date)(?:\*\*)?\s*[:\-]\s*(\d{4}-\d{2}-\d{2})`)
	reHeading   = regexp.MustCompile(`(?m)^(#{1,6})\s+(.+?)\s*$`)
	reNumRef    = regexp.MustCompile(`(?i)(?:adr\s*[-# ]?\s*0*(\d{1,5})\b|0*(\d{1,5})[-_][a-z0-9][a-z0-9\-_]*\.md)`)
	reSupBy     = regexp.MustCompile(`(?i)(substitu[ií]d[ao]\s+por|superseded\s+by|substitu[ií]da\s+por)`)
	reSup       = regexp.MustCompile(`(?i)(^|\b)(substitui|supersedes|substitui\s+o|substitui\s+a)\b`)
	reKebabFile = regexp.MustCompile(`^(?:adr-)?\d{4}-[a-z0-9]+(?:-[a-z0-9]+)*\.md$`)
)

func stripAccents(s string) string {
	repl := map[rune]rune{
		'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a', 'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
		'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i', 'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
		'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ç': 'c', 'ñ': 'n',
		'Á': 'A', 'À': 'A', 'Â': 'A', 'Ã': 'A', 'É': 'E', 'Ê': 'E', 'Í': 'I',
		'Ó': 'O', 'Ô': 'O', 'Õ': 'O', 'Ú': 'U', 'Ç': 'C',
	}
	return strings.Map(func(r rune) rune {
		if v, ok := repl[r]; ok {
			return v
		}
		return r
	}, s)
}

func normalizeStatus(raw string) string {
	s := stripAccents(strings.ToLower(strings.TrimSpace(raw)))
	// Keep only the first word/phrase before punctuation or link markup.
	s = strings.Trim(s, "*_`[]() ")
	if i := strings.IndexAny(s, ".,;("); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}
	switch {
	case strings.HasPrefix(s, "proposta"), strings.HasPrefix(s, "proposto"), strings.HasPrefix(s, "proposed"):
		return "proposta"
	case strings.HasPrefix(s, "aceita"), strings.HasPrefix(s, "aceito"), strings.HasPrefix(s, "accepted"), strings.HasPrefix(s, "aprovada"), strings.HasPrefix(s, "approved"):
		return "aceita"
	case strings.HasPrefix(s, "rejeitada"), strings.HasPrefix(s, "rejeitado"), strings.HasPrefix(s, "rejected"), strings.HasPrefix(s, "recusada"):
		return "rejeitada"
	case strings.HasPrefix(s, "substituida"), strings.HasPrefix(s, "substituido"), strings.HasPrefix(s, "superseded"):
		return "substituida"
	case strings.HasPrefix(s, "obsoleta"), strings.HasPrefix(s, "obsoleto"), strings.HasPrefix(s, "deprecated"), strings.HasPrefix(s, "descontinuada"):
		return "obsoleta"
	case strings.HasPrefix(s, "rascunho"), strings.HasPrefix(s, "draft"):
		return "rascunho"
	}
	return "desconhecido"
}

func refsInLine(line string, self int) []int {
	var out []int
	seen := map[int]bool{}
	for _, m := range reNumRef.FindAllStringSubmatch(line, -1) {
		nStr := m[1]
		if nStr == "" {
			nStr = m[2]
		}
		n, err := strconv.Atoi(nStr)
		if err == nil && n != self && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Ints(out)
	return out
}

func parseADR(rel, content string) ADR {
	base := filepath.Base(rel)
	adr := ADR{File: filepath.ToSlash(rel), Supersedes: []int{}, SupersededBy: []int{}, Sections: []string{}}
	if m := reFileNum.FindStringSubmatch(base); m != nil {
		adr.Number, _ = strconv.Atoi(m[1])
	}
	lines := strings.Split(content, "\n")
	sectionSet := map[string]bool{}
	for i, ln := range lines {
		if m := reHeading.FindStringSubmatch(ln); m != nil {
			level, text := len(m[1]), strings.TrimSpace(m[2])
			low := stripAccents(strings.ToLower(text))
			if level == 1 && adr.Title == "" {
				title := text
				if tm := reTitleNum.FindStringSubmatch(text); tm != nil {
					if adr.Number == 0 {
						adr.Number, _ = strconv.Atoi(tm[1])
					}
					title = strings.TrimSpace(tm[2])
				}
				adr.Title = title
			}
			if level >= 2 {
				switch {
				case strings.Contains(low, "contexto"), strings.Contains(low, "context"), strings.Contains(low, "problema"):
					sectionSet["contexto"] = true
				case strings.Contains(low, "decisao"), strings.Contains(low, "decision"):
					sectionSet["decisao"] = true
				case strings.Contains(low, "consequencia"), strings.Contains(low, "consequence"):
					sectionSet["consequencias"] = true
				case strings.Contains(low, "alternativa"), strings.Contains(low, "options"), strings.Contains(low, "opcoes"):
					sectionSet["alternativas"] = true
				case low == "status" || low == "estado":
					// MADR style: status is the next non-empty line.
					if adr.StatusRaw == "" {
						for j := i + 1; j < len(lines); j++ {
							if t := strings.TrimSpace(lines[j]); t != "" && !strings.HasPrefix(t, "#") {
								adr.StatusRaw = t
								break
							}
						}
					}
				}
			}
		}
		// Supersede links are read line by line so direction is not confused.
		if reSupBy.MatchString(ln) {
			adr.SupersededBy = mergeInts(adr.SupersededBy, refsInLine(ln, adr.Number))
		} else if reSup.MatchString(ln) {
			adr.Supersedes = mergeInts(adr.Supersedes, refsInLine(ln, adr.Number))
		}
	}
	if adr.StatusRaw == "" {
		if m := reStatusLn.FindStringSubmatch(content); m != nil {
			adr.StatusRaw = strings.TrimSpace(m[1])
		}
	}
	if adr.StatusRaw != "" {
		adr.Status = normalizeStatus(adr.StatusRaw)
		// "substituída por ADR 0005" written as the status itself.
		if adr.Status == "substituida" {
			adr.SupersededBy = mergeInts(adr.SupersededBy, refsInLine(adr.StatusRaw, adr.Number))
		}
	}
	if m := reDateLn.FindStringSubmatch(content); m != nil {
		adr.Date = m[1]
	}
	for _, s := range []string{"contexto", "decisao", "consequencias", "alternativas"} {
		if sectionSet[s] {
			adr.Sections = append(adr.Sections, s)
		}
	}
	return adr
}

func mergeInts(a, b []int) []int {
	seen := map[int]bool{}
	var out []int
	for _, n := range append(append([]int{}, a...), b...) {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Ints(out)
	if out == nil {
		out = []int{}
	}
	return out
}

func isADRDir(name string) bool {
	switch strings.ToLower(name) {
	case "adr", "adrs", "decisions", "decisoes", "decisões", "architecture-decisions":
		return true
	}
	return false
}

func scanDir(dir string) (Report, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return Report{}, fmt.Errorf("pasta não encontrada: %s", dir)
	}
	if !info.IsDir() {
		return Report{}, fmt.Errorf("não é uma pasta: %s", dir)
	}
	rep := Report{Dir: dir, ADRs: []ADR{}, Issues: []Issue{}, Gaps: []int{}, Duplicates: []int{}, Warnings: []string{}}
	skipDirs := map[string]bool{".git": true, "node_modules": true, "vendor": true, ".hg": true, "target": true}
	err = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			rep.Warnings = append(rep.Warnings, "não consegui ler "+path)
			return nil
		}
		if d.IsDir() {
			if path != dir && (skipDirs[d.Name()] || strings.HasPrefix(d.Name(), ".")) {
				return filepath.SkipDir
			}
			rel, _ := filepath.Rel(dir, path)
			if rel != "." && strings.Count(rel, string(filepath.Separator)) >= 5 {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		low := strings.ToLower(name)
		if !strings.HasSuffix(low, ".md") || low == "readme.md" || low == "template.md" || low == "index.md" || strings.Contains(low, "template") {
			return nil
		}
		parent := filepath.Base(filepath.Dir(path))
		if !reFileNum.MatchString(name) && !isADRDir(parent) {
			return nil
		}
		if len(rep.ADRs) >= 500 {
			return filepath.SkipAll
		}
		fi, err := d.Info()
		if err != nil || fi.Size() > 1<<20 {
			rep.Warnings = append(rep.Warnings, "arquivo grande demais, pulado: "+name)
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			rep.Warnings = append(rep.Warnings, "não consegui ler "+name)
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		rep.ADRs = append(rep.ADRs, parseADR(rel, string(data)))
		return nil
	})
	if err != nil {
		return Report{}, err
	}
	sort.Slice(rep.ADRs, func(i, j int) bool {
		if rep.ADRs[i].Number != rep.ADRs[j].Number {
			return rep.ADRs[i].Number < rep.ADRs[j].Number
		}
		return rep.ADRs[i].File < rep.ADRs[j].File
	})
	audit(&rep)
	return rep, nil
}

func audit(rep *Report) {
	rep.Total = len(rep.ADRs)
	byNum := map[int][]ADR{}
	max := 0
	statusCounts := map[string]int{}
	for _, a := range rep.ADRs {
		if a.Number > 0 {
			byNum[a.Number] = append(byNum[a.Number], a)
			if a.Number > max {
				max = a.Number
			}
		}
		st := a.Status
		if st == "" {
			st = "sem-status"
		}
		statusCounts[st]++
	}
	rep.NextNumber = max + 1
	for n := 1; n <= max; n++ {
		if _, ok := byNum[n]; !ok {
			rep.Gaps = append(rep.Gaps, n)
		}
	}
	for n, list := range byNum {
		if len(list) > 1 {
			rep.Duplicates = append(rep.Duplicates, n)
		}
	}
	sort.Ints(rep.Duplicates)
	order := []string{"aceita", "proposta", "rascunho", "substituida", "obsoleta", "rejeitada", "desconhecido", "sem-status"}
	for _, s := range order {
		if statusCounts[s] > 0 {
			rep.ByStatus = append(rep.ByStatus, StatusCount{s, statusCounts[s]})
		}
	}
	if rep.ByStatus == nil {
		rep.ByStatus = []StatusCount{}
	}

	add := func(sev, code, file, msg string) {
		rep.Issues = append(rep.Issues, Issue{sev, code, file, msg})
	}
	for _, n := range rep.Duplicates {
		files := []string{}
		for _, a := range byNum[n] {
			files = append(files, a.File)
		}
		add("alta", "numero-duplicado", files[0],
			fmt.Sprintf("ADR %04d aparece %d vezes (%s) — renumere uma delas", n, len(files), strings.Join(files, ", ")))
	}
	for _, n := range rep.Gaps {
		add("baixa", "lacuna-numeracao", "",
			fmt.Sprintf("falta o ADR %04d na sequência (lacuna ou número queimado sem registro)", n))
	}
	for _, a := range rep.ADRs {
		base := filepath.Base(a.File)
		if a.Number == 0 {
			add("alta", "sem-numero", a.File, "sem número no nome do arquivo nem no título — impossível citar esta decisão")
		} else if !reKebabFile.MatchString(base) {
			add("baixa", "nome-fora-do-padrao", a.File,
				fmt.Sprintf("nome fora do padrão NNNN-titulo-em-kebab.md: %s", base))
		}
		if a.Title == "" {
			add("media", "sem-titulo", a.File, "sem título de nível 1 (# ...) — a página está sem cabeçalho")
		}
		switch {
		case a.Status == "":
			add("alta", "sem-status", a.File, "sem linha de status (proposta/aceita/substituída/...) — ninguém sabe se vale")
		case a.Status == "desconhecido":
			add("media", "status-desconhecido", a.File,
				fmt.Sprintf("status não reconhecido: %q — use proposta, aceita, rejeitada, substituída, obsoleta ou rascunho", a.StatusRaw))
		}
		if a.Date == "" {
			add("baixa", "sem-data", a.File, "sem data (Data: AAAA-MM-DD) — decisão sem dia no caderno")
		} else if _, err := time.Parse("2006-01-02", a.Date); err != nil {
			add("media", "data-invalida", a.File, "data inválida: "+a.Date)
		}
		has := map[string]bool{}
		for _, s := range a.Sections {
			has[s] = true
		}
		for _, req := range []struct{ key, label string }{
			{"contexto", "Contexto"}, {"decisao", "Decisão"}, {"consequencias", "Consequências"},
		} {
			if !has[req.key] {
				add("media", "sem-secao-"+req.key, a.File, "falta a seção ## "+req.label)
			}
		}
		if a.Status == "substituida" && len(a.SupersededBy) == 0 {
			add("alta", "substituida-sem-link", a.File, "marcada como substituída, mas não diz por qual ADR — link quebrado na história")
		}
		if a.Status == "aceita" && len(a.SupersededBy) > 0 {
			add("alta", "aceita-mas-substituida", a.File,
				fmt.Sprintf("status aceita, mas declara substituída por %s — corrija o status", formatNums(a.SupersededBy)))
		}
		for _, n := range a.SupersededBy {
			targets, ok := byNum[n]
			if !ok {
				add("alta", "link-inexistente", a.File,
					fmt.Sprintf("diz substituída por ADR %04d, que não existe na pasta", n))
			} else if !anyADR(targets, func(t ADR) bool { return containsInt(t.Supersedes, a.Number) }) {
				add("media", "link-assimetrico", a.File,
					fmt.Sprintf("substituída por ADR %04d, mas o ADR %04d não declara que substitui esta", n, n))
			}
		}
		for _, n := range a.Supersedes {
			targets, ok := byNum[n]
			if !ok {
				add("alta", "link-inexistente", a.File,
					fmt.Sprintf("diz substituir o ADR %04d, que não existe na pasta", n))
			} else if !anyADR(targets, func(t ADR) bool {
				return t.Status == "substituida" || containsInt(t.SupersededBy, a.Number)
			}) {
				add("media", "link-assimetrico", a.File,
					fmt.Sprintf("substitui o ADR %04d, mas ele continua como %q sem apontar para cá", n, statusOr(targets[0].Status)))
			}
		}
	}
	// Cycle check on the superseded-by graph (all edges, duplicates included).
	edges := map[int][]int{}
	fileOf := map[int]string{}
	for _, a := range rep.ADRs {
		if a.Number > 0 {
			edges[a.Number] = mergeInts(edges[a.Number], a.SupersededBy)
			if _, ok := fileOf[a.Number]; !ok {
				fileOf[a.Number] = a.File
			}
		}
	}
	reportedCycle := map[int]bool{}
	var visit func(n int, stack map[int]bool)
	visit = func(n int, stack map[int]bool) {
		if stack[n] {
			if !reportedCycle[n] {
				reportedCycle[n] = true
				add("alta", "ciclo-substituicao", fileOf[n],
					fmt.Sprintf("ciclo de substituição envolvendo o ADR %04d", n))
			}
			return
		}
		stack[n] = true
		for _, nxt := range edges[n] {
			visit(nxt, stack)
		}
		delete(stack, n)
	}
	for n := range edges {
		visit(n, map[int]bool{})
	}
	sevRank := map[string]int{"alta": 0, "media": 1, "baixa": 2}
	sort.SliceStable(rep.Issues, func(i, j int) bool {
		if sevRank[rep.Issues[i].Severity] != sevRank[rep.Issues[j].Severity] {
			return sevRank[rep.Issues[i].Severity] < sevRank[rep.Issues[j].Severity]
		}
		if rep.Issues[i].File != rep.Issues[j].File {
			return rep.Issues[i].File < rep.Issues[j].File
		}
		return rep.Issues[i].Code < rep.Issues[j].Code
	})
	score := 100
	for _, is := range rep.Issues {
		switch is.Severity {
		case "alta":
			score -= 12
		case "media":
			score -= 6
		case "baixa":
			score -= 2
		}
	}
	if rep.Total == 0 {
		score = 0
	}
	if score < 0 {
		score = 0
	}
	rep.Score = score
}

func anyADR(list []ADR, pred func(ADR) bool) bool {
	for _, a := range list {
		if pred(a) {
			return true
		}
	}
	return false
}

func containsInt(list []int, n int) bool {
	for _, v := range list {
		if v == n {
			return true
		}
	}
	return false
}

func statusOr(s string) string {
	if s == "" {
		return "sem status"
	}
	return s
}

func formatNums(nums []int) string {
	parts := []string{}
	for _, n := range nums {
		parts = append(parts, fmt.Sprintf("ADR %04d", n))
	}
	return strings.Join(parts, ", ")
}

// --- Generator ---

type NewADR struct {
	Title        string
	Context      string
	Decision     string
	Consequences string
	Alternatives string
	Status       string
	Date         string
	Supersedes   int
}

func slugify(title string) string {
	s := stripAccents(strings.ToLower(strings.TrimSpace(title)))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
		} else if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 60 {
		out = strings.Trim(out[:60], "-")
	}
	if out == "" {
		out = "decisao"
	}
	return out
}

func generateADR(number int, in NewADR) (filename, content string, err error) {
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return "", "", fmt.Errorf("informe o título da decisão")
	}
	if number < 1 {
		return "", "", fmt.Errorf("número de ADR inválido: %d", number)
	}
	status := normalizeStatus(in.Status)
	if strings.TrimSpace(in.Status) == "" {
		status = "proposta"
	} else if status == "desconhecido" {
		return "", "", fmt.Errorf("status não reconhecido: %q", in.Status)
	}
	date := strings.TrimSpace(in.Date)
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	if _, err := time.Parse("2006-01-02", date); err != nil {
		return "", "", fmt.Errorf("data inválida (use AAAA-MM-DD): %q", date)
	}
	or := func(v, placeholder string) string {
		if strings.TrimSpace(v) == "" {
			return placeholder
		}
		return strings.TrimSpace(v)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# ADR %04d — %s\n\n", number, title)
	fmt.Fprintf(&b, "- Status: %s\n", status)
	fmt.Fprintf(&b, "- Data: %s\n", date)
	if in.Supersedes > 0 {
		fmt.Fprintf(&b, "- Substitui: ADR %04d\n", in.Supersedes)
	}
	b.WriteString("\n## Contexto e problema\n\n")
	b.WriteString(or(in.Context, "Qual problema ou força motiva esta decisão? O que acontece se nada for decidido?") + "\n")
	b.WriteString("\n## Decisão\n\n")
	b.WriteString(or(in.Decision, "Decidimos ... (a escolha, em uma frase verificável).") + "\n")
	b.WriteString("\n## Consequências\n\n")
	b.WriteString(or(in.Consequences, "- Positivas: ...\n- Negativas / custos aceitos: ...\n- O que fica mais difícil a partir de agora: ...") + "\n")
	b.WriteString("\n## Alternativas consideradas\n\n")
	b.WriteString(or(in.Alternatives, "- Alternativa A — descartada porque ...\n- Não fazer nada — descartado porque ...") + "\n")
	return fmt.Sprintf("%04d-%s.md", number, slugify(title)), b.String(), nil
}
