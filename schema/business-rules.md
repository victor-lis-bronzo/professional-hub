---
title: Regras da camada de negócio
type: schema
updated: 2026-12-21
---

# Regras da camada de negócio — Professional Hub

> Regras para tudo em `wiki/business/`. Público: quem não é técnico. Se uma pessoa de negócio não entende a frase, a frase está errada.
> Base: modelo do RWS, adaptado ao pt-BR. Mudanças só com aprovação do usuário (`/schema:*`).

## 1. Estrutura
| Página | Caminho | `type` |
|---|---|---|
| Catálogo (porta de entrada) | `wiki/business/catalog.md` | `business-catalog` |
| Glossário | `wiki/business/glossary.md` | `glossary` |
| Ator | `wiki/business/actors/<slug>.md` | `actor` |
| Processo | `wiki/business/processes/<slug>.md` | `process` |
| Regra de negócio | `wiki/business/rules/br-###-<slug>.md` | `business-rule` |
| Requisito | `wiki/business/requirements/req-###-<slug>.md` | `requirement` |
| Política | `wiki/business/policies/<slug>.md` | `policy` |

Toda página de negócio aparece em `wiki/index.md` (seção Business) e toda regra e requisito aparece nas tabelas do catálogo. As operações vão para `wiki/log.md` como `grill-business`.

## 2. Linguagem

### BIZ-L1 — 100% linguagem de negócio
- **Regra:** as páginas descrevem o **quê** e o **porquê**, nunca **como** o sistema faz.
- **Exemplo:** ✅ "O agente não pode apagar vagas em definitivo." ❌ "A rota de exclusão retorna 403 sem confirmação."

### BIZ-L2 — Termos proibidos
Não usar (nem em exemplos ou tabelas):

| Categoria | Termos proibidos |
|---|---|
| Integração | endpoint, API, requisição, payload, JSON, XML, webhook, HTTP, token, MCP |
| Dados | banco de dados, tabela (de armazenamento), coluna, campo (sentido técnico), registro (sentido técnico), consulta, SQL, chave estrangeira, identificador técnico |
| Arquitetura | microsserviço, serviço (sentido técnico), backend, frontend, servidor, fila, cache, cron, processo em segundo plano |
| Interface | componente, tela, botão, modal, formulário (de interface), front-end |
| Entrega | deploy, build, pipeline, ambiente (dev ou produção), versão do sistema, branch |
| Código | função, método, classe, variável, booleano, nulo, flag, script |

**Permitido:** "tabela de decisão", "registrar" em sentido de negócio, "currículo", "arquivo do currículo".
Na dúvida, troque pelo ato de negócio equivalente: "gravar no banco" vira "registrar"; "a API valida" vira "a regra exige".

### BIZ-L3 — Sempre os termos do glossário
- **Regra:** todo substantivo de negócio usado em regra, requisito ou processo existe no glossário, com a mesma grafia. Sinônimos proibidos no glossário não são usados. Termo novo entra primeiro no glossário.

## 3. Identificadores

### BIZ-I1 — Formato e numeração
- Regras: `BR-###`; requisitos: `REQ-###`. O `id` do frontmatter é igual ao prefixo do arquivo (`id: BR-012` ↔ `rules/br-012-<slug>.md`).
- Próximo número = maior existente + 1, contando as `deprecated`. IDs nunca são reaproveitados.

## 4. Conteúdo obrigatório

### BIZ-C1 — Fonte obrigatória
- Toda regra de negócio tem ao menos uma fonte em `raw/`. Política precisa do texto original em `raw/`.

### BIZ-C2 — Exemplos obrigatórios
- Toda regra tem `## Exemplos` com ao menos um caminho feliz e um caso de borda, em Dado / Quando / Então, com valores concretos. Todo requisito tem `## Critérios de aceite` no mesmo formato.

### BIZ-C3 — Uma regra = um enunciado
- Formato: "<Sujeito> deve / não pode <ação> quando <condição>." Se precisa de "e" para juntar duas obrigações, são duas regras.

### BIZ-C4 — Tipo da regra (`rule_type`)
`constraint` (exige ou proíbe), `calculation` (produz um valor), `derivation` (um fato decorre de outros), `enablement` (um fato permite ou bloqueia uma ação), `inference` (conclusão a partir de critérios). Os valores ficam em inglês.

## 5. Ciclo de vida

### BIZ-V1 — Aposentar, nunca apagar
- Regra que deixa de valer vira `status: deprecated` com `superseded_by`. A página fica no catálogo. Mudar o sentido cria regra nova com novo ID.

### BIZ-V2 — Contradições
- Fontes em conflito nunca são resolvidas em silêncio: registrar com `> [!CAUTION] Contradição` e uma pergunta no catálogo.

## 6. Rastreabilidade para o lado técnico

### BIZ-T1 — Tarefas apontam para as regras
- Toda tarefa (`wiki/tasks/`) que implementa ou altera comportamento de negócio declara `implements: [BR-012, REQ-004]` no frontmatter. O vínculo é de mão única: a tarefa aponta para a regra; páginas de negócio nunca citam tarefas, código ou arquivos técnicos.

## 7. Regras do projeto

### BIZ-X1 — Nomes fictícios nos exemplos
- **Regra:** exemplos usam empresas e pessoas fictícias ("Empresa Exemplo Ltda"), nunca nomes reais.
- **Motivo:** o repositório pode vir a ser público e há informações sob sigilo.
- **Origem:** schema, regra R1 · 2026-12-21
