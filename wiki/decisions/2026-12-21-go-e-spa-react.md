---
title: "Backend em Go e front-end como SPA React estática"
type: decision
status: active
tags: [decisao, integracoes]
sources: [raw/2026-12-21-go-e-frontend-leve.md]
related: [2026-12-21-hospedar-em-ec2, 2026-12-21-template-de-cv-no-mcp, scaffold-projeto]
supersedes: ""
created: 2026-12-21
updated: 2026-12-21
---

# Backend em Go e front-end como SPA React estática

## Contexto
O hub roda 24/7 na menor máquina possível ([[2026-12-21-hospedar-em-ec2]]). O núcleo é uma API e um servidor MCP; o front-end é secundário. Compilar o PDF no navegador já tirou o Typst do servidor.

## Decisão
- **Backend em Go:** um único binário estático, sem runtime; API e MCP no mesmo processo; consumo de memória na casa das dezenas de MiB (estimativa a medir). Existe SDK oficial de MCP para Go (`github.com/modelcontextprotocol/go-sdk`); a API dele ainda muda rápido, então fixar a versão e conferir a documentação ao implementar ([releases](https://github.com/modelcontextprotocol/go-sdk/releases)).
- **Front-end: React com Vite, como SPA estática** (somente arquivos prontos, servidos pelo próprio binário Go via `embed` ou pelo Caddy). **Sem Next.js nem renderização no servidor**, que exigiriam um processo Node rodando. Como o front-end é só arquivo estático, a escolha do framework **não gasta memória do servidor**; pesa só no tamanho do pacote baixado pelo navegador.
- O compilador de Typst (typst.ts, ordem de 13 MB) é carregado só na tela de pré-visualização do CV (carregamento sob demanda). Ele domina o peso do pacote, então trocar React por algo menor muda pouco.
- Alternativa de pacote ainda menor, se um dia incomodar: Preact (compatível com React) no lugar do React.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| NestJS (Node) | Processo Node residente (~100 MiB ou mais); o usuário o conhece, mas a prioridade é memória |
| Python | Mais memória e dependência de interpretador |
| Rust | Tão leve quanto Go, porém mais lento de desenvolver e com menos suporte pronto a MCP |
| Next.js, Angular | Next exige servidor Node; Angular tem pacote maior sem ganho aqui |
| HTMX com templates Go | O mais leve, mas a tela de CV precisa de JavaScript e WebAssembly de qualquer forma |

## Consequências
- ✅ Cabe com folga na t4g.micro; deploy é copiar um binário. ⚠️ O usuário aprende Go no projeto. ⚠️ O SDK de MCP em Go é jovem e muda; fixar a versão.

## Estado real (2026-12-21)
Scaffold entregue ([[scaffold-projeto]]): SDK `github.com/modelcontextprotocol/go-sdk` v1.9.1 fixado, SPA embutida com `embed`, ~14 MiB de RSS em repouso.

## Origem
- Conversa de 2026-12-21.
