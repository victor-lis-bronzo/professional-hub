---
title: "Leitor de página de vagas"
type: concept
status: active
tags: [vagas]
sources: []
related: ["[[2026-12-31-busca-em-lotes-auditaveis]]", "[[plano-da-busca]]"]
created: 2026-12-31
updated: 2026-12-31
---

# Leitor de página de vagas

O hub lê qualquer página que publique vagas no formato padrão `JobPosting` (schema.org), e testa antes de salvar.

Peça 2.9 do [[plano-da-busca]]: o teste de um endereço está construído (`POST /api/sources/test`, em `internal/collector/jobposting.go`). A leitura diária ainda não usa este leitor: desde a peça 3.7 o teste é o passo de "Adicionar página de vagas" ([[tela-adicionar-pagina]]), que recusa endereço já cadastrado; uma página própria salva continua com o agente.

## Regras
- Entrada: um endereço `https://`. O hub reconhece Greenhouse, Lever e Ashby como hoje; nos outros, procura `JobPosting` na página e nas vagas ligadas a ela no mesmo site.
- Respeita `robots.txt` para o nome do hub, espera 1 segundo entre chamadas, segue no máximo 100 vagas e desiste do teste em 20 segundos.
- Continua recusando endereço interno, redirecionamento para dentro da rede, porta fora de 443 e resposta acima do limite (`refusePrivate` e `isPublic`, em `internal/collector/client.go`).
- Não entra em site com login, não contorna bloqueio e não usa navegador no servidor.
- **O teste não salva nada.** Resultado: `ok`, `parcial`, `nenhuma` ou `nao_le`, com a contagem e até 3 exemplos (título, modalidade e contrato).

## Como o teste decide
- **Fim da lista** ([[br-051-leitura-incompleta-nao-parece-completa]]): o resultado só é `ok` quando a página declara o total (`numberOfItems` de um `ItemList`, ou um texto como "12 vagas abertas" ou "40 de 60 vagas") e o hub leu exatamente esse número, sem `rel="next"`. Total aproximado ("mais de 12") ou dois totais diferentes não provam nada. Sem isso, é `parcial`, com o motivo.
  Mesmo com a contagem fechada, é `parcial` quando algo ficou pelo caminho, na página ou em uma ligada, porque outra vaga pode ter entrado no lugar da perdida:
  - uma vaga ligada falhou (erro, 404, `robots.txt`, outro site, tamanho), veio sem `JobPosting`, redirecionou para uma página já lida, só trouxe a vaga de outro endereço ou tem um `ItemList` com uma vaga que a página digitada não mostra. `/vagas/1` e `/vagas/1/` que levam à mesma página são a mesma vaga, e isso não conta como perda;
  - um `JobPosting` não traz título nem nome, ou um bloco inválido (ou o que sobra depois do primeiro valor JSON do bloco) cita `JobPosting` ou `ItemList`. Um bloco inválido que não cita nenhum dos dois não impede o `ok`;
  - um item de uma lista de vagas não traz endereço nem vaga, ou aponta para um endereço que o hub não abre (outro site, `http`, outra porta);
  - um link longo demais ou malformado, um comentário, script ou estilo sem fim, ou um total que o hub não entende;
  - um limite foi atingido: o prazo, 100 ligadas, 1000 vagas, 5000 links ou 5000 itens por página, ou o corte do título ou do identificador. O corte dos outros campos do anúncio não muda o resultado;
  - não dá para saber se duas vagas são a mesma: títulos iguais sem identificador em uma delas, ou o mesmo identificador com título, local ou endereço diferentes, ou com descrição diferente na mesma página.

  O que não impede o `ok`: um link `<a>` para um endereço que o hub não abre (outro site, `http`, outra porta), um link sem cara de vaga, uma lista que não parece ser de vagas (produtos, menus), uma vaga ligada que redireciona para uma página do mesmo site ainda não lida (vale como a vaga) e, em uma página ligada, os links `<a>`, o total e o `rel="next"`: para a lista, valem os da página digitada.
- `nenhuma`: a página declara uma lista de vagas vazia (`numberOfItems: 0`) e não tem link com cara de vaga nem nada que tenha ficado sem ler; um texto "0 vagas" não basta. `nao_le`: não há `JobPosting`, ou a página não pôde ser aberta; o motivo vem em `reason`.
- **Vagas ligadas:** os endereços do `ItemList` e, depois, os links com cara de vaga (`/vagas/...`, `/jobs/...` ou abaixo do caminho da página). São seguidos mesmo quando a contagem já fecha na página; fica de fora só o endereço que um anúncio da própria página já traz em `url`. Por isso, uma página com mais vagas do que cabem nos 20 s e sem o endereço delas nos anúncios fica `parcial`, mesmo trazendo todas.
- **Mesmo site:** o mesmo nome, com ou sem `www.`, também nos redirecionamentos (no máximo 3).
- **robots.txt:** vale o grupo `professional-hub` ou, sem ele, o `*`; é conferido para cada página, vaga ligada e redirecionamento. Um 4xx libera, menos 401, 403 e 429; erro do site não libera. `Crawl-delay` não é lido.
- **Limites:** 5 MiB por página e 500 KiB de robots.txt. Com 1 s entre chamadas, cabem cerca de 18 vagas ligadas nos 20 s; o que não coube deixa o teste `parcial`.
- **Limites do conteúdo:** endereço de até 8 KiB (digitado, link, `Location` e `url` do anúncio); em cada anúncio, título, país, salário, identificador, cada tipo de contrato e cada parte do local (cidade, estado, país) têm até 300 bytes, com até 10 tipos de contrato e 20 locais; a descrição, até 100 KiB; até 1000 vagas por página; até 5000 links `<a>` e 5000 itens de `ItemList` examinados por página. A conferência do `robots.txt` para quando o prazo vence, e na ficha a frase em volta da modalidade é lida até 500 bytes de cada lado.
- **Modalidade e contrato:** só o que o anúncio diz ([[br-041-coletor-nao-inventa-fato]]). `TELECOMMUTE` é remoto; `FULL_TIME` não diz se é CLT.

## Testes esperados
- T1: Dada uma página com 12 vagas em `JobPosting`, quando o usuário testa, então o resultado é ok, 12, com 3 exemplos.
- T2: Dada uma página que mostra 40 de 60, quando o usuário testa, então o resultado é parcial e diz as duas contagens.
- T3: Dada uma página sem `JobPosting`, quando o usuário testa, então o resultado é que o hub não consegue ler.
- T4: Dado um endereço que redireciona para um IP interno, quando o usuário testa, então o hub recusa sem abrir o destino.
- T5: Dado um site cujo robots.txt proíbe a página, quando o usuário testa, então o hub não abre a página e diz o motivo.
- T6: Dado um teste qualquer, quando ele termina, então nenhuma empresa, página ou vaga foi criada.
