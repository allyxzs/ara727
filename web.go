package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type pedidoAnalise struct {
	AVisitas    int     `json:"a_visitas"`
	AConversoes int     `json:"a_conversoes"`
	BVisitas    int     `json:"b_visitas"`
	BConversoes int     `json:"b_conversoes"`
	EsperadoA   float64 `json:"esperado_a"`
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok","agente":"ara727","porta":7270}`+"\n")
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(DemoAnalise())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, `{"erro":"use POST"}`, http.StatusMethodNotAllowed)
			return
		}
		var p pedidoAnalise
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"erro":"JSON inválido"}`+"\n")
			return
		}
		if p.EsperadoA == 0 {
			p.EsperadoA = 0.5
		}
		res, err := Analisar(
			Grupo{Nome: "A", Visitas: p.AVisitas, Conversoes: p.AConversoes},
			Grupo{Nome: "B", Visitas: p.BVisitas, Conversoes: p.BConversoes},
			p.EsperadoA,
		)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"erro": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(res)
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 727 Experimentos em http://%s (Ctrl+C para parar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
