---
title: "Vazio, carregando, erro e avisos"
type: ui-spec
status: active
tags: [ui]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2027-01-01
---

# Vazio, carregando, erro e avisos

Cada tela diz a verdade quando não há nada, quando falhou e depois de uma ação.

Construído na peça 3.14 do [[plano-da-busca]] (#227).

## Telas
- [Estados](../../docs/design/busca/telas/Estados.png), em [HTML](../../docs/design/busca/html/Estados.html)

Regras completas da área: [enderecos](../../docs/design/busca/regras/enderecos.md). Palavras: [lista](../../docs/design/busca/regras/palavras.md).

## Textos e comportamento
A imagem traz o texto exato de cada estado. Regras:
- Nunca mostre zero, "nenhuma" ou "carregando" quando a leitura falhou.
- Aviso com `role="status"`, 6 segundos, com "Desfazer" quando a ação tem volta.
- Depois de decidir, o foco vai para o título do item que abriu.
- Alvo de toque com 44 px ou mais; botões de decisão com 56 px.

## Como está na tela
- **A regra do dia de Novas** (`reading()` em `web/src/NewJobs.tsx`): o dia do hub começa no primeiro horário escolhido (6h por padrão; a regra das horas fica em `web/src/schedule.ts`), no fuso de São Paulo, e valem as páginas ativas, com leitor, de empresa acompanhada, também as nunca lidas. "Nada novo" e "não conseguiu ler" só são ditos quando todas foram lidas no dia do hub; com parte delas, o texto é neutro.
- **Novas, leitura do dia falhou** (todas as páginas lidas no dia, todas com a leitura do hub falhada e em erro; o erro só na conferência do Claude não conta): topo sem número, "Última leitura boa", o aviso "O hub não conseguiu ler as páginas hoje" e "Ver Buscas". A hora vem dos horários escolhidos. Com as 6h: antes das 7h diz "Vai tentar de novo às 7h."; entre 7h e a segunda tentativa, "daqui a pouco"; depois, "amanhã cedo"; da meia-noite às 6h diz "ontem" e "Vai tentar de novo às 6h.". Se a hora de um horário devido chegou e o hub ainda não leu, ou se a segunda tentativa não rodou, "daqui a pouco". Com outros horários, diz a hora da nova tentativa ou da próxima busca ("às 18h", "à meia-noite", "amanhã às 14h"). Sem os horários do hub, não promete. As vagas de antes continuam na lista.
- **Topo de Novas:** "N empresas não foram lidas por inteiro" (leitura do hub falhada, pela metade ou vazia sem ser esperado) e "N esperam há mais de 7 dias", juntos quando os dois valem. Com mais de 25 vagas, a frase "Busca vagas para mim" aparece para copiar.
- **Vazio:** com todas as páginas lidas no dia e nenhuma incompleta, "Nada novo hoje. Amanhã cedo o hub procura de novo." (da meia-noite às 6h, "Nada novo ontem. Hoje cedo..."; com outros horários, a próxima busca, como "Às 18h o hub procura de novo."; com o horário devido já passado e a leitura por vir, "Daqui a pouco o hub procura de novo."); nenhuma lida, "Nenhuma vaga nova. Nenhuma página lida ainda."; no resto, "Nenhuma vaga nova.". Enquanto a leitura do hub carrega ou se ela falhar, sem número e sem frase de vazio. Sem empresa acompanhada, o convite de primeiro uso.
- **Buscas, leitura do horário falhou inteira:** a linha da busca do hub diz "O hub vai tentar de novo" com a mesma regra do aviso de Novas (`nextRead` em `web/src/schedule.ts`), só para a do último horário. As anteriores, as pedidas pelo usuário e as pedidas ao Claude não prometem nada.
- **Falha ao carregar:** "Não foi possível carregar" com o nome da lista (vagas, candidaturas, empresas) e o botão "Tentar de novo". Ao repetir, o foco vai para o título (ou para a área do item, no celular), nunca para o corpo da página nem para um botão.
- **Servidor fora do ar:** o aviso diz que o que estava na tela continua, com "Tentar de novo", em todas as telas, Mais incluída.
- **Aviso:** a região fica sempre na tela. Se o foco está no "Desfazer" quando ele é acionado ou quando o prazo acaba, o foco vai para um título.
- **Envio lento:** desistir de uma vaga ou marcar como enviada só abre a próxima se o usuário continua no item.

## Testes esperados
- T1: Dado que a leitura de hoje falhou, quando o usuário abre Novas, então não há número, e a tela diz que o hub vai tentar de novo.
- T2: Dado que 2 empresas não foram lidas por inteiro, quando o usuário abre Novas, então o topo avisa, com a lista ainda visível.
- T3: Dadas 63 vagas novas, quando o usuário abre Novas, então o topo diz quantas esperam há mais de 7 dias.
- T4: Dada uma falha ao carregar qualquer lista, quando o usuário vê a tela, então há a mensagem e "Tentar de novo".
- T5: Dado qualquer aviso com Desfazer, quando um leitor de tela está ligado, então o aviso é lido e o botão é alcançável pelo teclado.
- T6: Dado todas as telas em 390 px, quando o teste mede os alvos, então nenhum tem menos de 44 px e nada passa da largura.
