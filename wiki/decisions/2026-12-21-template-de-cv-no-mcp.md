---
title: "O hub guarda só os dados do CV; o PDF é compilado no navegador"
type: decision
status: active
tags: [decisao, vagas, integracoes]
sources: [raw/2026-12-21-login-mcp-e-template-de-cv.md, raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md, raw/2026-12-21-compilacao-no-navegador-e-free-tier.md]
related: [2026-12-26-agente-ve-o-pdf, 2026-12-21-cv-em-typst, regras-de-publicacao, my-job-search, dossie-linkedin-skill, integracoes-e-mcp, 2026-12-21-hospedar-em-ec2]
supersedes: ""
created: 2026-12-21
updated: 2026-12-26
---

# O hub guarda só os dados do CV; o PDF é compilado no navegador

## Contexto
O usuário quer um template de CV perfeito para ATS, usado por qualquer agente (Claude, Codex, Gemini), sem skill de CV própria, e quer pagar o mínimo de hospedagem. Um sistema do trabalho dele compila PDF na hora sem guardá-lo (lá, no servidor). Aqui, para caber numa máquina pequena ([[2026-12-21-hospedar-em-ec2]]), a compilação sai do servidor.

## Decisão
- O hub é a **fonte única** do template Typst, das regras de ATS e das instruções, versionados.
- O agente **busca** o template e as instruções por **ferramentas do MCP** (e o campo `instructions`) e **envia só os dados do CV em JSON**. Não escreve Typst.
- O hub **guarda o JSON e a versão do template**. Não guarda `.typ` nem PDF.
- O **PDF é compilado no navegador** do usuário, em WebAssembly (typst.ts, que roda o compilador oficial no cliente), a partir do JSON e do template da versão da candidatura. Pré-visualização e download acontecem na interface web.
- **Papéis:** o dossiê diz o que escrever; o `my-job-search` diz onde buscar vagas; o hub diz como montar o CV.
- **Entrega por ferramenta:** é o recurso mais portável do MCP; recursos e prompts variam por cliente (matriz de suporte não confirmada).
- Uso pelo celular não é requisito.

## Proteção contra campos vazios (três camadas)
1. **Validação no envio** (no servidor). Campos obrigatórios, confirmados em 2026-12-21: nome, e-mail e ao menos uma experiência ou formação. Se faltar algo, o hub recusa listando exatamente o que falta e instrui o agente a perguntar ao usuário. Nunca inventar nem usar texto de enchimento.
2. **Template adaptativo.** Campo opcional vazio ou ausente some com o rótulo; seção sem conteúdo some com o título; sem marcadores vazios, "N/A" ou "-". Os valores são normalizados antes (corta espaços; `""`, `null`, `N/A` e `-` valem como vazio). Layout em coluna única.
3. **Avisos e checagem.** O hub devolve avisos na validação (ex.: "sem resumo profissional") para o agente mostrar ao usuário antes de a candidatura virar `pendente`. A checagem de texto com `pdftotext` roda nos **testes do template** (CI), com três conjuntos de dados: completo, mínimo e patológico.

## Reprodutibilidade
Cada candidatura guarda a versão do template e a versão do compilador (typst.ts fixado). Ao marcar `enviada`, o hub congela essas versões e grava o hash do JSON. O PDF pode diferir em bytes entre execuções (metadados), então o hash do PDF não é usado. Trocar para outra versão do template é uma ação explícita.

Em 2026-12-26 a v1 ganhou a seção opcional de projetos. Sem o campo `projects`, o currículo sai igual ao de antes, então os já enviados não mudaram. A resposta de `obter_template_cv` também passou a dizer como adaptar o currículo à vaga ([[br-023-idioma-do-curriculo-segue-a-vaga]], [[br-024-curriculo-destaca-o-que-a-vaga-pede]]).

Também em 2026-12-26, a linha de cada seção passou para cima do título, porque embaixo ela fazia o título parecer parte da seção anterior. A mudança foi feita na v1 e na v2: os currículos já enviados passam a aparecer no layout novo e podem diferir do arquivo que a empresa recebeu. O usuário aceitou isso, porque a empresa já recebeu o arquivo. O que continua congelado é o conteúdo ([[br-032-conteudo-do-curriculo-enviado-nao-muda]]).

> [!NOTE] Ajustada em 2026-12-26
> O servidor também compila, mas só quando um agente pede para ver o PDF: [[2026-12-26-agente-ve-o-pdf]]. O navegador continua compilando para o usuário.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| Compilar no servidor (fila, limite de tempo, isolamento) | Exige mais memória e aumenta a superfície de ataque; a máquina alvo é pequena |
| Guardar `.typ` e PDF por candidatura | Mais pesado; o JSON basta |
| Agente edita o `.typ` ou compila o PDF | Pode quebrar o ATS; exige Typst em cada cliente |
| Skill de CV por cliente | Uma cópia por agente; diverge |

## Consequências
- ✅ Servidor leve e sem execução de compilação; um template validado uma vez para qualquer agente.
- ⚠️ O navegador baixa o compilador (na ordem de 13 MB, valor de artigo de terceiros).
- ⚠️ O template precisa funcionar igual no CLI do Typst (testes) e no typst.ts (navegador); versões fixas e teste nos dois.
- ⚠️ Sem checagem de PDF em tempo de execução no servidor.

## Origem
- Conversa de 2026-12-21.
