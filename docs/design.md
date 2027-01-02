# Design: Balcão

A interface do hub segue a **opção A, Balcão**, escolhida em 2026-12-25 entre cinco desenhos (Balcão, Torra, Dossiê, Espresso e Xícara). A decisão está em [`wiki/decisions/2026-12-25-design-balcao.md`](../wiki/decisions/2026-12-25-design-balcao.md).

O hub abre como um balcão com pedidos à espera: um número, uma fila e a vaga da vez já aberta. Você decide e a próxima aparece.

Todas as imagens desta página usam dados inventados.

## Telas de referência

| Tela | Referência | Implementado |
|---|---|---|
| Identidade | [a0](design/a0-identidade.png) | |
| Decidir, computador | [a1](design/a1-decidir.png) | [02](ui/02-decidir.png) |
| Candidaturas, computador | [a2](design/a2-candidaturas.png) | [05](ui/05-candidaturas.png) |
| Fila, celular | [a3](design/a3-celular-lista.png) | [12](ui/12-celular-decidir.png) |
| Vaga, celular | [a4](design/a4-celular-vaga.png) | [13](ui/13-celular-vaga.png) |
| Abertura do app | [a5](design/a5-abertura.png) | gerada pelo Android a partir do manifesto |
| Empresas, Acompanhadas, Novas, Buscas e Mais | sem tela de referência, feitas a partir dos componentes acima | [24](ui/24-empresas.png) a [31](ui/31-curriculo-pronto.png) e [32](ui/32-celular-empresas.png) a [38](ui/38-celular-curriculo-pronto.png) |

**Desenho novo, ainda não construído:** [busca de vagas, empresas e currículos](design/busca/README.md), aprovado em 2026-12-31. Ele muda Decidir, Candidaturas, Empresas, Critérios e Mais, e cria Buscas. Para mexer nessas telas, siga o desenho novo.

**Construído, falta provar no Google:** [alertas por e-mail](design/alertas/README.md), de 2027-01-02. Cria a tela Alertas por e-mail, dentro de Mais, e acrescenta avisos em Novas, Acesso do Claude e Buscas.

![Decidir no computador](ui/02-decidir.png)

As demais capturas estão em [`docs/ui`](ui).

## Paleta

As cores são variáveis em `web/src/styles.css`.

| Nome | Cor | Uso |
|---|---|---|
| Espresso | `#2a1b14` | texto, menu, topo no celular, botão neutro cheio |
| Porcelana | `#fbf9f6` | fundo de leitura |
| Papel | `#f3ede4` | fila e barras |
| Creme | `#ecd9c0` | item ativo do menu |
| Caramelo queimado | `#8a4518` | nota alta (8 ou mais), links, ações leves |
| Folha | `#28563f` | só para o passo que avança: Aprovar, Marcar como enviada, Recebi uma oferta |

Apoio: texto secundário `#66564b`, linha `#e2d8cb`, contorno de botão `#b9a897`.

**Vermelho (`#a3201d`) só para apagar ou derrubar acesso.** Descartar é rotina e tem volta, por isso é neutro. Todo texto tem contraste de pelo menos 4,5:1 (3:1 a partir de 24 px).

## Tipografia

| Fonte | Uso | Tamanhos |
|---|---|---|
| Literata | títulos e notas | 38 px título (31 no celular), 22 px seção (20), 64 px número |
| Figtree | listas, botões e textos | 18 px leitura no computador, 16 px base, 14 px apoio, 13 px mínimo |

As duas vêm dos pacotes `@fontsource-variable` e são servidas pelo próprio hub, só nos alfabetos latinos (`web/src/fonts.css`). Usam a licença SIL Open Font License 1.1; os textos estão em `web/public/licencas/` e seguem junto com o site.

## Espaço e forma

