---
title: "Busca de vagas em lotes auditáveis"
type: decision
status: accepted
tags: [decisao, vagas, integracoes]
sources: []
related: ["[[2026-12-30-empresas-watchlist-coletor]]", "[[coletor-viabilidade]]", "[[br-042-vaga-filtrada-pode-ser-recuperada]]", "[[br-043-falha-de-leitura-fica-visivel]]", "[[watchlist-mover-listas-temporarias]]", "[[plano-da-busca]]"]
supersedes: ""
created: 2026-12-31
updated: 2026-12-31
---

# Busca de vagas em lotes auditáveis

O hub lê empresas observadas e sites de vagas, corta só o claramente errado, monta uma ficha curta de cada vaga e guarda cada busca como um lote que o usuário pode abrir. **Aprovada pelo usuário em 2026-12-31, com o desenho das telas. Nada disto está construído ainda**, salvo o que a seção "O que já existe" lista.

- **Telas:** [desenho completo](../../docs/design/busca/README.md) e as especificações em `wiki/ui-specs/`.
- **Peças e ordem:** [[plano-da-busca]].
- **Regras novas:** BR-044 a BR-058 e REQ-010 a REQ-012, no [[catalog]].

## Fluxos

### 1. O caminho de uma vaga
```mermaid
flowchart TD
  A[Hub lê as páginas das<br/>empresas acompanhadas] --> B[Hub corta só o que<br/>você não marcou]
  B -->|cortada| X[Buscas: motivo e<br/>Trazer de volta]
  X -.->|foi errado| N
  B -->|ficou| N[Decidir › Novas]
  N -->|Tenho interesse<br/>vai para a frente| C[Claude lê, pesquisa<br/>e dá nota]
  N --> C
  C -->|acha que não serve| Y[Espera você confirmar]
  C -->|sugere| P[Decidir › Para decidir]
  P -->|Descartar| Z[Descartadas<br/>dá para voltar]
  P -->|Aprovar| Q[Candidaturas ›<br/>Aprovadas, sem currículo]
  Q --> R[Claude faz o currículo]
  R --> S[Você confere, baixa o PDF<br/>e envia no site]
```

### 2. "Busca vagas para mim"
```mermaid
sequenceDiagram
  actor V as Você
  participant C as Claude
  participant H as Hub
  Note over H: Todo dia, 6h: lê, corta e ordena, sem IA
  V->>C: Busca vagas para mim
  C->>H: Pede as próximas 10
  H-->>C: 10 resumos curtos, interesse primeiro
  C->>C: Abre os anúncios bons e pesquisa a empresa sem nota
  C->>H: Responde as 10 de uma vez
  Note over C,H: Repete até 25 vagas por pedido
  C-->>V: 6 para decidir, 5 não servem, faltam 3
  V->>H: Aprova ou descarta na tela
```

### 3. "Faz os currículos das aprovadas"
```mermaid
flowchart TD
  A[Você pede] --> B[Hub lista as aprovadas<br/>sem currículo]
  B --> C[Claude junta as parecidas,<br/>até 3 por ajudante]
  C --> D[Cada ajudante lê o Perfil uma vez,<br/>escreve, registra e revisa]
  D --> E{Toda afirmação aponta<br/>um item do Perfil?}
  E -->|não| D
  E -->|sim| F[Currículo pronto,<br/>falta enviar]
  D -->|não deu certo| G[A vaga mostra o motivo<br/>e como pedir de novo]
  F --> H{Falta algo<br/>que a vaga pede?}
  H -->|sim| I[Você: Seguir sem os 2]
  H -->|não| J[Baixar PDF, enviar no site,<br/>Marcar como enviada]
  I --> J
```

### 4. "Dá uma varrida nas empresas"
```mermaid
flowchart TD
  A[Você pede] --> B[Hub lista só as páginas<br/>que ele não consegue ler]
  B --> C[Claude abre cada página]
  C -->|vagas achadas| N[Decidir › Novas]
  C -->|empresas parecidas| S[Empresas › Sugeridas<br/>motivo, notas e quem lê]
  S -->|Acompanhar| W[Hub passa a ler todo dia,<br/>ou o Claude quando você pedir]
  S -->|Não quero| Z[Não volta a ser sugerida]
  U[Você cita uma empresa] --> T[Claude adiciona, testa<br/>a página e acompanha]
  T --> W
```

