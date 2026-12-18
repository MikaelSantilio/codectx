# codectx

Um servidor de contexto de código em Go: dá a agentes de IA (como o Claude Code) as funções, os tipos e os trechos certos de um repositório Go, sem que o agente precise ler tudo com `grep`.

É um projeto de aprendizado. Estou construindo cada peça para entender como agentes de IA leem código: árvore sintática (AST), busca semântica com embeddings, MCP, tool calling e avaliação.

## Etapas

| Etapa | O que faz | Status |
|---|---|---|
| 1. Indexador com AST | Lista funções, métodos e tipos de um repositório Go, com arquivo e linha | Em andamento |
| 2. Busca semântica | Embeddings no PostgreSQL com pgvector e busca híbrida (vetor + texto) | A fazer |
| 3. MCP e agente | Servidor MCP conectado ao Claude Code e um agente próprio com tool calling | A fazer |
| 4. Evals e observabilidade | Perguntas com resposta conhecida, métricas (recall@5, acerto, tokens, tempo) e traços, rodando no CI | A fazer |

A pergunta que o projeto quer responder no fim: **o Claude Code responde melhor, gastando menos, com o codectx do que sem ele?**

## Como rodar

Requer Go 1.27 ou mais novo.

```bash
go run . caminho/para/arquivo.go
```

Hoje o indexador lê um arquivo e lista as funções com arquivo e linha. O repositório usado nos testes é o [cobra](https://github.com/spf13/cobra).

## Como é construído

Com um agente de código (Claude Code), seguindo o fluxo descrito em [`CLAUDE.md`](CLAUDE.md): especificação curta, plano, execução em passos pequenos, testes e revisão.

O núcleo (indexador, busca, laço do agente, evals) eu escrevo à mão: o agente mostra o exemplo, eu digito, rodo e faço variações sozinho. A estrutura (configuração, CI, Docker) o agente escreve e eu reviso. As decisões e o que descartei ficam em [`DECISOES.md`](DECISOES.md).
