// ARA 156 — Francês Essencial: primeiras frases e pronúncia guiada.
// Local e privado, só biblioteca padrão, quiz/baralho determinísticos.
package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	Versao         = "1.0.0"
	Porta          = 1560
	DataReferencia = "2026-12-16"
)

type Frase struct {
	ID        int    `json:"id"`
	Frances   string `json:"frances"`
	Portugues string `json:"portugues"`
	Pronuncia string `json:"pronuncia"` // guia escrito p/ brasileiro
	Categoria string `json:"categoria"`
	Fenomeno  string `json:"fenomeno"` // o som que a frase treina
	Dica      string `json:"dica"`
}

var Categorias = []string{"cumprimentos", "rua", "restaurante", "hotel", "transporte", "emergência"}

var Frases = []Frase{
	{1, "Bonjour !", "Bom dia! / Olá!", "bon-júr", "cumprimentos", "r gutural", "O r francês vibra no fundo da garganta, como um gargarejo leve."},
	{2, "Merci beaucoup.", "Muito obrigado(a).", "mer-sí bo-cú", "cumprimentos", "ou fechado", "'ou' soa como o nosso 'u': beaucoup = bo-cú."},
	{3, "S'il vous plaît.", "Por favor.", "sil vu plé", "cumprimentos", "letras mudas", "O t final de plaît não soa; a frase termina em 'plé'."},
	{4, "Au revoir !", "Até logo!", "ô re-vuár", "cumprimentos", "oi = uá", "'oi' vira 'uá': revoir = re-vuár."},
	{5, "Où sont les toilettes ?", "Onde fica o banheiro?", "u son le tua-lét", "rua", "vogal nasal", "'sont' é nasal: o n quase não fecha, o som sai pelo nariz."},
	{6, "Combien ça coûte ?", "Quanto custa?", "com-biã sa cut", "rua", "vogal nasal", "'bien' termina nasal, parecido com 'biã'."},
	{7, "Je suis perdu(e).", "Estou perdido(a).", "je suí per-dü", "rua", "u francês", "O u de perdu: lábios de 'u', língua de 'i' — som entre os dois."},
	{8, "À gauche ou à droite ?", "À esquerda ou à direita?", "a goch u a druát", "rua", "oi = uá", "'droite' = druát; 'gauche' = goch."},
	{9, "Une table pour deux, s'il vous plaît.", "Uma mesa para dois, por favor.", "ün tábl pur dö, sil vu plé", "restaurante", "u francês", "'une' = ün, com o u francês bem curto."},
	{10, "L'addition, s'il vous plaît.", "A conta, por favor.", "la-di-si-ôn, sil vu plé", "restaurante", "vogal nasal", "'addition' termina em -ôn nasal."},
	{11, "Sans arachides, s'il vous plaît.", "Sem amendoim, por favor.", "san-za-ra-chid, sil vu plé", "restaurante", "liaison", "A liaison liga sans+arachides com som de z: san-za-ra-chid."},
	{12, "Je voudrais de l'eau.", "Eu queria água.", "je vu-dré de lô", "restaurante", "ou fechado", "'voudrais': ou = u, ais = é."},
	{13, "J'ai une réservation.", "Tenho uma reserva.", "jé ün re-zer-va-si-ôn", "hotel", "vogal nasal", "O -tion final é sempre -si-ôn nasal."},
	{14, "À quelle heure est le petit déjeuner ?", "A que horas é o café da manhã?", "a kel ör é le pe-ti de-je-né", "hotel", "eu = ö", "'heure' = ör: lábios arredondados, som entre e e o."},
	{15, "La clé ne marche pas.", "A chave não funciona.", "la clé ne march pá", "hotel", "letras mudas", "'pas' = pá: o s final é mudo."},
	{16, "Je pars demain matin.", "Vou embora amanhã de manhã.", "je par de-mã ma-tã", "hotel", "vogal nasal", "demain e matin terminam em -ã nasal."},
	{17, "Un billet pour Paris, s'il vous plaît.", "Uma passagem para Paris, por favor.", "ã bi-lhé pur Pa-rí, sil vu plé", "transporte", "vogal nasal", "'un' = ã nasal; 'billet' = bi-lhé (ll vira lh)."},
	{18, "Ce bus va au centre-ville ?", "Este ônibus vai para o centro?", "se büs va ô santr-vil", "transporte", "u francês", "'bus' = büs, com u francês — não é 'bâs' do inglês."},
	{19, "Arrêtez-vous ici, s'il vous plaît.", "Pare aqui, por favor.", "a-re-té-vu i-sí, sil vu plé", "transporte", "letras mudas", "'arrêtez' = a-re-té: o z final é mudo."},
	{20, "Je voudrais un taxi.", "Eu queria um táxi.", "je vu-dré ã tak-sí", "transporte", "vogal nasal", "'un taxi' = ã tak-sí."},
	{21, "Aidez-moi, s'il vous plaît !", "Me ajude, por favor!", "é-dê-muá, sil vu plé", "emergência", "oi = uá", "'moi' = muá."},
	{22, "Appelez une ambulance !", "Chamem uma ambulância!", "a-pe-lê ün an-bü-lans", "emergência", "vogal nasal", "'ambulance': an- nasal e -lans com s suave."},
	{23, "J'ai perdu mon passeport.", "Perdi meu passaporte.", "jé per-dü mon pas-por", "emergência", "u francês", "'perdu' de novo: per-dü."},
	{24, "Où est la pharmacie la plus proche ?", "Onde fica a farmácia mais próxima?", "u é la far-ma-sí la plü proch", "emergência", "u francês", "'plus' aqui = plü (o s soa por ser 'o mais')."},
}

