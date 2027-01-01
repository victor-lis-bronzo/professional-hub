# Decidir: como funciona

Duas abas, uma diferença só: **Para decidir** já tem nota do Claude; **Novas** ainda não tem nota. Uma vaga aparece em uma tela só.

## O número da aba “Para decidir”

Soma “Já tem currículo”, tamanho da empresa, “Falta saber algo” e “O Claude sugere descartar”. “Empresa abaixo do seu mínimo” e “Descartadas” ficam fora da soma e começam fechados.

## Grupos de “Para decidir”, nesta ordem

- **Já tem currículo:** Só existe se houver vaga ainda não aprovada com currículo pronto (BR-040). Aprovar leva direto a “Currículo pronto”, em Candidaturas.
- **Empresa pequena e local, Empresa média…:** Um grupo por critério de tamanho em uso, com o nome dele. Sem critério de tamanho, um grupo só: “Vagas”. Dentro, maior nota primeiro.
- **Falta saber algo:** Falta nota em horário, benefícios ou reputação. Mostra “sem nota” e o que se sabe. Dá para aprovar assim.
- **O Claude sugere descartar:** A vaga já tinha nota no hub e o Claude mudou de ideia, ou o usuário a registrou. Motivo no topo. “Descartar” ou “Manter na lista”, que tira a sugestão (BR-011). “Descartar os 2” abre a caixa que já existe, com cada vaga, o motivo e a marcação.
- **Empresa abaixo do seu mínimo:** Substitui a aba Reavaliar. “Liberar esta vaga” pede o motivo; o botão da caixa só liga com ele preenchido (BR-038). “Descartar” manda para Descartadas.
- **Descartadas:** Dentro da vaga, “Voltar para decidir”, sem prazo. Ela volta para o grupo que cabe a ela hoje: se a empresa segue abaixo do mínimo, volta para esse grupo.

## Título da opinião, pela nota

- **8 a 10:** Combina com você
- **6 e 7:** Combina em parte
- **Até 5:** Combina pouco

## Aprovar e descartar

- Só existem na tela. O Claude nunca aprova nem descarta (BR-039).
- **Aprovar** tira a vaga de Decidir na hora; ela passa a viver em Candidaturas, até o fim.
- **Descartar** não pergunta o motivo. O motivo é opcional: na vaga descartada, “⋯ › Anotar motivo”.
- A próxima abre sozinha. O aviso traz **Desfazer** por 6 segundos.
- Os atalhos A e D continuam no computador.

## O número da aba “Novas”

Conta só as que esperam o seu toque. Interesse, dúvida e não servem têm número próprio no título do grupo.

## Grupos de “Novas”, nesta ordem

- **Você tem interesse:** O Claude começa por estas. Tocar abre a vaga, com “Tirar da lista” no lugar dos dois botões.
- **As que mais combinam primeiro:** O negrito é sempre o motivo da posição: “Júnior e remoto”, “Usa Go”, “Esperando há 8 dias”. O que falta no anúncio fica em texto normal. De cada 10, 2 são as mais antigas.
- **O título não diz se serve:** O hub não conseguiu decidir pelo título. Mesmos botões.
- **O Claude acha que não servem:** Ele leu a vaga nova e não quis sugerir. O motivo aparece na linha. “Não serve” confirma; “Tenho interesse” traz de volta. Só o usuário encerra.
- **Você disse que não servem:** Dentro da vaga, “Voltar para Novas”, sem prazo.

## Os botões de “Novas”

- **Tenho interesse** não aprova: põe na frente para o Claude dar nota.
- **Não serve** tem Desfazer no aviso.
- Nenhum dos dois chama o Claude nem gasta tokens.

## O resumo da vaga nova

- **Quem achou:** Em cima do título: “O hub achou hoje, 6h10” ou “O Claude achou hoje”.
- **De onde vem:** Montado pelo hub com regras, sem IA. Usa as palavras do anúncio, até cerca de 2.000 caracteres.
- **“O anúncio não informa”:** O campo foi procurado e o anúncio não diz.
- **“Não consegui separar”:** O hub não entendeu o formato. Mostra o texto inteiro no lugar.
- **“O texto foi encurtado”:** Aparece só quando algo ficou de fora.

## Os dois links do anúncio

- **Abrir no site da empresa:** Sai do hub.
- **Ver o texto do anúncio:** Abre o texto guardado ali mesmo, embaixo do link.

## Não faça

- Não mostre nota em vaga nova: ela ainda não tem.
- Não use “coletada”, “filtrada”, “ficha” ou “triagem” na tela.
- Não ponha “Acompanhar esta empresa” entre Aprovar e Descartar: ela é uma chave no fim do bloco “A empresa”.

## Código que já existe

- `Jobs.tsx`, `Review.tsx`, `Collected.tsx`, `FactSheet.tsx`, `Ratings.tsx`
- Falta criar: “com interesse”, “o Claude acha que não serve”, voltar atrás em “Não serve”, ordem com motivo e resumo por regra na tela (o servidor já os monta).
