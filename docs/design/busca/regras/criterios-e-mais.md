# Critérios e Mais: como funciona

Os cortes saem daqui. Não existe outra tela de regras: **marcado aparece, desmarcado é cortado**.

## O que eu quero ver

- Quatro perguntas: área, nível, contrato e onde. Substitui os campos Contrato, Nível e Home office do critério de vaga atual.
- É um cartão fixo no topo da lista de critérios. Não dá para apagar nem desligar.
- No celular, Mais › Critérios abre a lista; “Editar” abre o critério; Voltar leva à lista. “Novo critério” e “Fluxo” continuam como hoje.
- Cada grupo precisa de pelo menos uma opção marcada. Sem nenhuma: “Marque ao menos uma área”.
- A cidade só aparece se Híbrido ou Presencial estiver marcado. Sem cidade, vale qualquer lugar.
- As palavras de cada área ficam no servidor e têm testes. Não aparecem na tela.

## Nível

- A tela diz a verdade: marcado aparece, desmarcado é cortado. Como Pleno começa marcado, ele passa sem aviso.
- Título com dois níveis passa se um deles estiver marcado.
- Título sem nível passa.
- Contrato segue a mesma regra: anúncio que só cita PJ é cortado se PJ está desmarcado.

## Ao salvar

- O hub conta o efeito antes e pergunta se aplica ao que já foi lido. “Só daqui em diante” também salva.
- Se nada muda, salva direto e avisa “Salvo”.
- Vaga com interesse, com nota ou já decidida nunca é mexida.
- A mudança entra no histórico do critério, com Desfazer.

## Pelo Claude

- Ele só muda critério quando o usuário pede na conversa. Os campos são os mesmos.

## Mais

- **Buscas** é o primeiro item. No computador, “Mais” continua abrindo esta lista; Buscas abre com a lista de buscas à esquerda.
- “Acesso do MCP” passa a se chamar “Acesso do Claude”.

## Código que já existe

- `Criteria.tsx`, `CriteriaFlow.tsx`, `More.tsx`. O fluxo dos critérios passa a mostrar os quatro cortes.
