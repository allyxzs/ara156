package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func responderJSON(w http.ResponseWriter, codigo int, dados interface{}) {
	corpo, _ := json.Marshal(dados)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	w.Write(corpo)
}

func novoHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			responderJSON(w, 404, map[string]string{"erro": "rota não encontrada"})
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, Pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, 200, map[string]interface{}{
			"ok": true, "agente": "ara156", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/frases", func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, 200, map[string]interface{}{"frases": Frases})
	})
	mux.HandleFunc("/api/quiz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			responderJSON(w, 405, map[string]string{"erro": "use POST"})
			return
		}
		var corpo struct {
			Respostas  map[string]interface{} `json:"respostas"`
			Quantidade int                    `json:"quantidade"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&corpo); err != nil {
			responderJSON(w, 400, map[string]string{"erro": "corpo não é JSON válido"})
			return
		}
		q := corpo.Quantidade
		if q == 0 {
			q = 8
		}
		resultado, err := Corrigir(corpo.Respostas, q)
		if err != nil {
			responderJSON(w, 400, map[string]string{"erro": err.Error()})
			return
		}
		responderJSON(w, 200, resultado)
	})
	return mux
}

func servir(porta int) error {
	fmt.Printf("ARA 156 Francês Essencial em http://127.0.0.1:%d (Ctrl+C para parar)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), novoHandler())
}
