package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const porta = 11520

func handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"ok":true,"agente":"ara1152","porta":%d}`, porta)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(Demo())
	})
	mux.HandleFunc("/api/diary", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		d, err := ParseDiary(body)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error":"invalid json"}`)
			return
		}
		json.NewEncoder(w).Encode(Analyze(d))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, pagina)
	})
	return mux
}

func serve() {
	fmt.Printf("ARA 1152 at http://127.0.0.1:%d\n", porta)
	_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), handler())
}
