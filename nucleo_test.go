package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDadosCompletos(t *testing.T) {
	if len(Frases) != 24 {
		t.Fatalf("esperava 24 frases, veio %d", len(Frases))
	}
	ids := map[int]bool{}
	for _, f := range Frases {
		if ids[f.ID] || f.Frances == "" || f.Pronuncia == "" || f.Fenomeno == "" || f.Dica == "" {
			t.Fatalf("frase incompleta ou id repetido: %+v", f)
		}
		ids[f.ID] = true
	}
	for _, c := range Categorias {
		frases, err := Buscar("", c)
		if err != nil || len(frases) != 4 {
			t.Fatalf("categoria %s: %d frases, err=%v", c, len(frases), err)
		}
	}
}
func TestPronunciasConferidas(t *testing.T) {
	esperado := map[int]string{1: "bon-júr", 3: "sil vu plé", 10: "la-di-si-ôn, sil vu plé",
		11: "san-za-ra-chid, sil vu plé"}
	for id, pr := range esperado {
		f, _ := frasePorID(id)
		if f.Pronuncia != pr {
			t.Errorf("id %d: pronúncia %q, esperava %q", id, f.Pronuncia, pr)
		}
	}
}
func TestFenomenosContagem(t *testing.T) {
	cont := ContagemFenomenos()
	if cont["vogal nasal"] != 8 || cont["u francês"] != 5 || cont["liaison"] != 1 {
		t.Fatalf("contagem inesperada: %v", cont)
	}
	total := 0
	for _, n := range cont {
		total += n
	}
	if total != 24 {
		t.Fatalf("total %d", total)
	}
}
func TestBuscaSemAcento(t *testing.T) {
	frases, _ := Buscar("farmacia", "")
	achou := false
	for _, f := range frases {
		if f.ID == 24 {
			achou = true
		}
	}
	if !achou {
		t.Fatalf("busca farmacia não achou o id 24: %v", frases)
	}
	if _, err := Buscar("", "praia"); err == nil {
		t.Fatal("categoria inválida deveria dar erro")
	}
}
func TestQuizDeterministico(t *testing.T) {
	q1, _ := MontarQuiz(8)
	q2, _ := MontarQuiz(8)
	ids := []int{}
	for i, p := range q1 {
		ids = append(ids, p.ID)
		if strings.Join(p.Opcoes, "|") != strings.Join(q2[i].Opcoes, "|") {
			t.Fatal("quiz não determinístico")
		}
		f, _ := frasePorID(p.ID)
		contem := false
		for _, o := range p.Opcoes {
			if o == f.Portugues {
				contem = true
			}
		}
		if !contem || len(p.Opcoes) != 4 {
			t.Fatalf("opções do id %d: %v", p.ID, p.Opcoes)
		}
	}
	if strings.Join(func() []string {
		s := []string{}
		for _, id := range ids {
			s = append(s, itoa(id))
		}
		return s
	}(), ",") != "1,4,7,10,13,16,19,22" {
		t.Fatalf("ids do quiz: %v", ids)
	}
}
func TestCorrigirTextoEIndice(t *testing.T) {
	quiz, _ := MontarQuiz(8)
	resp := map[string]interface{}{}
	for _, p := range quiz {
		f, _ := frasePorID(p.ID)
		resp[itoa(p.ID)] = f.Portugues
	}
	r, err := Corrigir(resp, 8)
	if err != nil || r.Acertos != 8 || r.Percentual != 100 {
		t.Fatalf("correção total: %+v err=%v", r, err)
	}
	indice := 0
	for i, o := range quiz[0].Opcoes {
		f, _ := frasePorID(quiz[0].ID)
		if o == f.Portugues {
			indice = i
		}
	}
	r2, _ := Corrigir(map[string]interface{}{"1": float64(indice)}, 8)
	if r2.Acertos != 1 {
		t.Fatalf("correção por índice: %+v", r2)
	}
}
func TestCorrigirErros(t *testing.T) {
	if _, err := Corrigir(map[string]interface{}{}, 8); err == nil {
		t.Fatal("respostas vazias deveriam dar erro")
	}
	if _, err := Corrigir(map[string]interface{}{"999": "x"}, 8); err == nil {
		t.Fatal("id fora do quiz deveria dar erro")
	}
	if _, err := Corrigir(map[string]interface{}{"1": float64(9)}, 8); err == nil {
		t.Fatal("índice fora deveria dar erro")
	}
}
func TestBaralhoDeterministico(t *testing.T) {
	b1, b2 := Baralho(156), Baralho(156)
	if len(b1) != 24 || strings.Join(intsParaTexto(b1), ",") != strings.Join(intsParaTexto(b2), ",") {
		t.Fatal("baralho não determinístico ou incompleto")
	}
	vistos := map[int]bool{}
	for _, id := range b1 {
		vistos[id] = true
	}
	if len(vistos) != 24 {
		t.Fatal("baralho com repetição")
	}
	if strings.Join(intsParaTexto(Baralho(7)), ",") == strings.Join(intsParaTexto(b1), ",") {
		t.Fatal("sementes diferentes deveriam embaralhar diferente")
	}
}
func intsParaTexto(ns []int) []string {
	out := []string{}
	for _, n := range ns {
		out = append(out, itoa(n))
	}
	return out
}
func TestDemoEGraficoDeterministicos(t *testing.T) {
	d1, _ := json.Marshal(Demo())
	d2, _ := json.Marshal(Demo())
	if string(d1) != string(d2) {
		t.Fatal("demo não determinística")
	}
	if !strings.Contains(string(d1), `"acertos":7`) {
		t.Fatalf("demo sem o placar esperado: %s", d1)
	}
	g := GraficoSVG()
	if g != GraficoSVG() || !strings.Contains(g, "Francês Essencial") || !strings.Contains(g, "#f472b6") {
		t.Fatal("gráfico inesperado")
	}
}
func TestExemploDoRepo(t *testing.T) {
	conteudo, err := os.ReadFile("exemplo/quiz-exemplo.json")
	if err != nil {
		t.Fatal(err)
	}
	var corpo struct {
		Respostas  map[string]interface{} `json:"respostas"`
		Quantidade int                    `json:"quantidade"`
	}
	if err := json.Unmarshal(conteudo, &corpo); err != nil {
		t.Fatal(err)
	}
	r, err := Corrigir(corpo.Respostas, corpo.Quantidade)
	if err != nil || r.Acertos != 7 || r.Total != 8 || len(r.Revisar) != 1 || r.Revisar[0] != 19 {
		t.Fatalf("exemplo: %+v err=%v", r, err)
	}
}
