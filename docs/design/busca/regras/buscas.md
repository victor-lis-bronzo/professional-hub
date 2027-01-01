# Buscas: como funciona

É aqui que se confere o trabalho do hub: **o que foi lido, o que ficou e por que o resto saiu**. Junta o que hoje está em Coletadas e em Cobertura.

## Uma linha por busca

- Uma busca é uma rodada: a leitura diária do hub ou um pedido ao Claude. O número à direita é quantas ficaram.
- **“Busca vagas para mim”** não tem cortes: mostra quantas foram para decidir, quantas ele acha que não servem e quantas ficaram para depois.
- **“Dá uma varrida nas empresas”:** o número à direita é o de vagas novas. Dentro, duas linhas: “2 vagas novas”, que abre Novas, e “3 empresas sugeridas”, que abre Sugeridas.
- “Faz os currículos das aprovadas” não entra em Buscas.
- “Bem menos que o normal”: leu menos da metade da média das últimas 7 buscas do mesmo tipo, ou leu zero.
- Na fase 1 não há abas. Na fase 3 entram Tudo, Empresas e Sites, como na tela de sites.

## O caminho até você

- Cada linha é um corte, na ordem em que o hub aplica. Uma vaga conta em um corte só: o primeiro que a tirou.
- A soma sempre fecha: lidas, menos cortes, igual às que ficaram. Se não fechar, é defeito.
- Corte com zero vagas não aparece. As barras são proporcionais ao total lido.
- “Você já tinha visto” não abre lista.

## Regras do corte

- **Já vista:** Mesmo endereço, ou mesma empresa, título e local.
- **Outra área:** O título cita uma área desmarcada e nenhuma das marcadas. O motivo sempre traz a palavra: “O título diz ‘Suporte’”. Se o título não cita área nenhuma, vai para “O título não diz se serve”.
- **Nível:** O título diz um nível desmarcado em Critérios, inclusive abreviado, como “Sr”. Com dois níveis, como “Pleno/Sênior”, fica se um deles estiver marcado.
- **Contrato:** Só quando o anúncio diz, e nenhum dos citados serve.
- **Local:** Presencial ou híbrido fora das cidades aceitas.
- **Falta informação:** Nunca corta.

## Trazer de volta

- Um botão só faz as duas coisas: põe a vaga em Novas e anota que o corte foi errado.
- Tem Desfazer no lugar da linha, enquanto a tela estiver aberta.
- Os números da busca não mudam: ela conta o que aconteceu naquele dia. A linha do corte ganha “1 trazida de volta”.

## Conferir 10 cortes

- Aparece uma vez por semana, com 10 vagas sorteadas dos cortes. Some depois de conferida ou na semana seguinte.
- “Foi errado” traz a vaga de volta. Dá para parar no meio e continuar.
- No fim: “Pronto. 9 certos, 1 errado”. Com 2 ou mais erros do mesmo corte, oferece “Mudar o que é cortado”.

## Por quanto tempo

- Endereço, título, corte e motivo ficam para sempre. O texto do anúncio cortado é apagado depois de 90 dias; aí a tela diz “O texto não está mais guardado” e mantém o link.

## Não faça

- Não escreva “lote”, “funil”, “coletor”, “filtro” ou “cobertura” na tela.
- Não mostre leitura parcial como completa, nem zero quando a leitura falhou (BR-043).

## Fase 2, títulos em dúvida

- Um modelo no Groq passa a olhar os títulos em dúvida. Aparece como mais um corte: “−2 recusadas pelo título, por IA”, com o motivo em cada vaga e “Trazer de volta” igual.
- Se o Groq falhar ou passar do limite gratuito, nada é cortado: os títulos ficam em dúvida.

## Código que já existe

- `Collected.tsx` e `Coverage.tsx` saem; os motivos por vaga já são guardados.
- Já existem o registro de cada busca do hub, a contagem por corte e o corte por área. Falta criar: a tela de Buscas, o registro das buscas feitas pelo Claude, o Desfazer do “Trazer de volta” e a conferência semanal.
