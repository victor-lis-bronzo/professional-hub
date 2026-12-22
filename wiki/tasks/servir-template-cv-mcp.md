---
title: "Servir template e validar dados do CV pelo MCP; PDF compilado no navegador"
type: task
status: completed
vertical: "integracoes"
priority: high
depends_on: ["[[cv-typst-ats]]", "[[servidor-mcp-hub]]"]
implements: [BR-014, BR-015, BR-016, BR-019, REQ-006]
github_issue: 26
sources: [raw/2026-12-21-cv-sob-demanda-e-campos-vazios.md]
related: ["[[2026-12-21-template-de-cv-no-mcp]]", "[[integracoes-e-mcp]]"]
created: 2026-12-21
updated: 2026-12-21
---

# Servir template e validar dados do CV pelo MCP; PDF compilado no navegador

## Contexto e Objetivo
O hub entrega template, regras e instruções; o agente envia só JSON; o PDF nasce no navegador. Ver [[2026-12-21-template-de-cv-no-mcp]].

## Critérios de Aceite
- [x] Ferramenta que devolve o template, as regras de ATS e as instruções; campo `instructions` do MCP preenchido
- [x] Contrato dos dados do CV (JSON) com campos obrigatórios e opcionais, documentado
- [x] Envio incompleto é recusado com a lista exata do que falta e orientação ao agente: perguntar ao usuário, nunca inventar
- [x] A validação (`validar_curriculo`) devolve avisos (ex.: "sem resumo profissional"); a checagem do PDF fica nos testes do template ([[cv-typst-ats]]) e no navegador, não no servidor (critério reescrito em 2026-12-21 com o aval do usuário, porque o servidor não compila PDF)
- [x] Interface web compila o PDF no navegador (typst.ts em versão fixa, fontes embutidas) a partir do JSON e do template da candidatura; pré-visualização e download
- [x] Servidor não compila nem guarda PDF
- [x] Candidatura guarda a versão do template e do compilador; ao marcar `enviada`, congela a versão e grava o hash do JSON
- [x] Funciona em Claude Code e Antigravity CLI (o Gemini CLI deixou de existir e o Codex ficou fora por decisão do usuário em 2026-12-21)

## Casos de Borda e Erros (Alvos do TDD)
- [x] Falha de serviço externo (banco, armazenamento, AWS) tem mensagem clara e não corrompe dados.
- [x] Nenhum dado pessoal ou segredo é gravado no repositório (schema R1, R2).

## Entrega (parcial)
- Ferramentas MCP `obter_template_cv` (versão, compilador, código-fonte do template, contrato dos dados e regras de ATS) e `validar_curriculo` (valid, missing, warnings; não registra nada); o campo `instructions` do servidor orienta o fluxo. Contrato em `templates/cv/v1/CONTRACT.md`, embutido no binário.
- `registrar_candidatura` valida no servidor e recusa com a lista exata do que falta e a orientação de perguntar ao usuário; guarda a versão do template e do compilador e congela ao enviar ([[modelo-de-vagas]], [[servidor-mcp-hub]]). O servidor não tem ferramenta de PDF.

## Pendente
- [x] Avisos na validação: `validar_curriculo` devolve `warnings`; a checagem do PDF não roda no servidor (decisão: sem compilação no servidor) e roda nos testes do template ([[cv-typst-ats]]). Critério reescrito em 2026-12-21 com o aval do usuário.
- [x] Interface web compila o PDF no navegador (typst.ts fixado, fontes embutidas), com pré-visualização e download: entregue em [[ui-acompanhamento-candidaturas]] e conferido no navegador em 2026-12-21.
- [x] Funciona em Claude Code e Antigravity CLI: **testados e aprovados** (2026-12-21, ver abaixo). Critério reduzido por decisão do usuário: o Gemini CLI não existe mais (ele usa o Antigravity CLI, `agy`) e o Codex ficou de fora.

## Atualização (2026-12-21)
- Compilação no navegador pronta e verificada em navegador real (task [[ui-acompanhamento-candidaturas]]); critério marcado.
- **Clientes:** o Claude Code 2.1.346 está instalado nesta máquina, mas o login dele expirou (`claude auth login` pendente) e um servidor MCP de projeto exige aprovação manual na primeira vez; por isso não foi possível exercitar o hub por ele sem alterar a configuração do usuário. Codex e Gemini CLI não estão instalados. Segue aberto: testar nos três clientes. Para testar: criar um token (`bin/hub token -name claude -scopes vagas:ler,candidaturas:ler`), registrar o servidor `http://127.0.0.1:8080/mcp` com o cabeçalho `Authorization: Bearer <token>` e chamar `obter_template_cv`.
- O critério da checagem do PDF no servidor segue para decisão do usuário (o servidor não compila PDF).

