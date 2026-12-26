---
title: "Manter meu perfil profissional no hub e poder levá-lo embora"
type: requirement
id: REQ-008
priority: must
status: active
rules: ["[[br-025-agente-acessa-o-perfil-inteiro]]", "[[br-026-agente-pergunta-antes-de-mudar-o-perfil]]", "[[br-027-perfil-nao-guarda-conteudo-sigiloso]]", "[[br-028-usuario-define-categorias-do-perfil]]", "[[br-017-curriculo-so-com-fatos-do-dossie]]"]
tags: [business]
sources: []
related: ["[[catalog]]"]
created: 2026-12-26
updated: 2026-12-26
---

# REQ-008 — Manter meu perfil profissional no hub e poder levá-lo embora

## Necessidade
**Como** [[usuario]], **eu preciso** guardar e editar no hub o que sou profissionalmente, sozinho ou com a ajuda do agente, **para** ter um lugar só como fonte dos currículos e poder sair sem perder nada.

## Regras relacionadas
- [[br-025-agente-acessa-o-perfil-inteiro]] — O agente autorizado pode ler, editar, importar e exportar o perfil inteiro sem pedir liberação.
- [[br-026-agente-pergunta-antes-de-mudar-o-perfil]] — O que o agente pergunta antes de mudar.
- [[br-027-perfil-nao-guarda-conteudo-sigiloso]] — O que nunca entra no perfil.
- [[br-028-usuario-define-categorias-do-perfil]] — Quem organiza as categorias.
- [[br-017-curriculo-so-com-fatos-do-dossie]] — O currículo usa só os fatos do dossiê, que agora fica no perfil.

## Critérios de aceite

### Critério 1
- **Dado** que o usuário tem o dossiê em uma pasta
- **Quando** pede ao agente para levar tudo para o hub
- **Então** os itens aparecem no perfil, com a origem, e ele pode desfazer a importação inteira de uma vez.

### Critério 2
- **Dado** que o perfil já foi importado
- **Quando** o agente importa a mesma pasta de novo
- **Então** nada se repete, e o que o usuário editou ou mandou para a lixeira continua como ele deixou.

### Critério 3
- **Dado** que o usuário quer deixar de usar o hub
- **Quando** pede ao agente para salvar tudo na pasta, ou baixa o perfil
- **Então** recebe todos os itens, sem perder nenhuma informação.

### Critério 4
- **Dado** que um item é interno
- **Quando** o agente monta um currículo
- **Então** o item não aparece nele.

## Fora de escopo
- Publicar o perfil em redes sociais.
- Guardar imagens e arquivos no perfil.
