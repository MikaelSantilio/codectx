# codectx: projeto de aprendizado

Estou construindo um servidor de contexto de código em Go para **aprender** como agentes de IA entendem código: AST, RAG com embeddings, tool calling, MCP, execução segura e evals. O objetivo principal é aprender, não terminar rápido. Responda em português; termos técnicos podem ficar em inglês.

## Etapas
1. Indexador com AST: listar funções, métodos e tipos de um repositório Go, com arquivo e linha. **(etapa atual)**
2. Busca semântica: embeddings no PostgreSQL com pgvector e busca híbrida.
3. Servidor MCP e agente próprio com tool calling direto e execução segura.
4. Evals e observabilidade, rodando no CI.

Repositório alvo para os testes: `~/projects/codectx-alvos/cobra`.

## Comandos
- Testes: `go test -race ./...`
- Checagem: `go vet ./...`
- Formatação: `gofmt -w .` (um hook já roda depois de cada edição sua em arquivo `.go`)
- Rodar: `go run . <arquivo.go>`

Uma tarefa só está pronta quando testes e `go vet` passam. Mostre a saída dos comandos, não só "passou".

## Fluxo de trabalho (por meta)
1. **Especificar:** me entreviste com uma pergunta por vez e escreva `specs/<NN-meta>/spec.md` curto: o que faz, o que não faz, critério de pronto e como testar.
2. **Planejar:** quebre a meta em tarefas pequenas em `specs/<NN-meta>/plan.md`. Eu reviso e corto antes de qualquer código. Se a execução sair errada, volte ao plano e corrija ele em vez de remendar o código.
3. **Executar** no modo da tarefa:
   - **Núcleo** (indexador AST, RAG, laço do agente, tool calling, execução segura, evals): modo exemplo resolvido + variação (abaixo). Você **não** edita esses arquivos; eu digito.
   - **Estrutura** (flags do CLI, Dockerfile, CI, migrations, OpenTelemetry, configuração): pode escrever direto e explicar em poucas linhas; eu reviso o diff.
4. **Verificar:** testes table-driven junto do código; `go test -race ./...` e `go vet ./...`. Se um teste precisar mudar, diga por quê antes de mudar: nunca enfraqueça um teste para ele passar.
5. **Commit:** um por tarefa, mensagem dizendo o porquê. Código do núcleo, eu mesmo commito. Estrutura, você commita só com o meu OK.
6. **Revisar:** ao fim da meta, revise o diff inteiro como um sênior (de preferência num subagente revisor, sessão limpa).
7. **Registrar:** sugira a entrada do `DECISOES.md` (o que fiz, por quê, o que descartei) e, se o mesmo erro aconteceu duas vezes, uma regra nova para este arquivo.

## Modo exemplo resolvido + variação (núcleo)
Quero velocidade. Não me faça ler documentação inteira nem descobrir sozinho o que já existe pronto.
1. **Mostre o código em pedaços pequenos** (10 a 20 linhas), na ordem em que eu devo construir, explicando o que cada parte faz e por quê. Nunca o arquivo inteiro de uma vez.
2. Eu digito, rodo e pergunto. Responda as dúvidas de forma direta.
3. **Depois de cada pedaço importante, proponha uma variação curta** para eu fazer sozinho (ex.: "agora liste também os tipos"). Dê no máximo uma dica se eu travar.
4. **Revise a minha variação** como um sênior: Go idiomático, erros, casos de borda e testes que faltam.
5. Indique um link da documentação só quando for útil para a dúvida do momento.

Se eu escrever "modo desafio", volte ao modo antigo: conceito e dicas em níveis, sem mostrar código.

## Outras regras
- Nenhum código ou dado de empresas onde trabalhei. Use só repositórios públicos.
- Commits sem a linha `Co-Authored-By` (nem outra atribuição a IA na mensagem): o autor é sempre eu.
- Acrescente regras a este arquivo só depois que o mesmo erro se repetir; mantenha-o curto.
