<p align="center"><img src="assets/demo.gif" alt="ARA 156 Francês Essencial em ação" width="880"></p>

<p align="center"><img src="assets/logo.svg" alt="Logo do ARA 156" width="96"></p>

# ARA 156 · Francês Essencial

> **Bonjour se lê /bon-júr/ — e agora você sabe por quê.**

Agente local e privado da família ARA (Fundamentos & Aprendizado) com as
primeiras frases em francês e **pronúncia guiada** escrita para brasileiros.
Cada frase diz qual fenômeno ela treina — vogal nasal, o famoso *u* francês,
*oi* que vira “uá”, letras mudas, liaison — com uma dica curta e direta.
Flashcards que viram, baralho embaralhável por semente e quiz de significados
corrigido na hora, tudo offline e só com a biblioteca padrão do Go.

![Interface do ARA 156](assets/print.png)

## O que ele faz

- **24 frases curadas** em 6 categorias (cumprimentos, rua, restaurante,
  hotel, transporte, emergência).
- **Pronúncia guiada** em cada frase: *L'addition* → /la-di-si-ôn/.
- **8 fenômenos de pronúncia** mapeados; a vogal nasal lidera com 8 frases.
- **Flashcards** na interface web e **baralho determinístico por semente**
  (`baralho --semente 7` sempre embaralha igual).
- **Quiz** de 8 perguntas com placar, percentual, nível (“pronto para
  Paris”…) e ids para revisar — a revisão traz pronúncia e dica.
- **Busca sem acento** e filtro por categoria.
- **Gráfico SVG** gerado pelo próprio código, byte a byte determinístico.

![Frases por fenômeno](assets/grafico.svg)

## Exemplo conferido (demo)

`./bin/ara156 demo` roda offline com dados fixos (data de referência
2026-12-16). Trecho real da saída:

```json
{
  "agente": "ara156",
  "total_frases": 24,
  "fenomenos": {
    "eu = ö": 1,
    "letras mudas": 3,
    "liaison": 1,
    "oi = uá": 3,
    "ou fechado": 2,
    "r gutural": 1,
    "u francês": 5,
    "vogal nasal": 8
  },
  "frase_exemplo": {
    "id": 10,
    "frances": "L'addition, s'il vous plaît.",
    "portugues": "A conta, por favor.",
    "pronuncia": "la-di-si-ôn, sil vu plé",
    "categoria": "restaurante",
    "fenomeno": "vogal nasal",
    "dica": "'addition' termina em -ôn nasal."
  },
  "resultado_exemplo": {
    "acertos": 7,
    "total": 8,
    "percentual": 88,
    "nivel": "pronto para Paris",
    "revisar": [
      22
    ]
  }
}
```

## Como rodar

Requer Go 1.22+ (zero dependências; o lançador compila na primeira chamada).

```sh
./bin/ara156 demo                             # demonstração offline
./bin/ara156 frases --categoria restaurante   # frases de uma categoria
./bin/ara156 frases --busca farmacia          # busca sem acento
./bin/ara156 quiz exemplo/quiz-exemplo.json   # corrige o quiz do exemplo
./bin/ara156 baralho --semente 156            # ordem dos flashcards
./bin/ara156 grafico assets/grafico.svg       # regenera o gráfico
./bin/ara156 serve                            # web em http://127.0.0.1:1560
make check                                    # vet + testes + gráfico + demo + quiz
```

O arquivo do quiz é um JSON simples:
`{"respostas": {"1": "Bom dia! / Olá!"}}` (id → texto da opção, ou índice 0–3).

## API local

Servidor apenas em `127.0.0.1:1560`:

| Rota | Descrição |
|---|---|
| `GET /` | interface web (flashcards + quiz) |
| `GET /api/health` | `{"ok": true, "agente": "ara156", "porta": 1560}` |
| `GET /api/demo` | frases, fenômenos, quiz, baralho e resultado de exemplo |
| `GET /api/frases` | as 24 frases |
| `POST /api/quiz` | `{"respostas": {...}}` → placar e revisão |

## Testes

```sh
go vet ./... && go test ./... -count=1
```

Cobrem os dados e pronúncias conferidas, contagem de fenômenos, busca sem
acento, quiz determinístico, correção por texto e índice, baralho por
semente, demo/gráfico byte a byte, o exemplo do repositório e o servidor
(health/demo/página/POST/404).

## Privacidade

Local e privado por desenho: sem rede externa, sem CDN, sem telemetria, sem
conta. O servidor escuta só em `127.0.0.1`. As pronúncias são guias escritos
aproximados para ajudar a ser entendido — não substituem ouvir falantes
nativos nem um curso de francês.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