## Quem faz o quê
| Quem | Quando | O que faz | O que não faz |
|---|---|---|---|
| **Hub**, sem IA | Todo dia, sozinho | Lê, tira repetidas, corta, monta a ficha, ordena e guarda o lote | Interpretar texto |
| **Modelo no Groq**, chamado pelo hub | Depois dos cortes, quando ligado | Diz se um título em dúvida fica ou sai, com o motivo | Ler anúncio, dar nota, ver perfil ou currículo |
| **Claude**, na assinatura do usuário, via MCP | Quando o usuário conversa | Sugere a partir das fichas; com interesse, lê o anúncio e pesquisa a empresa; explora a web a pedido | Encerrar vaga ou aprovar no lugar do usuário |

## Decisão
- **Cadastro:** o usuário adiciona empresas e sites pela tela, ou pede ao agente na conversa. O agente não monta listas por conta própria. Uma ferramenta do MCP faz o cadastro completo em uma chamada.
- **Fonte simples ou avançada:** no simples, basta o endereço, e o hub lê o formato padrão `JobPosting` (schema.org). No avançado, informam-se parâmetros e onde ficam os campos. Tela e MCP usam os mesmos campos, e "Testar" mostra exemplos antes de salvar.
- **Um ritmo só:** toda fonte é lida uma vez por dia; a prioridade sai.
- **Busca a pedido e horário:** o usuário roda o hub na hora, com um botão em Buscas ou dizendo ao Claude "roda o hub agora", e escolhe um ou dois horários por dia ([[br-057-usuario-pode-buscar-a-qualquer-momento]], [[br-058-usuario-escolhe-o-horario-da-busca]]). Quem lê é sempre o hub, sem IA.
- **Cortes:** área, nível, contrato e local, vindos de campos dos critérios. Informação ausente nunca corta.
- **Um corte só, para watchlist e sites:** cai apenas o que o hub reconhece como errado. **O que não estiver marcado em Critérios é cortado**, inclusive um nível acima: para ver Pleno, basta deixá-lo marcado. Com duas áreas ou dois níveis no título, basta um estar marcado ([[br-047-anuncio-com-opcao-desmarcada-e-cortado]]).
- **Ficha curta:** título, fatos, requisitos e benefícios, até cerca de 2.000 caracteres, feita por regra. Avisa quando o texto foi cortado e separa "não informado" de "não consegui extrair".
- **Triagem:** na tela, "Tenho interesse" ou "Não serve", com desfazer; na conversa, o Claude lê até 10 fichas e responde em uma chamada. Só o usuário encerra a vaga.
- **Fila:** a ordem vem do hub, com motivo; 2 de cada 10 são as mais antigas. Mostra quantas faltam e avisa quando há novas há mais de 7 dias.
- **Pesquisa da empresa:** só das vagas que o Claude vai sugerir ou em que o usuário marcou interesse na tela, porque ele aprova vendo as notas. Uma vez por empresa, em até 2 páginas; a nota vale 180 dias. Enquanto falta, a vaga fica em "Falta saber algo". Abaixo do mínimo, a vaga fica em grupo próprio e visível.
- **Explorar:** busca aberta na web só a pedido, até 6 consultas e 5 anúncios, com foco em achar empresas para observar.
- **Respostas curtas no MCP:** o lote devolve só id e estado, com erro por item; o critério de triagem sai de campos, sem listas nem protocolo.
- **Dúvida de título:** aparece na triagem em "O título não diz se serve", com contagem. O Groq passa a revisar em lote quando houver mais de 30 por semana, contando watchlist e sites separadamente, e depois de passar no teste. Recusa fica visível e recuperável.
- **Amostra semanal:** 10 cortes sorteados para o usuário, metade do Groq quando ligado. Vaga boa cortada pelo hub corrige a regra; pelo Groq, desliga-o até novo teste.
- **Critério alterado:** as regras são reaplicadas às vagas já cortadas.
- **Contrato segue a mesma regra:** anúncio que só cita contrato desmarcado é cortado; o que não informa, passa.
- **Antes de o usuário escolher:** até ele salvar as quatro escolhas pela primeira vez, o hub corta só o que corta hoje ([[criterios-de-corte]]).
- **Só o plano gratuito do Groq:** conta sem forma de pagamento, mais um teto diário no próprio hub abaixo do limite. Ao atingir o teto, ou se o Groq falhar, o título continua em "O título não diz se serve". Falha nunca corta vaga.
- **Dados enviados ao Groq:** só o título, o local e uma regra curta de área e nível. Nunca perfil, currículo ou candidatura. A chave fica em segredo do servidor (schema R2).
- **Tela Buscas, em Mais:** um lote por busca, com quantas vagas entraram, quantas caíram em cada etapa e o motivo. O usuário recupera uma vaga e marca o corte como errado. Filtro por watchlist ou sites. Aviso quando a busca chega a zero ou cai muito. Endereço, título, etapa e motivo ficam sem prazo, porque é assim que o hub sabe que já viu a vaga; só o texto do anúncio pode ser apagado depois de 90 dias. A tela reúne o que hoje está em Coletadas e Cobertura, em vez de ser uma terceira.
- **Mesma vaga pelos dois caminhos:** fica a da página da empresa.

