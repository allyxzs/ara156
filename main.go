package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const Ajuda = `ARA 156 Francês Essencial — primeiras frases e pronúncia guiada.

Uso: ara156 <comando> [opções]
  demo                       demonstração offline determinística
  frases [--categoria C] [--busca TERMO]
  quiz ARQUIVO.json          corrige respostas {"respostas": {"1": "..."}}
  baralho [--semente 156]    ordem de flashcards embaralhada (determinística)
  grafico [ARQUIVO]          gera o gráfico SVG (padrão assets/grafico.svg)
  serve [--porta 1560]       interface web em 127.0.0.1:1560
  --version / --help
Tudo local e offline; nenhum dado sai da máquina.`

func imprimirJSON(dados interface{}) {
	corpo, _ := json.MarshalIndent(dados, "", "  ")
	fmt.Println(string(corpo))
}

func executar(args []string) error {
	if len(args) == 0 {
		fmt.Println(Ajuda)
		return nil
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Println(Ajuda)
	case "--version", "version":
		fmt.Printf("ara156 %s\n", Versao)
	case "demo":
		imprimirJSON(Demo())
	case "frases":
		categoria, busca := "", ""
		for i := 1; i < len(args); i++ {
			switch args[i] {
			case "--categoria":
				i++
				if i >= len(args) {
					return fmt.Errorf("--categoria precisa de um valor")
				}
				categoria = args[i]
			case "--busca":
				i++
				if i >= len(args) {
					return fmt.Errorf("--busca precisa de um valor")
				}
				busca = args[i]
			default:
				return fmt.Errorf("opção desconhecida: %s", args[i])
			}
		}
		frases, err := Buscar(busca, categoria)
		if err != nil {
			return err
		}
		imprimirJSON(map[string]interface{}{"frases": frases})
	case "quiz":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara156 quiz ARQUIVO.json")
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			return err
		}
		var corpo struct {
			Respostas  map[string]interface{} `json:"respostas"`
			Quantidade int                    `json:"quantidade"`
		}
		if err := json.Unmarshal(conteudo, &corpo); err != nil {
			return fmt.Errorf("arquivo não é JSON válido: %w", err)
		}
		q := corpo.Quantidade
		if q == 0 {
			q = 8
		}
		resultado, err := Corrigir(corpo.Respostas, q)
		if err != nil {
			return err
		}
		imprimirJSON(resultado)
	case "baralho":
		semente := int64(156)
		for i := 1; i < len(args); i++ {
			if args[i] == "--semente" && i+1 < len(args) {
				v, err := strconv.ParseInt(args[i+1], 10, 64)
				if err != nil {
					return fmt.Errorf("semente inválida: %s", args[i+1])
				}
				semente = v
				i++
			} else {
				return fmt.Errorf("opção desconhecida: %s", args[i])
			}
		}
		imprimirJSON(map[string]interface{}{"semente": semente, "ordem": Baralho(semente)})
	case "grafico":
		caminho := "assets/grafico.svg"
		if len(args) > 1 {
			caminho = args[1]
		}
		if dir := filepath.Dir(caminho); dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return err
			}
		}
		if err := os.WriteFile(caminho, []byte(GraficoSVG()), 0o644); err != nil {
			return err
		}
		fmt.Printf("gráfico em %s\n", caminho)
	case "serve":
		porta := Porta
		for i := 1; i < len(args); i++ {
			if args[i] == "--porta" && i+1 < len(args) {
				v, err := strconv.Atoi(args[i+1])
				if err != nil {
					return fmt.Errorf("porta inválida: %s", args[i+1])
				}
				porta = v
				i++
			} else {
				return fmt.Errorf("opção desconhecida: %s", args[i])
			}
		}
		return servir(porta)
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", args[0], Ajuda)
	}
	return nil
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "erro:", strings.TrimSpace(err.Error()))
		os.Exit(1)
	}
}
