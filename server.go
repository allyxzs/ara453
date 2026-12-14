package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"erro": msg})
}

func decodeBody(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || len(strings.TrimSpace(string(body))) == 0 {
		writeErr(w, http.StatusBadRequest, "corpo JSON vazio ou ilegível")
		return false
	}
	if err := json.Unmarshal(body, v); err != nil {
		writeErr(w, http.StatusBadRequest, "JSON inválido: "+err.Error())
		return false
	}
	return true
}

func newMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeErr(w, http.StatusNotFound, "rota não encontrada: "+r.URL.Path)
			return
		}
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "use GET nesta rota")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, indexHTML)
	})
	mux.HandleFunc("/api/saude", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "use GET nesta rota")
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "app": "ARA 453 Caderno", "slogan": slogan, "porta": 4530,
		})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeErr(w, http.StatusMethodNotAllowed, "use GET nesta rota")
			return
		}
		rep, err := scanDir(filepath.Join(projectRoot(), "examples"))
		if err != nil {
			writeErr(w, http.StatusInternalServerError, err.Error())
			return
		}
		rep.Dir = "examples/"
		writeJSON(w, http.StatusOK, rep)
	})
	mux.HandleFunc("/api/scan", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "use POST nesta rota")
			return
		}
		var in struct {
			Pasta string `json:"pasta"`
		}
		if !decodeBody(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Pasta) == "" {
			writeErr(w, http.StatusBadRequest, "informe o campo \"pasta\"")
			return
		}
		rep, err := scanDir(resolveUserPath(strings.TrimSpace(in.Pasta)))
		if err != nil {
			writeErr(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, rep)
	})
	// /api/gerar only previews the new page: it never writes to disk.
	// Writing is the explicit CLI step (bin/ara453 novo).
	mux.HandleFunc("/api/gerar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "use POST nesta rota")
			return
		}
		var in struct {
			Pasta         string `json:"pasta"`
			Titulo        string `json:"titulo"`
			Contexto      string `json:"contexto"`
			Decisao       string `json:"decisao"`
			Consequencias string `json:"consequencias"`
			Alternativas  string `json:"alternativas"`
			Status        string `json:"status"`
			Data          string `json:"data"`
			Substitui     int    `json:"substitui"`
		}
		if !decodeBody(w, r, &in) {
			return
		}
		if strings.TrimSpace(in.Titulo) == "" {
			writeErr(w, http.StatusBadRequest, "informe o campo \"titulo\"")
			return
		}
		next := 1
		if strings.TrimSpace(in.Pasta) != "" {
			rep, err := scanDir(resolveUserPath(strings.TrimSpace(in.Pasta)))
			if err != nil {
				writeErr(w, http.StatusNotFound, err.Error())
				return
			}
			next = rep.NextNumber
			if in.Substitui > 0 {
				found := false
				for _, a := range rep.ADRs {
					if a.Number == in.Substitui {
						found = true
					}
				}
				if !found {
					writeErr(w, http.StatusBadRequest,
						fmt.Sprintf("ADR %04d não existe nessa pasta", in.Substitui))
					return
				}
			}
		}
		filename, content, err := generateADR(next, NewADR{
			Title: in.Titulo, Context: in.Contexto, Decision: in.Decisao,
			Consequences: in.Consequencias, Alternatives: in.Alternativas,
			Status: in.Status, Date: in.Data, Supersedes: in.Substitui,
		})
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"numero": next, "arquivo": filename, "conteudo": content,
			"aviso": "prévia apenas — nada foi escrito; grave com bin/ara453 novo ou salve o conteúdo",
		})
	})
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeErr(w, http.StatusNotFound, "rota não encontrada: "+r.URL.Path)
	})
	return mux
}

func serve() error {
	addr := "127.0.0.1:4530"
	fmt.Printf("ARA 453 Caderno — %s\nInterface em http://%s (só nesta máquina, Ctrl+C para parar)\n", slogan, addr)
	return http.ListenAndServe(addr, newMux())
}
