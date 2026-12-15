package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("demo: %v %v", resp, err)
	}
	resp, err = http.Get(srv.URL + "/")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("raiz: %v %v", resp, err)
	}
}

func TestAnalisarViaAPI(t *testing.T) {
	srv := httptest.NewServer(novoMux())
	defer srv.Close()
	corpo := `{"a_visitas":12000,"a_conversoes":612,"b_visitas":11980,"b_conversoes":684,"esperado_a":0.5}`
	resp, err := http.Post(srv.URL+"/api/analisar", "application/json", strings.NewReader(corpo))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("analisar: %v %v", resp, err)
	}
	resp, err = http.Post(srv.URL+"/api/analisar", "application/json",
		strings.NewReader(`{"a_visitas":10,"a_conversoes":99,"b_visitas":10,"b_conversoes":1}`))
	if err != nil || resp.StatusCode != 400 {
		t.Fatalf("analisar inválido deveria dar 400: %v %v", resp, err)
	}
}