// Fenômenos em ordem fixa (contagem desc) para o gráfico determinístico.
var Fenomenos = []string{"vogal nasal", "u francês", "letras mudas", "oi = uá",
	"ou fechado", "r gutural", "liaison", "eu = ö"}

func dobrar(s string) string {
	r := strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e",
		"í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")
	return r.Replace(strings.ToLower(s))
}

func Buscar(termo, categoria string) ([]Frase, error) {
	if categoria != "" {
		ok := false
		for _, c := range Categorias {
			if c == categoria {
				ok = true
			}
		}
		if !ok {
			return nil, fmt.Errorf("categoria desconhecida: %s (use %s)", categoria, strings.Join(Categorias, ", "))
		}
	}
	t := dobrar(termo)
	var out []Frase
	for _, f := range Frases {
		if categoria != "" && f.Categoria != categoria {
			continue
		}
		if t == "" || strings.Contains(dobrar(f.Frances+" "+f.Portugues+" "+f.Fenomeno), t) {
			out = append(out, f)
		}
	}
	return out, nil
}

func frasePorID(id int) (Frase, bool) {
	for _, f := range Frases {
		if f.ID == id {
			return f, true
		}
	}
	return Frase{}, false
}

type Pergunta struct {
	ID        int      `json:"id"`
	Frances   string   `json:"frances"`
	Pronuncia string   `json:"pronuncia"`
	Fenomeno  string   `json:"fenomeno"`
	Opcoes    []string `json:"opcoes"`
}

// MontarQuiz: seleção espaçada e opções giradas pelo id (determinístico).
func MontarQuiz(quantidade int) ([]Pergunta, error) {
	if quantidade < 1 || quantidade > len(Frases) {
		return nil, fmt.Errorf("quantidade deve ser 1..%d", len(Frases))
	}
	passo := len(Frases) / quantidade
	if passo < 1 {
		passo = 1
	}
	var escolhidas []Frase
	vistos := map[int]bool{}
	for idx := 0; len(escolhidas) < quantidade; idx += passo {
		f := Frases[idx%len(Frases)]
		if !vistos[f.ID] {
			vistos[f.ID] = true
			escolhidas = append(escolhidas, f)
		}
	}
	var perguntas []Pergunta
	for _, f := range escolhidas {
		var outras []string
		for _, x := range Frases {
			if x.ID != f.ID {
				outras = append(outras, x.Portugues)
			}
		}
		opcoes := []string{outras[(f.ID*3)%len(outras)], outras[(f.ID*3+7)%len(outras)],
			outras[(f.ID*3+13)%len(outras)]}
		pos := f.ID % 4
		opcoes = append(opcoes[:pos], append([]string{f.Portugues}, opcoes[pos:]...)...)
		perguntas = append(perguntas, Pergunta{f.ID, f.Frances, f.Pronuncia, f.Fenomeno, opcoes})
	}
	return perguntas, nil
}