## As três conversas
O Claude só trabalha quando o usuário chama; não há rotina automática. O hub lê as fontes sozinho. Cada conversa em sessão própria: o estado fica no hub, e juntar as três gastaria mais.

**"Busca vagas para mim"** ou "como estão as vagas da semana?"
1. Uma chamada traz as fichas dos últimos 7 dias mais as ainda não triadas, em duas listas por encaixe: watchlist primeiro, e até 3 de fora sempre à vista.
2. O Claude visita as páginas observadas que o hub não lê, abre o anúncio das melhores e pesquisa a empresa das que vai sugerir, se ela ainda não tem nota válida.
3. Ele registra as sugeridas no hub, com notas e opinião, e responde com um resumo: quantas entraram, as recusadas por motivo e as fontes que falharam.
4. O usuário abre o hub, lê notas e opiniões e aprova. **A aprovação continua só na tela** ([[br-039-so-o-usuario-decide-a-vaga]] não muda).

**"Faz os currículos das aprovadas"**
1. Em outra sessão, o Claude orquestra: pega as vagas aprovadas sem currículo, agrupa as parecidas e abre um subagente para cada grupo de até 3, com um briefing curto. Cada subagente lê o perfil no hub, monta, registra e revisa. O orquestrador só recebe id, situação, nota e lacunas, e refaz o que falhou.
2. Uma base por tipo de vaga; em cada uma mudam resumo, destaques e projetos. Cada afirmação aponta o item do perfil, e o hub acusa a que não tem origem.
3. O hub gera os PDFs em sequência e devolve só situação, nota, correções e lacunas.
4. No celular, o usuário vê primeiro o que mudou da base, as exigências com a prova e as lacunas; baixa o PDF e envia no site da empresa.

**"Dá uma varrida nas empresas"**
1. Nas observadas, o Claude mostra o que o hub achou e visita as páginas que ele não lê; as vagas achadas entram na mesma fila, em lote.
2. Empresa nova vai para "Sugeridas", com motivo, notas e o aviso "o hub lê sozinho" ou "só quando você chamar o Claude".
3. Um toque do usuário observa a empresa e ativa a fonte. Recusada não volta.

**O que falta construir para isso**
- Uma chamada que lista as vagas aprovadas sem currículo, com resposta curta em todo o caminho, conferência das afirmações contra o perfil e revisão rápida no celular.
- Aceitar todas as lacunas de uma vaga de uma vez, com a lista à vista. Continua só com o usuário ([[br-030-so-o-usuario-aceita-lacuna]]).
- Situação "sugerida" da empresa e entrada em lote das vagas que o Claude encontra.

**Subagentes para 30 currículos** (estimativa ponderada, em mil tokens; faixa conforme o contexto inicial de cada agente):

| Forma | Custo |
|---|---|
| Um subagente por currículo | 1.300 a 1.820 |
| Um subagente para até 3 vagas parecidas | 960 a 1.280 |
| Seis conversas de 5, à mão | 920 a 1.270 |

Um por currículo custa cerca de 40% a mais, porque cada um relê o perfil. Poucos ao mesmo tempo: o servidor gera um PDF por vez. Onde o cliente não tiver subagentes, vale o bloco de 5 por conversa.

**Não refazer:** nota de leitura de ATS, revisão por versão, PDF no servidor e no celular, bloqueio de envio sem revisão, notas com mínimo.

**Groq no ATS:** fica de fora por enquanto. O Claude já lista os termos do anúncio e o hub já os procura no PDF ([[2026-12-26-nota-de-leitura-ats]]). Volta se, em 10 vagas, ele achar termos que o Claude perdeu. Se entrar, lê só o anúncio, nunca o currículo.

