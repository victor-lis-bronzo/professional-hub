# Empresas: como funciona

Três abas: as que eu **acompanho**, as que o Claude **sugeriu** e **todas**. Só existe uma página de empresa, aberta de qualquer aba.

## O que muda na página da empresa

- **Minha nota** sobe para o topo, embaixo do nome. Sem nota: “+ Dar minha nota”.
- **Acompanhar esta empresa** é uma chave só. Embaixo: “O hub procura vagas nela todo dia”, “O Claude olha quando você pedir” ou “Falta a página de vagas”. Some a escolha de prioridade: toda empresa é lida uma vez por dia.
- **Páginas de vagas** e **Pesquisa da empresa** usam o mesmo desenho: lista de links, uma linha de situação, “Adicionar” embaixo e caixa que abre por cima.
- Some o formulário aberto “Adicionar fonte / Reconhecer” e o nome do sistema que hospeda a página.

## Situação de uma página de vagas

- **Lida hoje, 6h10. 12 vagas abertas, 2 novas:** Deu tudo certo.
- **Leitura pela metade:** “Li 40 vagas, mas a página tem mais”. Vai para “Precisam de atenção”.
- **Não consegui ler:** Com o motivo em palavras comuns e desde quando. Vai para “Precisam de atenção”.
- **Só quando você chamar o Claude:** O hub não abre a página. Mostra quando o Claude viu pela última vez.
- **Ainda não lida:** “A primeira leitura é amanhã, 6h”.
- **Pausada:** Só aparece quando a chave da empresa está desligada.

## Adicionar empresa

- Com endereço, “Continuar” faz o mesmo teste de “Adicionar página de vagas” e só cria a empresa quando a pessoa confirma.
- Sem endereço, cria a empresa e abre a página dela, com “Nenhuma página de vagas ainda”. Na lista, entra em “Precisam de atenção” com **“Falta a página de vagas”**.
- Nome que já existe: “Você já tem esta empresa. Abrir?”. Se ela está em Sugeridas, adicionar vale como “Acompanhar”.

## A frase do topo

Mostra só as partes que existem: “O hub lê 24, 4 só com o Claude, 1 sem página”.

## Menu “⋯” de cada página

- Testar agora, Trocar o endereço, Remover. Na fase 3, também Ajuste avançado. Remover pede confirmação e não apaga vagas.

## Adicionar página de vagas

- **Testar** vem sempre antes de Adicionar. O teste não salva nada e desiste depois de 20 segundos.
- Mostra até 3 exemplos para a pessoa reconhecer. Se não são dela, “Voltar” troca o endereço.
- **Fase 3:** entra o link “Ajuste avançado” embaixo do endereço, e também quando o teste não acha nada ou acha só uma parte. Antes disso, ele não aparece.
- Endereço repetido: “Esta página já está na Empresa Aurora”. Endereço inválido: “Cole o endereço completo, começando com https://”.
- Se a pessoa mudar o endereço depois do teste, precisa testar de novo.
- Os campos do ajuste avançado são os mesmos na tela e no MCP. O Claude pode preenchê-los quando o usuário pedir.
- O servidor recusa endereço interno ou que redirecione para dentro da rede.

## Sugeridas

- Só entram pela conversa “Dá uma varrida nas empresas”.
- **Acompanhar**: um toque adiciona a empresa e a página de vagas dela. **Não quero**: não volta a ser sugerida. Os dois têm Desfazer.
- O nome abre a página da empresa, com “Não quero” e “Acompanhar” na barra de baixo.
- Toda sugestão tem motivo, três notas e o aviso de quem consegue ler a página.

## Pelo Claude

- “Adiciona a Empresa Aurora às acompanhadas”: uma chamada cria a empresa, a página e testa. Só com empresas que o usuário citou.

## Não faça

- Não escreva “fonte”, “watchlist”, “adaptador”, “plataforma”, “prioridade”, “observar” ou “reconhecer”.

## Código que já existe

- `Companies.tsx`, `Watchlist.tsx`, `Research.tsx`. A tabela de fontes continua; muda só o nome na tela.
- Falta criar: situação “sugerida”, testar sem salvar, leitura parcial, campos do ajuste avançado.
