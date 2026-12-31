# Telas, endereços e fases

Nenhum item novo no menu principal. O que muda está dentro das telas que já existem.

## Telas

- **Decidir › Para decidir:** `#/vagas`, já existe
- **Uma vaga:** `#/vagas/ID`, já existe
- **Decidir › Novas:** `#/vagas/novas` e `#/vagas/novas/ID`. O endereço antigo `#/vagas/coletadas` leva para cá
- **Candidaturas:** `#/candidaturas` e `#/candidaturas/ID`, já existem. Aprovada sem currículo: `#/candidaturas/vaga/ID`
- **Empresas › Acompanhadas:** `#/empresas`, passa a ser a primeira aba
- **Empresas › Sugeridas:** `#/empresas/sugeridas`, nova
- **Empresas › Todas:** `#/empresas/todas`
- **Página da empresa:** `#/empresas/ID`. A mesma em qualquer aba
- **Mais › Buscas:** `#/buscas` e `#/buscas/ID`, novas
- **Mais › Buscas › um corte:** `#/buscas/ID/nivel`, nova
- **Conferir 10 cortes:** `#/buscas/conferir`, nova
- **Sites de vagas:** `#/buscas/sites`, fase 3
- **Critérios:** `#/criterio`, já existe

## O que deixa de existir

- Aba Coletadas, aba Watchlist e aba Reavaliar. O conteúdo vai para Novas, Acompanhadas e o grupo “Empresa abaixo do seu mínimo”.
- Tela Cobertura. O que importa dela está em Buscas.
- Prioridade da empresa. Os dados antigos são ignorados.

## Ordem de construção

- **Currículos:** Candidaturas inteira. Não depende da busca e pode vir primeiro.
- **Fase 1:** Decidir inteira (Para decidir, Novas, Empresa abaixo do seu mínimo), Buscas, Empresas inteira (Acompanhadas, Sugeridas, Todas), critérios. Um leitor novo e corte fixo, com cerca de 30 empresas.
- **Fase 2:** Títulos em dúvida lidos por IA (Groq gratuito). Só se passarem de 30 por semana e o modelo passar no teste.
- **Fase 3:** Sites de vagas e ajuste avançado.

## O que não está desenhado

Perfil, Lixeira, Entrevistas, Enviadas, Encerradas, conferência completa do PDF, menus “⋯” (salvo o que as folhas de regras citam) e “Fluxo” dos critérios continuam como hoje, só com as palavras novas.

## Valem em toda tela

- Lista à esquerda e item à direita no computador; um de cada vez até 1.000 px. Menu embaixo até 760 px.
- Alvo de toque com 44 px ou mais; botões de decisão com 56 px.
- Toda ação que se arrepende tem Desfazer no aviso, por 6 segundos, sem perguntar antes. Só pergunta antes o que não tem volta.
- Aviso é lido por leitor de tela (`role="status"`). Depois de decidir, o foco vai para o título do item que abriu.
- “Copiar” copia a frase do Claude. Se o navegador não deixar, mostra o texto selecionado.
- Nunca mostre zero, “nenhuma” ou “carregando” quando a leitura falhou.

## Quando o desenho e a regra discordarem

O desenho manda na aparência e no texto; as regras de negócio da wiki mandam no comportamento. Se os dois discordarem, pare e pergunte.