- Computador: menu de 106 px, fila de 360 px (400 em Candidaturas e Critérios) e leitura no restante. Cada coluna rola sozinha.
- Até 1000 px, fila ou detalhe, um de cada vez, com margem de 20 px. Até 760 px, o menu desce para o rodapé.
- Raio de 10 px em botões, 12 a 16 px em avisos e caixas. Seções separadas por linha, sem cartão dentro de cartão.
- No celular, alvos de toque com pelo menos 44 px; Aprovar e Descartar com 56 px.

## Componentes

| Componente | Regra | Código |
|---|---|---|
| Topo da fila | um número grande e o que ele quer dizer | `Head` em `ui.tsx` |
| Grupo | título com contagem; o que não entra na soma começa fechado | `Group` em `ui.tsx` |
| Linha da fila | título, empresa, local, data e nota; "sem nota" quando falta; em caramelo, o que falta saber ou o que ficou abaixo do mínimo | `Jobs.tsx`, `RowScore` |
| A empresa | na vaga, logo depois da opinião do Claude e do aviso de empresa abaixo do mínimo, quando há: horário, benefícios e reputação, sempre com nota e texto | `CompanyCard` em `Ratings.tsx` |
| Por que entrou? | fechado por padrão, dentro da vaga: uma frase e três passos, com as notas e os mínimos do dia da entrada | `Why.tsx` |
| Fluxo dos critérios | só mostra, não simula; até 1240 px vira lista vertical, que é também a versão para leitor de tela | `CriteriaFlow.tsx` |
| Opinião do Claude | primeiro bloco da vaga: nota grande, título pela faixa da nota e a frase que a justifica. Só os avisos, como o descarte sugerido, vêm antes | `Ratings.tsx` |
| Barra de decisão | fixa no rodapé do detalhe, com a próxima vaga | `Jobs.tsx`, `Applications.tsx` |
| Empresas | Todas de A a Z, com o que falta saber ou o ponto abaixo do mínimo, e, ao lado, a ficha: notas, vagas e candidaturas, minha nota, pesquisa e páginas de vagas. "Adicionar empresa" cadastra uma sem vaga, testando a página de vagas antes | `Companies.tsx` |
| Acompanhadas | empresas acompanhadas em três grupos: as que precisam de atenção, as que o hub lê e as que só o Claude olha | `Watchlist.tsx` |
| Abaixo do seu mínimo | grupo fechado em Decidir. Na vaga, o aviso diz o ponto, a nota, o mínimo e o motivo; "Descartar" ou "Liberar esta vaga", que pede o motivo e vale só para ela | `Jobs.tsx` |
| Buscas | o que cada busca leu, o que ficou e por que o resto saiu, em uma linha por corte com barra | `Searches.tsx` |
| Conferência completa | duas etapas: o que está escrito e o que o programa consegue ler, com nota de 0 a 100 e uma barra por parte | `AtsReview.tsx` |
| Faixa escura | o que fazer agora, com "Preparar com o Claude"; no currículo pronto, os três passos do envio | `banner` em `Applications.tsx` e `Ready` em `Resume.tsx` |
| Etapas | quatro traços, de pendente a oferta | `Steps` em `Applications.tsx` |
| Caixa de confirmação | no lugar das caixas do navegador | `ask` em `ui.tsx` |
| Falha ao carregar | o que faltou e "Tentar de novo"; falha de uma ação mostra a mensagem do hub | `LoadFailure` e `Failure` em `ui.tsx` |
| Menu "⋯" | ações raras, como editar, ajustar nota e apagar | `Menu` em `ui.tsx` |

## Navegação

Cinco destinos e "Mais" no computador: **Decidir**, **Candidaturas**, **Empresas**, **Critérios**, **Perfil** e **Mais** (lixeira, acesso do Claude e sair). No celular são quatro destinos mais "Mais", e **Critérios** passa para dentro de "Mais". O servidor só aparece quando está fora do ar.

