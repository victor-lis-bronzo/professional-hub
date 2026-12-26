---
title: "Revisão de ATS em duas etapas, com nota de leitura calculada pelo hub"
type: decision
status: active
tags: [decisao, vagas, integracoes]
sources: []
related: [2026-12-26-agente-ve-o-pdf, revisao-ats-mcp, revisao-ats-interface]
supersedes: ""
created: 2026-12-26
updated: 2026-12-26
---

# Revisão de ATS em duas etapas, com nota de leitura calculada pelo hub

## Contexto
A revisão dizia se o currículo combinava com a vaga, mas não quanto do que está escrito a triagem consegue ler. E um termo que o usuário está estudando só podia virar correção ou lacuna.

## Decisão
**Etapa 1, o que está escrito.** O agente compara vaga, perfil e currículo. Cada termo do anúncio fica em um lugar só:

| Grupo | Quando | Efeito |
|---|---|---|
| `present` | está no currículo | a etapa 2 procura no PDF |
| `missing`, deveria estar | o perfil comprova | correção: bloqueia o envio |
| `could`, poderia estar | o usuário estuda ou conhece em parte | não bloqueia; o usuário inclui ou deixa fora. Incluir vira correção |
| `gaps`, lacuna | o usuário não tem | bloqueia até o usuário aceitar ([[br-030-so-o-usuario-aceita-lacuna]]) |

**Etapa 2, o que o ATS consegue ler.** Nota de 0 a 100 sobre o PDF, não sobre o candidato:

| Parte | Pontos | O que mede |
|---|---|---|
| Texto | 25 | trechos que saem inteiros e na ordem |
| Termos da vaga | 25 | cada termo de `present` como palavra inteira; quebrado entre linhas vale metade |
| Seções | 15 | título conhecido, sozinho na linha |
| Cargos | 15 | cargo, empresa, início e formato das datas |
| Contato | 10 | e-mail 4; nome, telefone, local e links 2 cada |
| Página | 10 | uma página; perde pontos se a letra diminui para caber |

- **O hub calcula**, com pesos fixos (`internal/cv/score.go`): o agente não dá nota.
- **Um cálculo só.** Navegador e servidor mandam o texto extraído; o hub guarda o texto e recalcula a cada leitura.
- **Sem a revisão do agente**, a nota vale até 75: faltam os termos.
- **A nota não bloqueia o envio.** Os critérios de antes (texto, página, contato, datas) continuam bloqueando.
- Os pesos são escolha do projeto. Não vêm de um ATS específico, e 100 não garante aprovação.

## Consequências
- O texto do PDF fica no banco, em `ats_reviews.file_data`, com a mesma proteção do currículo.
- Leituras no formato antigo não valem: a tela confere de novo ao abrir a candidatura.
- Um termo longo ou comentado em `present` perde pontos por não aparecer no PDF.

## Alternativas consideradas
| Alternativa | Por que não |
|---|---|
| O agente dá a nota | Muda a cada agente e não dá para comparar |
| Nota mínima para enviar | Os pesos não valem para todo ATS; bloquearia por estimativa |
| Conferir no navegador e no servidor | Duas cópias das regras, que podem divergir |

## Origem
- Pedido do usuário em 2026-12-26, com o desenho aprovado antes.