type Detalhe struct {
	ID          int    `json:"id"`
	Frances     string `json:"frances"`
	SuaResposta string `json:"sua_resposta"`
	Correta     string `json:"correta"`
	Acertou     bool   `json:"acertou"`
	Pronuncia   string `json:"pronuncia"`
	Dica        string `json:"dica"`
}
type Resultado struct {
	Acertos    int       `json:"acertos"`
	Total      int       `json:"total"`
	Percentual int       `json:"percentual"`
	Nivel      string    `json:"nivel"`
	Revisar    []int     `json:"revisar"`
	Detalhes   []Detalhe `json:"detalhes"`
}

// Corrigir aceita respostas {id: texto da opção ou índice 0-3}.
func Corrigir(respostas map[string]interface{}, quantidade int) (Resultado, error) {
	if len(respostas) == 0 {
		return Resultado{}, fmt.Errorf("envie respostas como objeto {id: opção}")
	}
	quiz, err := MontarQuiz(quantidade)
	if err != nil {
		return Resultado{}, err
	}
	porID := map[int]Pergunta{}
	for _, p := range quiz {
		porID[p.ID] = p
	}
	ids := make([]int, 0, len(respostas))
	for chave := range respostas {
		var id int
		if _, err := fmt.Sscanf(chave, "%d", &id); err != nil {
			return Resultado{}, fmt.Errorf("id inválido: %q", chave)
		}
		ids = append(ids, id)
	}
	sort.Ints(ids)
	res := Resultado{Revisar: []int{}}
	for _, id := range ids {
		p, ok := porID[id]
		if !ok {
			return Resultado{}, fmt.Errorf("id %d não está neste quiz", id)
		}
		frase, _ := frasePorID(id)
		var dada string
		switch v := respostas[fmt.Sprint(id)].(type) {
		case string:
			dada = v
		case float64:
			i := int(v)
			if v != math.Trunc(v) || i < 0 || i >= len(p.Opcoes) {
				return Resultado{}, fmt.Errorf("índice fora das opções no id %d", id)
			}
			dada = p.Opcoes[i]
		default:
			return Resultado{}, fmt.Errorf("resposta do id %d deve ser texto ou índice", id)
		}
		acertou := dobrar(strings.TrimSpace(dada)) == dobrar(frase.Portugues)
		if acertou {
			res.Acertos++
		} else {
			res.Revisar = append(res.Revisar, id)
		}
		res.Detalhes = append(res.Detalhes, Detalhe{id, frase.Frances, dada,
			frase.Portugues, acertou, frase.Pronuncia, frase.Dica})
	}
	res.Total = len(res.Detalhes)
	res.Percentual = int(math.Round(100 * float64(res.Acertos) / float64(res.Total)))
	switch {
	case res.Percentual >= 85:
		res.Nivel = "pronto para Paris"
	case res.Percentual >= 60:
		res.Nivel = "quase lá"
	case res.Percentual >= 35:
		res.Nivel = "continue praticando"
	default:
		res.Nivel = "comece pelos cumprimentos"
	}
	return res, nil
}

// Baralho: ordem de flashcards embaralhada por semente (LCG, determinístico).
func Baralho(semente int64) []int {
	ids := make([]int, len(Frases))
	for i, f := range Frases {
		ids[i] = f.ID
	}
	estado := uint64(semente)*2654435761 + 1
	proximo := func(n int) int {
		estado = estado*6364136223846793005 + 1442695040888963407
		return int((estado >> 33) % uint64(n))
	}
	for i := len(ids) - 1; i > 0; i-- {
		j := proximo(i + 1)
		ids[i], ids[j] = ids[j], ids[i]
	}
	return ids
}

func ContagemFenomenos() map[string]int {
	cont := map[string]int{}
	for _, f := range Frases {
		cont[f.Fenomeno]++
	}
	return cont
}