## Medições de 2026-12-31
Protótipo fora do repositório, com 498 vagas públicas de 7 fontes.

| Filtro (6 empresas, 478 vagas) | Passam |
|---|---|
| Normal | 48 |
| Leve | 166, das quais 106 são dúvida de área |

O corte por área é o que mais perde vaga boa: elimina títulos sem uma palavra conhecida, como estágio geral e automação de testes.

**Revisão dos títulos em dúvida:** 99 títulos distintos foram lidos por um modelo pequeno (Claude Haiku) e comparados com uma leitura feita antes pelo agente principal.

| Leitura do agente principal | Títulos | O modelo pequeno manteve |
|---|---|---|
| Vale abrir | 11 | 11 |
| Limítrofe | 12 | 11 |
| Fora do perfil | 76 | 21 |

Ele não perdeu nenhuma das 11, e recusou 56 dos 99 títulos. A referência é a leitura de outro modelo, não a do usuário.

**Custo estimado** para 300 empresas: cerca de 20 tokens de entrada e 30 de saída por título, mais 400 de instrução a cada 100.

| | Títulos | Tokens | Claude Haiku 5.5 | GPT OSS 20B no Groq |
|---|---|---|---|---|
| Primeira leitura | 5.300 | 286 mil | US$ 0,09 | US$ 0,08 |
| Por mês, depois | 4.300 | 234 mil | US$ 0,08 | US$ 0,06 |

