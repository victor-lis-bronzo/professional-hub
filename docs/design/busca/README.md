# Design: busca de vagas, empresas e currículos

Desenho aprovado pelo usuário em 2026-12-31, depois de duas rodadas de revisão de UI/UX. Segue o [Balcão](../../design.md). **Nada disto está construído ainda**, e todos os nomes e números são inventados.

Este desenho substitui o de [empresas](../empresas/README.md) onde os dois tratam da mesma tela.

![Como funciona](telas/Main.png)

## Como usar

- `telas/` tem a imagem de cada tela e `html/`, a marcação estática para copiar. Os links entre telas funcionam ao abrir o HTML no navegador; botões não fazem nada.
- `regras/` tem, em texto, tudo o que a tela deve fazer: [decidir](regras/decidir.md), [candidaturas](regras/candidaturas.md), [empresas](regras/empresas.md), [buscas](regras/buscas.md), [critérios e Mais](regras/criterios-e-mais.md), [palavras](regras/palavras.md) e [endereços](regras/enderecos.md).
- O nome que termina em `-c` é a tela no celular (390 px). As outras são de 1.440 px.
- **Quem manda:** a issue diz o que fazer; as [regras de negócio](../../../wiki/business/catalog.md) e a especificação da tela em `wiki/ui-specs/` dizem como se comporta; o desenho diz a aparência e o texto. Se dois discordarem, pare e pergunte.
- **Fases e etapas:** as folhas falam em fases; as issues, em etapas do [plano](../../../wiki/synthesis/plano-da-busca.md). Fase 1 são as etapas 2, 3 e 4; a etapa 1 é a dos currículos; fase 2 é a etapa 5; fase 3 é a etapa 6.

## Telas

### Começo
| Imagem | O que mostra | HTML |
|---|---|---|
| [Main](telas/Main.png) | O caminho de uma vaga | [abrir](html/Main.html) |
| [Conversas](telas/Conversas.png) | Como fica na conversa com o Claude | [abrir](html/Conversas.html) |
| [Palavras](telas/Palavras.png) | Uma palavra para cada coisa | [abrir](html/Palavras.html) |
| [Mapa](telas/Mapa.png) | Telas, endereços e fases | [abrir](html/Mapa.html) |

### Decidir
| Imagem | O que mostra | HTML |
|---|---|---|
| [Decidir](telas/Decidir.png) | Para decidir · computador | [abrir](html/Decidir.html) |
| [Decidir-c](telas/Decidir-c.png) | Para decidir, lista · celular | [abrir](html/Decidir-c.html) |
| [Vaga-c](telas/Vaga-c.png) | Uma vaga com nota · celular | [abrir](html/Vaga-c.html) |
| [Falta-c](telas/Falta-c.png) | Falta saber algo da empresa · celular | [abrir](html/Falta-c.html) |
| [Sugere-c](telas/Sugere-c.png) | O Claude sugere descartar · celular | [abrir](html/Sugere-c.html) |
| [Aprovada-c](telas/Aprovada-c.png) | Logo depois de aprovar a última · celular | [abrir](html/Aprovada-c.html) |
| [Abaixo-c](telas/Abaixo-c.png) | Empresa abaixo do seu mínimo · celular | [abrir](html/Abaixo-c.html) |
| [Liberar-c](telas/Liberar-c.png) | Liberar uma vaga · celular | [abrir](html/Liberar-c.html) |
| [Novas](telas/Novas.png) | Novas · computador | [abrir](html/Novas.html) |
| [Novas-c](telas/Novas-c.png) | Novas, lista · celular | [abrir](html/Novas-c.html) |
| [Nova-c](telas/Nova-c.png) | Uma vaga nova · celular | [abrir](html/Nova-c.html) |
| [Interesse-c](telas/Interesse-c.png) | Depois de “Tenho interesse”: a próxima abre · celular | [abrir](html/Interesse-c.html) |
| [Regras-Decidir](telas/Regras-Decidir.png) | Decidir: como funciona | [abrir](html/Regras-Decidir.html) |

### Candidaturas
| Imagem | O que mostra | HTML |
|---|---|---|
| [Curriculo](telas/Curriculo.png) | Currículo pronto · computador | [abrir](html/Curriculo.html) |
| [Candidaturas-c](telas/Candidaturas-c.png) | Candidaturas, lista · celular | [abrir](html/Candidaturas-c.html) |
| [Curriculo-c](telas/Curriculo-c.png) | Currículo com pontos que faltam · celular | [abrir](html/Curriculo-c.html) |
| [Pronto-c](telas/Pronto-c.png) | Pronto para enviar · celular | [abrir](html/Pronto-c.html) |
| [Enviada-c](telas/Enviada-c.png) | Marcar como enviada · celular | [abrir](html/Enviada-c.html) |
| [Aprovadas](telas/Aprovadas.png) | Aprovada, sem currículo · computador | [abrir](html/Aprovadas.html) |
| [Aprovadas-c](telas/Aprovadas-c.png) | Aprovada, sem currículo · celular | [abrir](html/Aprovadas-c.html) |
| [Regras-Candidaturas](telas/Regras-Candidaturas.png) | Candidaturas: como funciona | [abrir](html/Regras-Candidaturas.html) |

