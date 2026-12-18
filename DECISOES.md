# Decisões

O que fiz, por quê e o que descartei, por meta.

## Etapa 1: indexador com AST

### Metas a e b: listar funções de um arquivo, com arquivo e linha
- **O que fiz:** `parser.ParseFile` + percorrer `file.Decls` procurando `*ast.FuncDecl`; posição com `fset.Position(fn.Pos())`.
- **Por quê:** a biblioteca padrão (`go/parser`, `go/ast`, `go/token`) já entende Go por completo; sem dependências.
- **Descartado:** tree-sitter (útil para várias linguagens, desnecessário só para Go) e `gopls` (servidor de linguagem completo, pesado para o começo).
