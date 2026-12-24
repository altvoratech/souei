# Roteiro: pacotes Go

[← Souei](../README.md)

**Planejado.** A primeira etapa é mostrar os pacotes Go e suas dependências na aba **Pacotes** e nas consultas `inspect`, `deps` e `impact`.

1. **Registrar a referência antes de alterar o scanner.** Comparar scans do mesmo conteúdo em saídas separadas. Guardar os nomes dos pacotes JS/TS, seus arquivos, vínculos e resultados das consultas, além dos totais.
2. **Descobrir pacotes Go.** Combinar o `go.mod` mais próximo, o diretório relativo ao módulo e a declaração `package`. Por exemplo, `package auth` em `internal/auth/` no módulo `example.org/app` terá caminho `example.org/app/internal/auth`. Distinguir executáveis, bibliotecas e testes, inclusive testes externos (`auth_test`).
3. **Integrar os resultados.** Usar os imports locais já resolvidos para ligar pacotes. Identificar a linguagem no registro e no inspetor, permitir filtrar por Go ou JS/TS e tratar pacotes que compartilham uma pasta. A finalização do grafo em `internal/scan/scan.go` hoje presume que todo pacote tem `package.json`; essa etapa precisa aceitar pacotes Go.
4. **Validar antes de publicar.** Cobrir módulos aninhados, projetos mistos, exclusões de `.agents/` e `.claude/`, mapas antigos e snapshots imutáveis. Verificar `trace`, `deps` e `impact` por arquivo e confirmar que os vínculos e a composição dos pacotes JS/TS permanecem iguais.

| Projeto de referência | Resultado esperado para o conteúdo analisado em 16/12/2026 |
|---|---|
| Souei | Reconhecer 1 pacote Go na raiz: `souei` (`main`) |
| Ciel Agent | Preservar 40 pacotes JS/TS |
| Oh My Pi | Preservar 17 pacotes JS/TS |
| Editorial Manager | Preservar 3 pacotes JS/TS |

Uma etapa posterior poderá usar `go/types` para resolver chamadas entre funções de arquivos do mesmo pacote. Compartilhar um pacote, por si só, não comprova uma chamada. O suporte a pacotes Python e Rust fica para etapas independentes.