### Empresas
| Imagem | O que mostra | HTML |
|---|---|---|
| [Empresa](telas/Empresa.png) | Página da empresa · computador | [abrir](html/Empresa.html) |
| [Empresa-c](telas/Empresa-c.png) | Página da empresa · celular | [abrir](html/Empresa-c.html) |
| [Acompanhadas](telas/Acompanhadas.png) | Acompanhadas, com problema aberto · computador | [abrir](html/Acompanhadas.html) |
| [Acompanhadas-c](telas/Acompanhadas-c.png) | Acompanhadas, lista · celular | [abrir](html/Acompanhadas-c.html) |
| [Todas-c](telas/Todas-c.png) | Todas as empresas · celular | [abrir](html/Todas-c.html) |
| [Nova-empresa-c](telas/Nova-empresa-c.png) | Adicionar empresa · celular | [abrir](html/Nova-empresa-c.html) |
| [Sugeridas](telas/Sugeridas.png) | Sugeridas · computador | [abrir](html/Sugeridas.html) |
| [Sugeridas-c](telas/Sugeridas-c.png) | Sugeridas · celular | [abrir](html/Sugeridas-c.html) |
| [Sugerida-c](telas/Sugerida-c.png) | Uma empresa sugerida · celular | [abrir](html/Sugerida-c.html) |
| [Pagina-1-c](telas/Pagina-1-c.png) | Adicionar página: começo · celular | [abrir](html/Pagina-1-c.html) |
| [Pagina-2-c](telas/Pagina-2-c.png) | Adicionar página: testando · celular | [abrir](html/Pagina-2-c.html) |
| [Pagina-3](telas/Pagina-3.png) | Adicionar página: funcionou · computador | [abrir](html/Pagina-3.html) |
| [Pagina-3-c](telas/Pagina-3-c.png) | Adicionar página: funcionou · celular | [abrir](html/Pagina-3-c.html) |
| [Pagina-4-c](telas/Pagina-4-c.png) | Adicionar página: achou só uma parte · celular | [abrir](html/Pagina-4-c.html) |
| [Pagina-5-c](telas/Pagina-5-c.png) | Adicionar página: não deu para ler · celular | [abrir](html/Pagina-5-c.html) |
| [Pagina-6](telas/Pagina-6.png) | Fase 3: ajuste avançado · computador | [abrir](html/Pagina-6.html) |
| [Pagina-6-c](telas/Pagina-6-c.png) | Fase 3: ajuste avançado · celular | [abrir](html/Pagina-6-c.html) |
| [Regras-Empresas](telas/Regras-Empresas.png) | Empresas: como funciona | [abrir](html/Regras-Empresas.html) |

### Buscas
| Imagem | O que mostra | HTML |
|---|---|---|
| [Buscar](telas/Buscar.png) | Buscar agora · computador | [abrir](html/Buscar.html) |
| [Buscar-c](telas/Buscar-c.png) | Buscar agora · celular | [abrir](html/Buscar-c.html) |
| [Buscando-c](telas/Buscando-c.png) | Buscando agora · celular | [abrir](html/Buscando-c.html) |
| [Horario-c](telas/Horario-c.png) | Mudar o horário da busca · celular | [abrir](html/Horario-c.html) |
| [Buscas](telas/Buscas.png) | Buscas · computador | [abrir](html/Buscas.html) |
| [Buscas-c](telas/Buscas-c.png) | Buscas, lista · celular | [abrir](html/Buscas-c.html) |
| [Busca-c](telas/Busca-c.png) | Uma busca · celular | [abrir](html/Busca-c.html) |
| [Busca-Claude-c](telas/Busca-Claude-c.png) | Uma busca feita pelo Claude · celular | [abrir](html/Busca-Claude-c.html) |
| [Cortadas](telas/Cortadas.png) | Vagas de um corte · computador | [abrir](html/Cortadas.html) |
| [Cortadas-c](telas/Cortadas-c.png) | Vagas de um corte, uma trazida de volta · celular | [abrir](html/Cortadas-c.html) |
| [Conferir-c](telas/Conferir-c.png) | Conferir 10 cortes · celular | [abrir](html/Conferir-c.html) |
| [Sites-c](telas/Sites-c.png) | Sites de vagas (fase 3) · celular | [abrir](html/Sites-c.html) |
| [Regras-Buscas](telas/Regras-Buscas.png) | Buscas: como funciona | [abrir](html/Regras-Buscas.html) |

### Critérios e Mais
| Imagem | O que mostra | HTML |
|---|---|---|
| [Criterios](telas/Criterios.png) | Critérios · computador | [abrir](html/Criterios.html) |
| [Criterios-lista-c](telas/Criterios-lista-c.png) | Critérios, lista · celular | [abrir](html/Criterios-lista-c.html) |
| [Criterios-c](telas/Criterios-c.png) | O que eu quero ver · celular | [abrir](html/Criterios-c.html) |
| [Efeito-c](telas/Efeito-c.png) | Antes de salvar: o que vai mudar · celular | [abrir](html/Efeito-c.html) |
| [Mais](telas/Mais.png) | Mais · computador | [abrir](html/Mais.html) |
| [Mais-c](telas/Mais-c.png) | Mais · celular | [abrir](html/Mais-c.html) |
| [Regras-Criterios](telas/Regras-Criterios.png) | Critérios e Mais: como funciona | [abrir](html/Regras-Criterios.html) |

### Estados
| Imagem | O que mostra | HTML |
|---|---|---|
| [Estados](telas/Estados.png) | Vazio, carregando, erro e avisos | [abrir](html/Estados.html) |
