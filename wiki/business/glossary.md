---
title: "Glossário de negócio"
type: glossary
status: active
tags: [business]
sources: [raw/2026-12-21-pivot-claude-como-cerebro.md, raw/2026-12-21-respostas-dominio-e-seguranca.md]
related: ["[[catalog]]"]
created: 2026-12-21
updated: 2027-01-02
---

# Glossário de negócio

> A linguagem única do negócio. Toda página de `wiki/business/` usa exatamente estes termos.

| Termo | Definição | Não confundir com / sinônimos proibidos | Exemplo |
|---|---|---|---|
| Agente | Assistente de inteligência artificial (Claude, Codex ou Gemini) que trabalha para o usuário, em qualquer lugar. | ~~robô~~, ~~bot~~ | O agente busca vagas e monta o currículo. |
| Alerta por e-mail | As vagas que um remetente (um site ou uma empresa) manda por e-mail e que o hub recebe. Cada remetente ou grupo de endereços dele é um alerta. | Aviso (mensagem do hub sobre um problema) | O alerta "LinkedIn" trouxe 6 vagas hoje. |
| Busca | Uma rodada de leitura de vagas: a leitura diária do hub ou um pedido ao agente. Guarda o que foi lido, o que ficou e por que o resto saiu. | ~~coleta~~, ~~lote~~, ~~rodada~~ | A busca de hoje leu 142 vagas e 12 ficaram. |
| Candidatura | A tentativa do usuário de disputar uma vaga: reúne o currículo usado, a situação e o histórico. Sempre pertence a uma vaga. | ~~aplicação~~ | A candidatura à vaga de analista ficou pendente. |
| Categoria do perfil | Grupo de itens do perfil (ex.: Projetos, Pontos de vista). | — | O usuário criou a categoria "Trabalho voluntário". |
| Coletor | Parte do hub que lê sozinha as fontes das empresas observadas e guarda as vagas publicadas. Não dá nota nem interpreta. | Agente | O coletor leu 14 vagas da Empresa Exemplo hoje. |
| Critério de busca | O conjunto de condições que uma vaga precisa cumprir para valer a pena (ex.: contrato CLT, trabalho remoto, nível júnior). | ~~filtro~~, ~~perfil de busca~~ | O critério atual: CLT, remoto, júnior. |
| Curadoria | Escolher, entre as vagas encontradas, as que merecem ser analisadas. | Busca (apenas encontrar vagas) | O agente fez a curadoria de 12 vagas e separou 3. |
| Currículo | Documento do usuário preparado para uma candidatura, com experiências, formação e habilidades. | — | O currículo da candidatura à vaga de analista. |
| Descarte sugerido | Pedido do agente para dispensar uma vaga, com motivo, que só vale depois da confirmação do usuário. | Descarte (feito pelo usuário) | O agente sugeriu descartar a vaga por exigir presença no escritório. |
| Dossiê | Fonte única dos fatos profissionais do usuário (experiências, projetos, formação). Fica guardado no perfil. | Perfil (onde o dossiê é guardado) | Os fatos do currículo vêm do dossiê. |
| Dúvida do agente | Pergunta que o agente deixa para o usuário quando não deve mudar o perfil sozinho. | — | "O fechamento caiu para 5 ou para 8 minutos?" |
| Empresa | Organização que oferece uma ou mais vagas. | ~~empregador~~ | Empresa Exemplo Ltda. |
| Empresa acompanhada | Empresa cujas páginas de vagas são lidas a pedido do usuário: todo dia pelo hub ou, quando ele não consegue, pelo agente quando o usuário chama. Nome novo de **empresa observada**. | Empresa sugerida | A Empresa Exemplo é acompanhada. |
| Empresa observada | Empresa cujas fontes de vagas o hub acompanha a pedido do usuário. | — | A Empresa Exemplo é observada: o hub lê as páginas de vagas dela nos horários da busca. |
| Empresa sugerida | Empresa que o agente achou e que o usuário ainda não escolheu. | Empresa acompanhada | A Oficina Exemplo está sugerida. |
| Exceção da vaga | Nota própria de horário, benefícios ou reputação aplicada a uma única vaga, com evidência daquele time, sem mudar a nota da empresa. | Nota da empresa | A vaga do time de plataforma recebeu exceção de horário 9. |
| Falta confirmar | Grupo das vagas em que falta saber um dado: contrato, nível, local, tamanho da empresa ou um dos três pontos. Fica depois das que passaram. | Descarte sugerido | A vaga está em "Falta confirmar" porque ninguém fala do horário. |
| Ficha do anúncio | O que o anúncio diz sobre a vaga, com a origem de cada informação. O que ele não diz fica como "não informado". | Nota | A ficha mostra "remoto" e "salário não informado". |
| Fonte de vagas | Página onde uma empresa publica vagas. Pode estar em dia ou com problema. | Pesquisa da empresa | A página de carreiras da Empresa Exemplo. |
| Hub | O produto: o lugar onde o usuário guarda e acompanha vagas, empresas e candidaturas. | — | O usuário revisa as vagas no hub. |
| Item do perfil | Um fato, ponto de vista ou regra do usuário, com prova, situação e visibilidade: **público**, **só em currículo** ou **interno**. | — | "Inglês avançado" é um item público. |
| Lista para reavaliar | Espaço fora da fila de revisão onde ficam vagas com compatibilidade alta barradas apenas pela nota da empresa, aguardando decisão do usuário. | Fila de revisão | A vaga com compatibilidade 8 ficou na lista para reavaliar porque o horário da empresa é 3. |
| Nota mínima | A menor nota, de 0 a 10, que a empresa precisa ter em um ponto (horário, benefícios ou reputação). Cada ponto tem a sua, e não há média. | ~~média~~ | O mínimo de horário é 7. |
| Outro setor | Área da empresa diferente da vaga anunciada; críticas desse escopo contam como sem dado e não barram a vaga. | Área de tecnologia | Uma queixa de outro setor não impediu a vaga de entrar em "Falta confirmar". |
| Página de vagas | Endereço onde uma empresa publica vagas. Nome novo de **fonte de vagas**. | Pesquisa da empresa | A página de vagas da Empresa Exemplo foi lida hoje. |
| Perfil | O lugar do hub que guarda o dossiê, organizado em categorias. | Critério de busca | O usuário adicionou um projeto ao perfil. |
| Pesquisa da empresa | Material reunido sobre a empresa (avaliações de funcionários, notícias, anotações) para decidir se ela é boa. | — | Um link de avaliações e uma nota sobre a cultura da empresa. |
| Repetição | Vaga, empresa ou candidatura que parece já existir. | ~~duplicata~~ | A vaga "Analista Júnior" da Empresa Exemplo já estava no hub. |
| Situação da candidatura | Etapa da candidatura: **pendente** (currículo pronto, ainda não enviado), **enviada**, **entrevista**, **oferta**, **reprovada** ou **arquivada**. | Situação da vaga | A candidatura está enviada. |
| Situação da vaga | Etapa da vaga na curadoria: **para revisar**, **aprovada**, **descartada** ou **candidatada** (já houve envio). | Situação da candidatura | A vaga está aprovada. |
| Tamanho da empresa | Porte e alcance da empresa (ex.: grande e internacional). Só ordena as vagas. | Critério obrigatório | Empresa grande e internacional aparece primeiro. |
| Título em dúvida | Título que não diz se a vaga é de uma área que o usuário marcou. | Vaga cortada | "Programa de Estágio" é um título em dúvida. |
| Três pontos | Horário, benefícios e reputação da empresa, cada um com nota, texto e fonte. | Compatibilidade (o quanto a vaga combina com o usuário) | Os três pontos da Empresa Exemplo Ltda: 8, 7 e 9. |
| Triagem automática | Programa que muitas empresas usam para ler e filtrar currículos antes de uma pessoa vê-los (sigla ATS). | ~~robô de RH~~ | O currículo precisa ser lido corretamente pela triagem automática. |
| Usuário | A pessoa dona dos dados e das decisões no hub. | Agente | O usuário aprova a vaga. |
| Vaga | Oportunidade de trabalho em uma empresa, com endereço de divulgação. Pode existir sem candidatura. | ~~oportunidade~~ | Vaga de Analista Júnior, CLT, remota. |
| Vaga coletada | Vaga que o coletor leu e que ainda não entrou na fila de revisão. Pode ser **nova** (espera a avaliação do agente), **filtrada** (o anúncio contraria um critério, ou o agente avaliou e ela não cumpre o mínimo) ou **dispensada**. | Vaga | A vaga coletada foi filtrada porque o título pede nível sênior. |
| Vaga cortada | Vaga que o hub tirou porque o anúncio diz algo que o usuário não marcou. Sempre dá para trazer de volta. Nome novo de **vaga filtrada**. | Vaga descartada (decisão do usuário) | A vaga foi cortada porque o título diz "Sênior". |
| Vaga nova | Vaga que o hub ou o agente achou e que ainda não tem nota. | Vaga para revisar (já tem nota) | Há 14 vagas novas. |

## Termos em discussão
- **Perfil de critério:** "um perfil por fase" foi entendido como "um critério de busca ativo por vez". Confirmar.