## Teste com um agente Claude independente (2026-12-21, a pedido do usuário)
- Um subagente Claude, sem acesso ao código e só com as `instructions` e as descrições das ferramentas, percorreu o fluxo inteiro por HTTP/JSON-RPC (`curl`) contra o binário real, com um token de API de escopos completos: initialize, 13 ferramentas listadas, critério vazio, checar e registrar vaga (repetição avisada e não bloqueada), template e contrato, currículo incompleto recusado com a lista do que falta, currículo completo validado e registrado, marcado como enviado (hash e `sent_at`, idempotente), histórico, ausência de ferramentas de apagar ou exportar, e erros sem vazar caminhos nem SQL. Todos os passos funcionaram.
- **Isto não vale como teste nos clientes Claude, Codex e Gemini CLI**: o subagente fala o protocolo à mão, não é o cliente MCP de cada produto. O critério dos três clientes segue aberto.
- Achados de usabilidade e o que foi feito: (1) candidatura por endereço com duas vagas iguais escolhia uma sem avisar: agora devolve o aviso `vaga_ambigua` e as instruções mandam preferir `job_id`; (2) as `instructions` não citavam `obter_template_cv`/`validar_curriculo`, nem de onde vem o dossiê, nem o caso sem critério ativo: reescritas; (3) ferramenta inexistente respondia "sem permissão, escopo necessário: " vazio: agora responde o erro padrão de ferramenta desconhecida; (4) parâmetros `id`, `company_id`, `company_website` e `notes` sem descrição: descritos. **Não feito:** mensagens de validação de esquema continuam em inglês (formato da biblioteca); `template_source` segue na resposta de `obter_template_cv` (as instruções dizem para ignorar).

## Script para o teste no Claude Code (2026-12-21)
- `scripts/testar-mcp-claude.sh` sobe um hub descartável com dados fictícios, liga o MCP no Claude Code (`--mcp-config` e `--strict-mcp-config`, sem tocar na configuração do usuário) e manda o agente percorrer o fluxo inteiro, salvando um relatório em `~/Downloads`. Com `--interativo` abre o Claude Code já com o MCP ligado. Validado até a chamada do `claude` com um `claude` de mentira; **o teste com o Claude Code de verdade ainda não foi rodado**, então o critério dos três clientes segue aberto.

## Teste no Claude Code de verdade (2026-12-21, rodado pelo usuário)
- Rodado pelo usuário com `scripts/testar-mcp-claude.sh` (`claude -p`, MCP ligado por `--mcp-config`, sem Bash, arquivos nem web, hub descartável com dados fictícios). O relatório do agente ficou em `~/Downloads/teste-mcp-claude-20261221-2126.md` (fora do repositório).
- Resultado: 9 passos PASSOU e 1 PARCIAL, nota 8,5/10 para "um agente usa este MCP sem ajuda humana". Fluxo completo: critério, checar e registrar vaga, repetição avisada, sugestão de descarte, template, validação (incompleto recusado, completo aceito), candidatura, envio idempotente com `sent_at` e `cv_hash`, histórico, sem ferramentas de apagar ou exportar. Nenhuma falha de ferramenta.
- Achados e o que foi feito: (1) a descrição de `id` era compartilhada entre vaga e candidatura: agora são duas (`vagaIDIn`, `candidaturaIDIn`); (2) o contrato do currículo não dava exemplo de `degree` e `field` nem das datas: exemplo adicionado em `templates/cv/v1/CONTRACT.md`. **Não feito:** `consultar_vagas` não marca qual vaga é duplicada (só `consultar_vaga` mostra `duplicates`); a repetição continua sendo aceita com aviso, por regra.
- **Pendente:** Codex e Gemini CLI. O critério dos três clientes só fecha quando os dois forem testados.

## Teste no Antigravity CLI (2026-12-21)
- Rodado por mim, com o aval do usuário, usando `scripts/testar-mcp.sh agy` (o antigo `testar-mcp-claude.sh` virou um atalho para `testar-mcp.sh claude`). O `agy` 1.6.1 veio do instalador oficial (`antigravity.google/cli/install.sh`, checagem de SHA-512 do manifesto); o passo de configuração do shell do instalador foi omitido, e o binário ficou em `~/.local/bin/agy`.
- O `agy -p` roda com `--sandbox` e uma regra de permissão só da sessão (`--settings` com `mcp(hub-teste/*)`); o servidor de teste é adicionado com `agy mcp add` e removido ao terminar. Sem a regra, o modo `-p` nega as ferramentas de escrita do MCP, porque não consegue perguntar.
- Resultado: 10 de 10 passos PASSOU, nota 9,0/10. Mesmo fluxo do teste no Claude Code. Observações do agente: o `id` compartilhado e a falta de exemplo de `degree`/`field` (já corrigidos no código antes deste teste, mas o `bin/hub` usado estava desatualizado e foi recompilado depois); campos misturam português e inglês; a regra "nunca envie vagas fora do critério" não é validada pelo servidor (é contratual, por decisão: o critério é semiestruturado).
- **Codex:** fora do escopo, por decisão do usuário.