- Preços: [Claude](https://platform.claude.com/docs/en/about-claude/pricing) e [Groq](https://console.groq.com/docs/models), consultados em 2026-12-31. Não contam tokens de raciocínio.
- O ritmo de vagas novas (2,7% das abertas por dia) saiu de uma amostra de 26 anúncios em 5 empresas: é só ordem de grandeza.
- **Limites gratuitos do Groq** para `openai/gpt-oss-20b`, na [documentação](https://console.groq.com/docs/rate-limits) em 2026-12-31: 10 chamadas e 8 mil tokens por minuto; 100 chamadas e 200 mil tokens por dia. Passar do limite devolve erro 429; o plano pago exige [cadastrar pagamento](https://console.groq.com/docs/billing-faqs).
- O uso diário estimado, cerca de 8 mil tokens, é 4% do limite. A primeira leitura levaria de 2 a 4 dias, conforme o raciocínio que o modelo gastar.
- O acerto foi medido com o Claude Haiku. **O modelo do Groq ainda não foi testado:** os mesmos 99 títulos servem de teste antes de ligar. O `openai/gpt-oss-120b` tem o mesmo limite gratuito e é o primeiro candidato; o Gemini seria a reserva, mas no plano gratuito [usa o conteúdo enviado](https://ai.google.dev/gemini-api/terms) para melhorar os produtos.

## Revisão crítica de 2026-12-31
Um revisor sem contexto da conversa tentou derrubar a proposta. Veredito: **construir menor**. Pontos conferidos no código e nos dados do protótipo:

| Furo | Consequência | Correção |
|---|---|---|
| O custo contava só os títulos. Cerca de 22% das vagas lidas chegariam ao Claude: perto de 4.300 por mês com 300 empresas do porte das testadas | Fila impossível de avaliar | Começar com cerca de 30 empresas, medir vagas prontas por semana e apertar o corte de área |
| O modo simples foi testado em um site só, e o protótipo parou em 20 vagas | Leitura parcial sem aviso, contra a [[br-043-falha-de-leitura-fica-visivel]] | Um leitor testado por plataforma; sem fim de lista comprovado, marcar "parcial" |
| Apagar detalhes após 90 dias faria anúncio aberto voltar como novo | Trabalho repetido | Guardar endereço, etapa e motivo sem prazo |
| O corte leve derrubou 13 vagas que o normal aprovava, entre elas bancos de talentos de tecnologia | A regra medida não é a proposta | O leve nunca derruba o que o normal aprova; medir de novo |
| Nenhuma perda em 11 títulos ainda admite até 24% de perda (95% de confiança) | O acerto não está provado | Cerca de 60 títulos bons, marcados pelo usuário |
| A mesma vaga tem endereços diferentes no site e na empresa, e a checagem por título não olha as coletadas | Repetidas | Resolver antes de ligar os sites |
| Vaga já vista não é filtrada de novo quando o critério muda | Cortes antigos ficam valendo | Decidir se a mudança de critério refaz os cortes |

## Economia de tokens
Debate de três rodadas com o mesmo revisor, em 2026-12-31. Convergiu no desenho.

| 25 vagas novas, 1 empresa pesquisada (mil tokens) | Antes do debate | Final, na conversa | Final, na tela |
|---|---|---|---|
| Entrada nova | 100 | 22 | 15 |
| Saída | 6,2 | 1,5 | 1,1 |
| Ponderado pelos preços da API | 534 | 48 | 31 |

- **É modelo, não medição:** 3,5 caracteres por token e tamanhos supostos de página web. Não inclui a descrição das 36 ferramentas (47.263 caracteres), que alguns clientes carregam inteira.
- **De onde vem:** `dispensar_coletada` devolve o anúncio inteiro, cada vaga exige chamadas próprias, e `search_protocol.go` manda fazer busca aberta em toda rodada.
- **Ficha por regra:** em 36 anúncios públicos da Gupy, a modalidade veio em campo próprio em todos e os requisitos em 35. Outras plataformas não foram medidas.
- **Teste da ficha:** 50 vagas decididas pela ficha e depois pelo texto, sem nenhuma boa recusada.

## Fases
As issues dividem a fase 1 em três etapas (leitura, telas e conversas); a equivalência está no [guia do desenho](../../docs/design/busca/README.md).

Os currículos em lote não dependem das fontes e podem vir antes da fase 1, com as vagas já registradas.

1. **Base:** contar em que plataformas estão as empresas que o usuário já quer; verificar os termos da mais comum; corrigir o filtro; criar um leitor para ela; guardar o resumo de cada leitura e mostrá-lo em Buscas; juntar os títulos incertos em "O título não diz se serve", sem IA; fechamento em lote, respostas e critério curtos no MCP; ficha e triagem na tela.
2. **Groq:** só se "O título não diz se serve" passar de uns 30 títulos por semana e o modelo passar no teste dos títulos marcados pelo usuário.
3. **Sites de vagas e configuração avançada:** só depois de resolver leitura parcial, repetidas e empresas desconhecidas.

**A fase 1 passa se, em 14 dias com cerca de 30 empresas:**
- ao menos 95% das leituras vierem completas ou com falha visível;
- nenhuma vaga boa aparecer entre 100 cortadas, sorteadas e conferidas pelo usuário;
- houver no máximo 25 vagas prontas por semana;
- ao menos 3 vagas aprovadas pelo usuário não tiverem aparecido na busca aberta.

## Alternativa descartada
O Claude revisar também os títulos em dúvida: dispensaria chave e serviço novos, mas a triagem só terminaria quando o usuário abrisse uma conversa, e gastaria a assinatura dele. O usuário preferiu o Groq dentro do hub.

## O que muda em decisões anteriores
Abre uma exceção em [[2026-12-21-claude-como-cerebro-hub-como-mcp]]: o hub passa a chamar um modelo, só para triar títulos. Também muda [[2026-12-30-empresas-watchlist-coletor]]: sai a prioridade, e a triagem de títulos deixa de ser só do agente. Precisam de revisão [[br-007-agente-so-envia-vagas-que-cumprem-criterio]], [[br-041-coletor-nao-inventa-fato]] e o protocolo de busca. O Claude continua sendo o agente que avalia vagas e conversa.

## O que já existe
- Leitura diária sem IA no Greenhouse, Lever e Ashby, e motivo guardado em cada vaga filtrada ([[2026-12-30-empresas-watchlist-coletor]]).
- Cadastro de empresa e fonte pelo agente, a pedido, em várias chamadas ([[watchlist-mcp-a-pedido-do-usuario]]).

## Lacunas do filtro atual
- Título com "Sr" passa.
- Não há corte por área.
- O critério de remoto corta também o híbrido aceito pelo usuário.

## Em aberto
- **Termos de uso** da Gupy e dos sites de vagas: não verificados. Muda [[coletor-viabilidade]] se forem aceitos.
- **InHire:** o robots.txt libera leitores comuns e veta robôs de IA, inclusive os da Anthropic. O agente não deve abrir as páginas; falta decidir se o texto lido pelo hub pode ir para ele ou para o Groq.
- **Endereços novos:** o coletor só visita hosts aprovados. Aceitar os do usuário exige manter a proteção contra endereços internos.

## Testes esperados
Estão em cada regra (`## Exemplos`), requisito e especificação de tela. Cada peça do [[plano-da-busca]] implementa os da sua página, com o teste escrito antes do código.

## Origem
- Conversa com o usuário em 2026-12-31.
