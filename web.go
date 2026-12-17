package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const Porta = 13200

func langOf(r *http.Request) string {
	switch r.URL.Query().Get("lang") {
	case "pt", "es":
		return r.URL.Query().Get("lang")
	default:
		return "en"
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "not found"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, Pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "agente": "ara1320", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		res, err := Curate(5, Demo, langOf(r))
		if err != nil {
			writeJSON(w, 500, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	mux.HandleFunc("/api/curate", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 404, map[string]any{"ok": false, "error": "not found"})
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1_000_001))
		if err != nil || len(body) > 1_000_000 {
			writeJSON(w, 400, map[string]any{"ok": false, "error": "body too large"})
			return
		}
		res, err := CurateJSON(body, langOf(r))
		if err != nil {
			writeJSON(w, 400, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		writeJSON(w, 200, res)
	})
	return mux
}

func Serve() error {
	fmt.Printf("ARA 1320 · Antique Photography Curator at http://127.0.0.1:%d (local only)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), Handler())
}
