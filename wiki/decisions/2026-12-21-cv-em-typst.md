---
title: "Gerar o CV em Typst com verificação de extração de texto"
type: decision
status: active
tags: [decisao, vagas]
sources: [raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: [pipeline-de-vagas, regras-de-publicacao, my-job-search]
supersedes: ""
created: 2026-12-21
updated: 2026-12-21
---

# Gerar o CV em Typst com verificação de extração de texto

## Contexto
O usuário quer o melhor resultado possível em ATS. A pesquisa não achou teste independente que compare Typst e LaTeX contra ATS reais; os dois geram PDF com camada de texto. O que mais pesa é layout (colunas, tabelas, caixas de texto), fonte e ligaduras.

## Decisão
CV em **Typst**: coluna única, fonte padrão, seções com nomes convencionais, PDF com tags. Todo PDF compilado passa por verificação com `pdftotext` (ordem correta, sem caracteres quebrados). O hub compila na hora e guarda só os dados ([[2026-12-21-template-de-cv-no-mcp]]). Um teste comparativo com LaTeX confirma a escolha (task [[cv-typst-ats]]).

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| LaTeX (formato atual do my-job-search) | Ligaduras e codificação de fonte exigem ajuste manual; instalação pesada; compilação lenta |

## Consequências
- ✅ Binário único, compilação rápida, fácil de rodar em qualquer ambiente do Claude. ⚠️ Falta adaptar ou substituir a geração do my-job-search, que usa LaTeX. ⚠️ A escolha é revista se o teste comparativo mostrar o contrário.

## Resultado do teste comparativo com LaTeX (2026-12-21)
Mesmo currículo, extraído com `pdftotext` (poppler):
| Critério | Typst (template v1) | LaTeX (`article`, pdflatex) |
|---|---|---|
| Acentos e ligaduras (fi, fl, ffi) | ✅ extrai "ineficiência", "fluxo", "office" corretamente | ✅ só com `\usepackage[T1]{fontenc}`; **sem ele** a extração vira "Fictı́cia" (ı + acento solto), o que quebra a busca por palavra-chave |
| PDF com tags (estrutura de acessibilidade) | ✅ por padrão; também compila com `--pdf-standard ua-1` | ❌ sem `StructTreeRoot` |
| Fontes | OpenType embutidas, sem configuração | Type 1; exige pacotes (`fontenc`, `cmap`) para o texto sair certo |
| Compilação (currículo de 1 página, medida local) | ~0,02 s, binário único | ~0,1 s, exige distribuição TeX instalada (e faltou o pacote `babel` de português no ambiente de teste) |
**Conclusão:** a escolha por Typst se confirma. A armadilha do LaTeX é silenciosa (o PDF parece certo e a triagem lê errado), o que reforça a escolha.

## Origem
- Conversa de 2026-12-21.