- **Para decidir:** em grupos, nesta ordem: "Já tem currículo", um por tamanho de empresa (sem critério de tamanho em uso, um só, "Vagas"), "Falta saber algo", "O Claude sugere descartar", "Empresa abaixo do seu mínimo" e "Descartadas". Os dois últimos começam fechados e ficam fora da soma da aba. Dentro de cada grupo, maior compatibilidade primeiro. Aprovadas e candidatadas saem daqui e vivem em Candidaturas, menos a aprovada em que o Claude sugere o descarte: ela aparece em "O Claude sugere descartar" até você responder. No computador, a primeira já vem aberta. Não há marca de empresa-alvo.
- **Na vaga:** a opinião do Claude ("Combina com você", "Combina em parte" ou "Combina pouco"), "A empresa" com a chave "Acompanhar esta empresa", "A vaga", o que ela pede, o texto do anúncio e a barra. "Aprovar" e "Descartar" trazem "Desfazer" no aviso; "Descartar" não pergunta o motivo.
- **Empresas:** abas **Acompanhadas** (`#/empresas`) e **Todas** (`#/empresas/todas`); Todas lista toda empresa de A a Z. A ficha (`#/empresas/ID`) tem a pesquisa da empresa, com anotações e links, e as páginas de vagas. A marca de alvo não existe.
- **Abaixo do seu mínimo:** vagas com compatibilidade 7 ou mais que ficaram fora da fila por uma nota da empresa, e as da fila cuja empresa passou a ficar abaixo. Só eu libero uma, com o motivo, e a exceção vale só para aquela vaga; o Claude não libera. "Descartar" leva a Descartadas, e "Voltar para decidir" devolve a este grupo. O endereço antigo (`#/empresas/reavaliar`) leva a Decidir.
- **Novas:** segunda aba de Decidir (`#/vagas/novas`), com o que o hub leu e ainda não tem nota, em grupos: "Você tem interesse", "As que mais combinam primeiro", "O título não diz se serve", "O Claude acha que não servem", "Você disse que não servem" e "Cortadas". A vaga mostra o resumo do anúncio, sem nota; a barra tem "Não serve" e "Tenho interesse". Código: `NewJobs.tsx` e `FactSheet.tsx`.
- **Acompanhar a partir da vaga e da candidatura:** a chave "Acompanhar" aparece junto das informações da empresa, nunca entre Aprovar e Descartar: o que se acompanha é a empresa, não a vaga. Sem página de vagas ativa, o aviso leva a `#/empresas/ID/fontes`, que abre a página da empresa em "Páginas de vagas". As páginas se editam só na página da empresa. Código: `CompanyWatch`, em `Watchlist.tsx`.
- **Mais:** nesta ordem, Buscas, Critérios, Lixeira, Acesso do Claude e Sair, cada item com uma frase. Código: `More.tsx`.
- **Endereços antigos:** Coletadas leva a Novas, Watchlist a Acompanhadas, Reavaliar a Decidir e o alcance da busca (`#/empresas/cobertura`) a Buscas, sem passo a mais no "voltar". Código: `address` em `nav.ts`.
- **Buscas:** dentro de Mais (`#/buscas` e `#/buscas/ID`). Uma linha por busca, do hub ou do Claude; dentro, o caminho das vagas lidas até as que ficaram e as páginas que não foram lidas por inteiro. Cada corte abre as vagas dele (`#/buscas/ID/CORTE`), com "Trazer de volta" e "Desfazer". Código: `Searches.tsx`.
- **Critérios:** no topo, o cartão fixo "O que eu quero ver" (área, nível, contrato e onde), que o hub usa para cortar; depois, os critérios que o Claude confere. Em telas estreitas a lista abre primeiro, e cada item abre sozinho. "Lista" para editar e "Fluxo" (`#/criterio/fluxo`) para ver a relação entre eles. O fluxo usa o resumo da regra que o hub calcula, o mesmo da fila.
- **Depois de decidir:** a próxima abre sozinha. No celular, "voltar" sempre leva à fila.
- **Toque duplo:** por 600 ms depois que a próxima vaga aparece, Aprovar e Descartar não respondem. Vale o mesmo para "Liberar esta vaga", também depois de Cancelar. `npm run check`, em `web/`, confere isso no Chrome com rede lenta. O mesmo comando confere que uma resposta atrasada em Critérios não mexe em outro critério aberto.
- **Atalhos no computador:** `A` aprova e `D` descarta, fora de campos de texto e com o menu "⋯" fechado.
- **Descartes sugeridos:** "Descartar os N" abre a lista com os motivos e descarta só os marcados. Dentro da vaga, "Manter na lista" ou "Descartar".
- **Candidaturas:** "com você" (pendente, entrevista, oferta), "com a empresa" (enviada) e "encerradas". Uma anotação com data futura, ou uma entrevista ou teste de hoje, vira a faixa escura no topo.
- **No celular, dentro de um item,** o menu dá lugar à barra de decisão. O botão de voltar aparece sempre, também enquanto o item carrega ou quando ele não existe mais. Se o item aberto sai da lista, a tela volta para ela.
- **Foco:** no celular, abrir um item leva o foco ao título, e voltar, à linha de onde se saiu. Depois de uma decisão, o foco vai para o título do item que abriu. No computador, o primeiro item abre sem tirar o foco de onde está. Fechar um diálogo aberto pelo menu "⋯" volta ao botão. Código: `useItemFocus` em `nav.ts`.
- **Vazio, leitura que falhou e avisos:** Novas não mostra número quando a leitura de hoje falhou inteira, avisa no topo o que não foi lido e o que espera há mais de 7 dias, e convida a escolher empresas no primeiro uso. O aviso com "Desfazer" é lido pelo leitor de tela e o foco nunca fica solto quando ele some. Código: `NewJobs.tsx` e `Toast`, em `ui.tsx`.
- **Falha ao carregar:** "Não foi possível carregar" (com o nome da lista em vagas, candidaturas e empresas) e o botão "Tentar de novo", no lugar do que faltou. A tela não mostra zero, texto de vazio nem "Carregando…" quando não sabe; se uma atualização falha, o que já estava na tela fica. Um item apagado diz que não existe mais, sem "Tentar de novo".
- **Perfil:** categorias na fila e itens na leitura. O número do topo é o de dúvidas do agente ou, sem dúvidas, o de itens. Cada dúvida é uma pergunta direta, com o antes e o depois e as duas respostas em botões iguais. Texto digitado e não salvo é guardado enquanto a página estiver aberta.

| Fila | Vaga | Candidaturas |
|---|---|---|
| ![Fila no celular](ui/12-celular-decidir.png) | ![Vaga no celular](ui/13-celular-vaga.png) | ![Candidaturas no celular](ui/14-celular-candidaturas.png) |

| Fluxo dos critérios | Por que a vaga entrou |
|---|---|
| ![Fluxo dos critérios em uso](ui/22-criterios-fluxo.png) | ![Explicação da entrada da vaga](ui/23-por-que-entrou.png) |

| Empresas | Acompanhadas |
|---|---|
| ![Empresas no celular](ui/32-celular-empresas.png) | ![Acompanhadas no celular](ui/34-celular-watchlist.png) |

## Aplicativo instalado

- Ícone: grão de café com um visto no sulco ([SVG](design/icone.svg)). Os PNG em `web/public/icons` têm versão arredondada (`any`) e versão que preenche o quadro, para o recorte do Android (`maskable`).
- Tela de abertura: fundo espresso com o ícone, a partir de `background_color` no `manifest.json`.
- A cor da barra do sistema acompanha o topo da tela: espresso na fila, porcelana dentro de um item.
- Sem service worker: não há uso offline nem cache de dados pessoais.
