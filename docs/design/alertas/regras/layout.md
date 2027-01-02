# Alertas por e-mail: o layout, tela por tela

O que vai em cada lugar, em que ordem, com qual classe e em qual medida. O comportamento está em [alertas.md](alertas.md); dados e rotas, em [alertas-por-email](../../../../wiki/concepts/alertas-por-email.md).

**Três regras antes de começar:**
1. **Use as classes que já existem** em `web/src/styles.css`. O CSS novo inteiro está em [A moldura](#a-moldura), e são poucas linhas. Se precisar de mais, pare e pergunte na issue.
2. **Não copie `html/hub.css`, estilo escrito na marcação (`style="…"`) nem SVG.** São da exportação. No hub, use a classe indicada aqui e `<Icon name="…" />`.
3. **No HTML, os links são `<button data-go>`.** No hub, o que muda de endereço é `<a href="#/…">`, e o que faz uma ação é `<button>`.

## A moldura

Imagens: [Main](../telas/Main.png) ([html](../html/Main.html)) · [Alerta-c](../telas/Alerta-c.png) ([html](../html/Alerta-c.html))

Três colunas, como em Buscas. Medido em 1.440 × 900:

| Coluna | Classe | Largura | O que tem |
|---|---|---|---|
| Menu | `.rail` | 106 px | "Mais" ativo (`aria-current="page"`) |
| Lista | `.queue` | 360 px, fundo papel, rolagem própria | topo, aviso, grupos, frase para o Claude |
| Leitura | `.read` | o resto (974 px) | o item aberto |

```
┌────────┬───────────────┬──────────────────────────────┐
│ .rail  │ .queue        │ .read                        │
│        │  .head.sub    │  article.scroll              │
│        │  .note.invite │    .dhead  (⋯, à direita)    │
│        │  .group       │    header.title              │
│        │    .gh        │    p.long ou .note.problem   │
│        │    .row       │    dl.facts2                 │
│        │  .group …     │    section.pair …            │
│        │  .say         │    details.more              │
│        │               │  .bar (só em Conferir)       │
└────────┴───────────────┴──────────────────────────────┘
```

A raiz é `div.split`, com `has-item` quando há algo aberto. Em `App.tsx`, `inItem` também precisa valer para `alertas`: é ele que esconde o menu de baixo no celular.

**Endereços:**
| Endereço | Coluna de leitura |
|---|---|
| `#/alertas` | no computador, abre o primeiro da lista (`useFirstOpen`); no celular, só a lista |
| `#/alertas/<id>` | o alerta, ou a conferência, se ele espera por isso |
| `#/alertas/instalar` | Instalar, ou Primeira instalação, se o código nunca rodou |
| `#/alertas/chave` | Troca da chave |
| `#/alertas/parou` | Código parado |

**A coluna de leitura,** igual em todas as telas:
- `article.scroll`: margem de 36 px em cima, 56 px dos lados e 40 px embaixo; **32 px entre uma parte e outra** (é o `gap`, não ponha `margin`).
- `.dhead`: voltar, nome e menu. Use `DetailBar`. No computador só o ⋯ aparece, no canto, a 34 px do topo. Nas telas sem menu (Instalar, Troca da chave, Código parado), `items={[]}`.
- `header.title`: um `<p>` cinza em cima e o `<h1 tabIndex={-1}>` de 38 px embaixo.
- `section.pair` com **um** `<div>` dentro: linha em cima, 24 px de respiro, `<h2>` e o conteúdo.

**Títulos:** `h1` na lista ("Alertas por e-mail") e `h1` na leitura, como nas outras telas. Cada grupo e cada parte é `h2`. Não há `h3`.

**O que já existe e deve ser usado:**
| Peça | De onde |
|---|---|
| `SubHead` | `More.tsx` |
| `Group`, `DetailBar`, `Menu`, `ask`, `Toast`, `Icon`, `LoadFailure`, `Failure` | `ui.tsx` |
| `SayPhrase` | `Approved.tsx` |
| `openItem`, `closeItem`, `useFirstOpen`, `useListScroll`, `useItemFocus` | `nav.ts` |

**O que muda nas peças que já existem:**
- `SubHead` ganha `action?: ReactNode`. Com ela, "Mais" e a ação ficam em uma linha `.sh`. Sem ela, nada muda nas outras telas.
- `Icon` ganha `mail`, com o traço `M3 6h18v12H3zM3.5 7l8.5 6.5L20.5 7`.
- `ask` ganha `only?: boolean`, que esconde o botão Cancelar. É para a Ajuda.

**O CSS novo, inteiro** (no fim de `styles.css`):
```css
/* Alertas por e-mail (docs/design/alertas/regras/layout.md) */
.head.sub > .sh { width: 100%; }
.facts2 .two { grid-column: span 2; } /* "Quem envia": um endereço não cabe em uma coluna */
@media (max-width: 363px) { .facts2 .two { grid-column: auto; } } /* aqui só há uma coluna */
.note .ph-say { font: 600 18px/1.4 var(--serif); margin: 12px 0 4px; }
.pair .help + .cutrows { margin-top: 14px; }
.cutrows li.whole { display: block; } /* a chave criada ocupa a linha toda */
.first-steps { padding: 8px 20px 24px; } /* lista vazia, no celular */
```

## Mais

Imagens: [Mais](../telas/Mais.png) ([html](../html/Mais.html)) · [Mais-c](../telas/Mais-c.png) ([html](../html/Mais-c.html))

Só entra uma linha em `ul.records.menu-list`, **a segunda, logo depois de Buscas**. A ordem fica: Buscas, Alertas por e-mail, Critérios, Lixeira, Acesso do Claude, Sair.

- `<a href="#/alertas">` com `<Icon name="mail" size={24} />`, `<b>Alertas por e-mail</b>`, um `<small>` e `<Icon name="next" />`. A linha tem 76 px de altura no mínimo.
- O `<small>` muda com a situação. Os textos estão em [alertas.md](alertas.md#o-texto-em-mais).
- O `<small>` é cinza sempre, mesmo com problema. Quem avisa é Novas.

CSS novo: nenhum.

## Lista

Imagens: [Main](../telas/Main.png) ([html](../html/Main.html)) · [Lista-c](../telas/Lista-c.png) ([html](../html/Lista-c.html)) · [Situacoes](../telas/Situacoes.png) ([html](../html/Situacoes.html))

`section.queue` com `aria-label="Alertas por e-mail"`. De cima para baixo:

1. **Topo,** `SubHead` com `action`:
   - linha `.sh`: "Mais" à esquerda (`a.ghost.flush`, ícone `back`) e "Como funciona" à direita (`button.ghost`, ícone `ask`);
   - `h1` "Alertas por e-mail", 20 px, e `p` "Vagas que chegam no seu Gmail", 14 px.
2. **Um aviso, no máximo,** `div.note.invite`: `<div><b>…</b><p>…</p></div>` e um `a.btn` (neutro, **não** `.dark`). Fundo porcelana, 20 px dos lados. Qual aviso aparece está em [alertas.md](alertas.md#os-avisos-da-lista). Com a tela dele aberta, o botão tem `aria-current="true"`.
3. **Grupos,** com `Group`, sempre nesta ordem: Precisam de atenção, Aguardando instalação, Parados, Funcionando, Pausados. Grupo vazio não aparece. Os grupos começam abertos (sem `id`).
4. **Linha de um alerta,** `button.row`, com até três textos, um por linha:
   - `.tt`: o nome;
   - `.need` (caramelo, 600): só em Precisam de atenção, diz o problema;
   - `.me` (cinza, 14 px): o resto.
   - O aberto tem `aria-current="true"`, e o fundo fica porcelana.
5. **Frase para o Claude,** `SayPhrase`, no fim. Título "Para criar outro alerta, peça ao Claude"; frase "Cria um alerta para as vagas do Indeed"; apoio "Ele lê alguns e-mails, prepara a leitura e põe aqui para você conferir.".

Com nada aberto, a leitura mostra `<p className="placeholder">Escolha um alerta da lista.</p>`.

CSS novo: `.head.sub > .sh`.

## Vazio

Imagens: [Vazio](../telas/Vazio.png) ([html](../html/Vazio.html)) · [Vazio-c](../telas/Vazio-c.png) ([html](../html/Vazio-c.html))

- **Lista:** o topo; `p.empty` "Nenhum alerta ainda."; e `SayPhrase` com título "Peça ao Claude" e frase "Cria um alerta para as vagas do LinkedIn". Sem aviso e sem grupo.
- **Leitura,** sem `.dhead`, porque não há para onde voltar:
  1. `header.title`: "Nenhum alerta ainda" e `h1` "Receba aqui as vagas que chegam por e-mail".
  2. `p.long` com a explicação.
  3. `section.pair`, `h2` "Como fica" e `ul.cutrows` com três linhas, **sem botão**.
- **No celular só há a lista,** porque `.split .read` some sem item aberto. Os três passos de "Como fica" entram no fim da `.queue`, em `div.first-steps.only-compact > ul.cutrows`, sem `h2`, sem `h1` e sem o `p.long`. Use o mesmo componente nos dois lugares.

CSS novo: `.first-steps`.

## Ajuda

Imagens: [Ajuda](../telas/Ajuda.png) ([html](../html/Ajuda.html)) · [Ajuda-c](../telas/Ajuda-c.png) ([html](../html/Ajuda-c.html))

Uma janela por cima da tela, aberta por "Como funciona". Use `ask({ title: 'Como funciona', body, confirm: 'Entendi', only: true })`.

1. `h2` "Como funciona".
2. `p` com uma frase.
3. `ul.ticks` com seis linhas: `span.dot`, e um `div` com `<b>` e `<small>`.
4. `.acts.end` com **um** botão, `.btn.dark` "Entendi".

- `dialog.ask`: 480 px de largura, 26 px por dentro. No celular, a tela menos 32 px.
- Fecha com "Entendi", Esc ou um toque fora. O foco volta para "Como funciona".
- Em tela baixa, a janela rola por dentro. O `<dialog>` do navegador já faz isso.
- **O HTML usa um `div` com posição fixa. Não copie:** o `ask` já cuida do fundo escuro, do foco e do Esc.

CSS novo: nenhum.

## Alerta

Imagens: [Main](../telas/Main.png) ([html](../html/Main.html)) · [Alerta-c](../telas/Alerta-c.png) ([html](../html/Alerta-c.html)) · com problema: [Parou](../telas/Parou.png) ([html](../html/Parou.html)) · [Parou-c](../telas/Parou-c.png) ([html](../html/Parou-c.html))

**Funcionando,** de cima para baixo em `article.scroll`:
1. `DetailBar`: nome do alerta no meio (só aparece no celular) e o menu ⋯ com Pausar, Mudar o nome e Apagar, nesta ordem. Apagar é o único `danger`.
2. `header.title`: "Criado pelo Claude em 20/12" e `h1` "Vagas do LinkedIn".
3. `p.long` com a situação em uma frase.
4. `dl.facts2`, três fatos: Últimos 7 dias, Último e-mail, Quem envia. Cada um é `div > dt + dd`, e o apoio é `<small>` **dentro** do `dd`. "Quem envia" tem a classe `two`.
5. `section.pair`, `h2` "No último e-mail":
   - `ul.cutrows`, até **4** vagas. Cada `li` tem `div` com `<b>` título, `<small>` empresa, lugar e o que aconteceu, e, se foi cortada, `p.why` com o motivo; à direita, `a.ghost.flush` com ícone `link`, "Abrir o anúncio".
   - `.out2`: "Mostrar mais 2" (`button.ghost.flush`) e "Ver a leitura em Buscas" (`a.ghost.flush`, ícone `list`).
6. `section.pair`, `h2` "Depois de ler": `div.watch-box > label.switch.wide`, com `<span>` texto e `<small>`, e a caixa de marcar à direita. É a mesma peça de Acompanhadas.
7. `details.more`: `summary` "Ver o código deste alerta" e `textarea.code`, `readOnly`, 12 linhas, `spellCheck={false}`, com `aria-label`. Fechado ao abrir a tela.

Não há `.bar` nem botão escuro: aqui não há nada a decidir.

**Com problema,** muda isto:
- No lugar do `p.long` entra `div.note.problem`, antes dos fatos: `<b>`, `<p>`, `<p className="ph-say">` com a frase entre aspas, `<small>`, e `.acts` com **um** `.btn.dark` "Copiar o pedido" (ícone `copy`). À direita no computador; embaixo, na largura toda, no celular.
- Fatos: Última leitura boa, Último e-mail, Quem envia.
- "No último e-mail" vira "Na última leitura boa", com **2** vagas à vista e "Mostrar mais 3". Sem "Ver a leitura em Buscas".

CSS novo: `.facts2 .two`, `.note .ph-say`.

## Conferir

Imagens: [Conferir](../telas/Conferir.png) ([html](../html/Conferir.html)) · [Conferir-c](../telas/Conferir-c.png) ([html](../html/Conferir-c.html))

1. `DetailBar` e `header.title`, como em Alerta. Em cima do `h1`: "Criado pelo Claude hoje, 9h05".
2. `p.long`: "Confira se está certo. O alerta só entra no código depois do seu sim."
3. `dl.facts2`: E-mails conferidos, Vagas achadas, Quem envia (`two`).
4. `section.pair`, `h2` "O que o Claude leu": `p.help` dizendo com qual e-mail comparar, 14 px de respiro, e `ul.cutrows` com **todas** as vagas da amostra, sem "Mostrar mais". Cada uma com "Abrir o anúncio".
5. "Depois de ler" e "Ver o código deste alerta", como em Alerta.
6. **`.bar`, fora do `article`,** sempre à vista: primeiro `button.btn` "Pedir correção", depois `button.btn.dark` "Está certo".

- Medidas da barra: 81 px de altura e botões de 48 px no computador. Abaixo de 1.000 px, grudada embaixo, com os dois botões de 56 px dividindo a largura.
- **"Está certo" é escuro, não verde.** Verde é só para o passo que avança uma candidatura.
- Com a correção de um alerta que já funciona, a tela é a mesma.

CSS novo: `.pair .help + .cutrows`.

## Instalar

Imagens: [Instalar](../telas/Instalar.png) ([html](../html/Instalar.html)) · [Instalar-c](../telas/Instalar-c.png) ([html](../html/Instalar-c.html))

1. `DetailBar` sem menu, com "Instalar o código".
2. `header.title`: "Um código só, com todos os alertas" e `h1` "Instalar a versão 4".
3. `dl.facts2`, quatro fatos, nenhum com `two`: Versão nova, Instalada, Última execução, Chave. No celular, dois por linha.
4. `section.pair`, `h2` "O que fazer", `ul.cutrows` com três passos. O número faz parte do texto ("1. Copie o código"):

   | Passo | Botão |
   |---|---|
   | 1. Copie o código | `.btn.dark`, ícone `copy`, "Copiar o código" |
   | 2. Cole no lugar do antigo | `a.btn`, ícone `link`, "Abrir o Apps Script" |
   | 3. Espere a próxima execução | nenhum |
5. `details.more` "Ver o código", `textarea.code` de 16 linhas.

Sem `.bar`: os botões ficam ao lado do passo a que pertencem. No celular, cada botão vai para baixo do texto e ocupa a largura toda (`.cutrows .btn` já faz isso).

CSS novo: nenhum.

## Primeira instalação

Imagens: [Primeira](../telas/Primeira.png) ([html](../html/Primeira.html)) · [Primeira-c](../telas/Primeira-c.png) ([html](../html/Primeira-c.html))

1. `DetailBar` sem menu, com "Como começar".
2. `header.title`: "Alertas por e-mail" e `h1` "Instalar pela primeira vez".
3. `p.long`: "São uns 10 minutos, no computador. Depois, só cole o código de novo quando um alerta mudar."
4. `section.pair`, `h2` "O que fazer", `ul.cutrows` com seis passos:

   | Passo | Botão |
   |---|---|
   | 1. Copie o código | `.btn`, `copy`, "Copiar o código" |
   | 2. Cole em um projeto novo | `a.btn`, `link`, "Abrir o Apps Script" |
   | 3. Cole as permissões | `.btn`, `copy`, "Copiar as permissões" |
   | 4. Crie a chave | `.btn` "Criar chave". Depois de criada, `<span className="none">Criada hoje</span>` |
   | 5. Guarde a chave | nenhum |
   | 6. Autorize e ligue | nenhum |
5. **A chave criada** entra como uma linha a mais, entre o 4 e o 5: `li.whole > div.note.secret` com `role="status"`, igual à de Acesso do Claude. `<b>`, `<code>`, e `.acts` com `.btn.dark` "Copiar" e `.btn` "Já copiei". "Já copiei" tira a linha.
6. Depois da lista, no mesmo `div`, `.note` "O que o Google vai pedir", **sem botão**.
7. `details.more` "Ver o código".

**Só há um botão escuro na tela: o "Copiar" da chave,** porque ela não aparece de novo. Os dos passos são todos neutros.

Nesta situação a lista mostra o aviso "Falta instalar o código".

CSS novo: `.cutrows li.whole`.

## Código parado

Imagens: [Codigo-parou](../telas/Codigo-parou.png) ([html](../html/Codigo-parou.html)) · [Codigo-parou-c](../telas/Codigo-parou-c.png) ([html](../html/Codigo-parou-c.html))

1. `DetailBar` sem menu, com "O código parou".
2. `header.title`: "Última execução hoje, 9h" e `h1` "O código não roda desde as 9h".
3. `.note.problem`, **sem botão**: "Nenhum alerta está sendo lido".
4. `section.pair`, `h2` "O que fazer", três passos:

   | Passo | Botão |
   |---|---|
   | 1. Abra o projeto | `a.btn.dark`, `link`, "Abrir o Apps Script" |
   | 2. Ligue de novo | nenhum |
   | 3. Não voltou? Peça ao Claude | `.btn`, `copy`, "Copiar o pedido" |

Na lista, o grupo Funcionando dá lugar a Parados, e o `.me` diz "Última leitura: hoje, 8h12".

CSS novo: nenhum.

## Troca da chave

Imagens: [Chave](../telas/Chave.png) ([html](../html/Chave.html)) · [Chave-c](../telas/Chave-c.png) ([html](../html/Chave-c.html)) · vencida: [Chave-vencida](../telas/Chave-vencida.png) ([html](../html/Chave-vencida.html)) · [Chave-vencida-c](../telas/Chave-vencida-c.png) ([html](../html/Chave-vencida-c.html))

1. `DetailBar` sem menu, com "Trocar a chave".
2. `header.title`:

   | | Em cima | `h1` |
   |---|---|---|
   | Perto de vencer | A chave de agora vale até 12/01 | Trocar a chave |
   | Vencida | As vagas por e-mail não chegam mais | A chave venceu em 12/01 |
3. Perto de vencer: `p.long`. Vencida: `.note.problem` sem botão, no mesmo lugar.
4. `section.pair`, `h2` "O que fazer", três passos:

   | Passo | Botão |
   |---|---|
   | 1. Crie a chave nova | `.btn.dark` "Criar chave" |
   | 2. Troque no Apps Script | `a.btn`, `link`, "Abrir o Apps Script" |
   | 3. Espere a próxima execução | nenhum |

- Criada a chave, a linha `li.whole` com `.note.secret` entra **logo depois do passo 1**, como na primeira instalação, e "Criar chave" vira "Criada hoje". O botão escuro passa a ser o "Copiar".

CSS novo: nenhum além do de Primeira instalação.

## Novas

Imagens: [Novas](../telas/Novas.png) ([html](../html/Novas.html)) · [Novas-c](../telas/Novas-c.png) ([html](../html/Novas-c.html)) · [Novas-parou](../telas/Novas-parou.png) ([html](../html/Novas-parou.html)) · [Novas-parou-c](../telas/Novas-parou-c.png) ([html](../html/Novas-parou-c.html))

- **O aviso** é um `div.note` na `.queue`, depois das abas (`DecideViews`) e do aviso da busca do hub, se houver, e antes do primeiro grupo. `<div><b>…</b><p>…</p></div>` e um `a.btn` neutro.
- **Um aviso de alerta por vez,** mesmo com vários problemas. A ordem está em [alertas.md](alertas.md#o-aviso-em-novas).
- **A vaga que veio de um alerta** diz isso no `.me` da linha, depois do lugar: "Porto Névoa. Remoto. LinkedIn, por e-mail.". Nada mais muda na linha.

CSS novo: nenhum.

## Acesso do Claude

Imagens: [Acesso](../telas/Acesso.png) ([html](../html/Acesso.html)) · [Acesso-c](../telas/Acesso-c.png) ([html](../html/Acesso-c.html))

- A chave dos alertas é mais um `li` em `ul.records`: `<b>` "Alertas por e-mail", `<p>` "Entregar vagas dos alertas", `<small>` com validade e último uso, e `button.ghost.red` "Revogar".
- **"Nova chave" não muda:** a permissão dos alertas não aparece entre as caixas de marcar.
- O nome da tela continua "Acesso do Claude".

Código: só o texto da permissão em `web/src/api.ts`. CSS novo: nenhum.

## Buscas

Imagens: [Buscas-alertas](../telas/Buscas-alertas.png) ([html](../html/Buscas-alertas.html)) · [Buscas-alertas-c](../telas/Buscas-alertas-c.png) ([html](../html/Buscas-alertas-c.html))

- **Na lista,** uma linha por dia: `.tt` "Hoje, por e-mail", `.count` com quantas ficaram, `.me` "6 vagas lidas, 2 ficaram". Fica acima da busca das 6h do mesmo dia.
- **Aberta,** é o mesmo detalhe de uma busca do hub (`ul.fun`), com quatro diferenças:
  1. Em cima do `h1`: "Hoje, até 9h. Chegou no seu e-mail".
  2. Se algum alerta não foi lido, `.note` antes do caminho: "1 alerta não foi lido" e `a.btn` "Ver o alerta".
  3. Na primeira linha do caminho, o apoio é "Em 1 e-mail do LinkedIn".
  4. No fim, antes de "Mudar o que é cortado", um `a.ghost.flush` com ícone `mail` por alerta que trouxe vaga: "Ver o alerta do LinkedIn".
- As barras têm a largura proporcional ao total lido, como hoje.

CSS novo: nenhum.

## Situações

Imagens: [Situacoes](../telas/Situacoes.png) ([html](../html/Situacoes.html)) · [Situacoes-c](../telas/Situacoes-c.png) ([html](../html/Situacoes-c.html))

Todas as linhas que a lista pode mostrar:

| Situação | Grupo | `.need` | `.me` |
|---|---|---|---|
| `conferir` | Precisam de atenção | Confira o que o Claude leu | Criado hoje, 9h05 |
| `nao_le` | Precisam de atenção | Não consigo ler desde 28/12 | Última leitura boa: 27/12 |
| `aguardando` | Aguardando instalação | | Entra com a versão 4 do código |
| `aguardando`, sem nenhuma execução | Aguardando instalação | | Conferido hoje, 9h05 |
| `parado` | Parados | | Última leitura: hoje, 8h12 |
| `funcionando` | Funcionando | | 14 foram para Novas em 7 dias. Último e-mail hoje, 8h12 |
| `sem_email` | Funcionando | | Sem e-mail desde 10/12 |
| `sem_vagas` | Funcionando | | Sem vagas desde 15/12. Os e-mails de depois não traziam vaga |
| `pausado` | Pausados | | Você pausou em 30/12 |

- Caramelo só nas duas primeiras: são as que pedem algo de você.
- "Sem e-mail" e "Sem vagas" não são problema. Não use `.need` nelas.

## Celular

Imagens: [Lista-c](../telas/Lista-c.png) · [Alerta-c](../telas/Alerta-c.png) · [Conferir-c](../telas/Conferir-c.png) · [Primeira-c](../telas/Primeira-c.png)

Quase tudo já está em `styles.css`. Confira nestas larguras:

| Largura | O que muda |
|---|---|
| 1.001 px ou mais | três colunas |
| 1.000 px ou menos | uma coluna por vez: a lista, ou o item. O topo da lista fica escuro, com texto creme. `.dhead` vira uma faixa de 52 px no alto, com voltar, nome e ⋯. `h1` de 31 px. Margem dos lados de 20 px e 22 px entre as partes. Em Conferir, a `.bar` gruda embaixo |
| 760 px ou menos | o menu vai para baixo, e some com um item aberto. Botões de `.note`, `.say` e `.cutrows` ocupam a largura toda. `.out2` põe um link por linha |
| 363 px ou menos | `dl.facts2` fica com uma coluna, e `.two` volta a ocupar só uma |

- **Área de toque:** 44 px no mínimo em tudo o que se toca. `.btn` tem 48, `.ghost` e `summary` têm 44, e os botões da `.bar` no celular têm 56. Medido nas telas: nenhum abaixo de 44. No interruptor, a área é o `label` inteiro.
- **Nada passa da largura da tela.** Medido de 360 a 1.440 px. Nome, remetente e link longos quebram a linha; o código rola dentro do `textarea`.
- **Voltar** leva à lista na posição em que estava (`useListScroll`), e o botão de voltar do aparelho faz o mesmo.
- **Foco:** ao abrir um item, vai para o `h1` da leitura (`useItemFocus`).
