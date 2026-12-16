package main

func Demo() map[string]interface{} {
	quiz, _ := MontarQuiz(8)
	respostas := map[string]interface{}{}
	for _, p := range quiz {
		f, _ := frasePorID(p.ID)
		respostas[itoa(p.ID)] = f.Portugues
	}
	ultima := quiz[len(quiz)-1]
	for _, o := range ultima.Opcoes {
		if o != respostas[itoa(ultima.ID)] {
			respostas[itoa(ultima.ID)] = o
			break
		}
	}
	resultado, _ := Corrigir(respostas, 8)
	categorias := map[string]int{}
	for _, f := range Frases {
		categorias[f.Categoria]++
	}
	return map[string]interface{}{
		"agente": "ara156", "nome": "Francês Essencial",
		"data_referencia": DataReferencia, "total_frases": len(Frases),
		"categorias": categorias, "fenomenos": ContagemFenomenos(),
		"frases": Frases, "quiz": quiz, "resultado_exemplo": resultado,
		"baralho_exemplo": Baralho(156)[:8],
		"nota":            "Demonstração offline com dados fixos; pronúncias são guias aproximados para brasileiros.",
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	digitos := ""
	for n > 0 {
		digitos = string(rune('0'+n%10)) + digitos
		n /= 10
	}
	return digitos
}
