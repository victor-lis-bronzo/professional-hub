# Design: alertas por e-mail

Desenho de 2027-01-02, aprovado depois de duas rodadas de revisão de UI e de UX. Segue o [Balcão](../../design.md). **As telas estão construídas**; falta provar com e-mails reais (#276) e no Google (#290). Todos os nomes, números e endereços são inventados.

As vagas que chegam no Gmail do usuário entram em Novas. Um código no Google Apps Script, na conta dele, lê os e-mails; o Claude escreve a leitura de cada remetente, e o usuário confere antes de instalar.

![A lista e um alerta funcionando](telas/Main.png)

## Como usar

- `telas/` tem a imagem de cada tela e `html/`, a marcação estática. Os links entre telas funcionam ao abrir o HTML no navegador; os outros botões não fazem nada.
- **Comece por [regras/layout.md](regras/layout.md):** diz, tela por tela, o que vai em cada lugar, com qual classe e em qual medida, e traz o pouco CSS novo.
- [regras/alertas.md](regras/alertas.md) diz como funciona, com todos os textos de aviso. As palavras seguem [as da busca](../busca/regras/palavras.md).
- O nome que termina em `-c` é a tela no celular (390 px). As outras são de 1.440 px.
- **O código que aparece nas telas é só ilustração.** O de verdade está em [codigo-do-apps-script](../../../wiki/concepts/codigo-do-apps-script.md).
- **Quem manda:** a issue diz o que fazer; as regras de negócio, a especificação da tela em `wiki/ui-specs/` e o [contrato](../../../wiki/concepts/alertas-por-email.md) dizem como se comporta; o desenho diz a aparência. Se dois discordarem, pare e pergunte.
- **A ordem das peças** está no [plano](../../../wiki/synthesis/plano-dos-alertas-por-email.md).

## Onde o desenho não vale

- Em [Conferir](telas/Conferir.png), a primeira vaga diz "Inscrições até 31/01". O hub não recebe esse dado: mostre só empresa, lugar, modalidade e os campos do contrato.
- Na mesma tela, "Os outros são convites" vira "Os outros 3 não traziam vaga": o hub sabe que não havia vaga, não o que era o e-mail.

## Telas

### Lista e alerta
| Imagem | O que mostra | HTML |
|---|---|---|
| [Main](telas/Main.png) | Lista e um alerta funcionando · computador | [abrir](html/Main.html) |
| [Lista-c](telas/Lista-c.png) | Lista · celular | [abrir](html/Lista-c.html) |
| [Alerta-c](telas/Alerta-c.png) | Alerta funcionando · celular | [abrir](html/Alerta-c.html) |
| [Parou](telas/Parou.png) | Um alerta que parou · computador | [abrir](html/Parou.html) |
| [Parou-c](telas/Parou-c.png) | Alerta que parou · celular | [abrir](html/Parou-c.html) |
| [Situacoes](telas/Situacoes.png) | Todas as situações da lista · computador | [abrir](html/Situacoes.html) |
| [Situacoes-c](telas/Situacoes-c.png) | Todas as situações · celular | [abrir](html/Situacoes-c.html) |

### Conferir
| Imagem | O que mostra | HTML |
|---|---|---|
| [Conferir](telas/Conferir.png) | Conferir o que o Claude leu · computador | [abrir](html/Conferir.html) |
| [Conferir-c](telas/Conferir-c.png) | Conferir · celular | [abrir](html/Conferir-c.html) |

### Instalar
| Imagem | O que mostra | HTML |
|---|---|---|
| [Instalar](telas/Instalar.png) | Instalar a versão nova · computador | [abrir](html/Instalar.html) |
| [Instalar-c](telas/Instalar-c.png) | Instalar · celular | [abrir](html/Instalar-c.html) |
| [Primeira](telas/Primeira.png) | Primeira instalação, com a chave criada · computador | [abrir](html/Primeira.html) |
| [Primeira-c](telas/Primeira-c.png) | Primeira instalação · celular | [abrir](html/Primeira-c.html) |

### Chave e código parado
| Imagem | O que mostra | HTML |
|---|---|---|
| [Chave](telas/Chave.png) | Trocar a chave · computador | [abrir](html/Chave.html) |
| [Chave-c](telas/Chave-c.png) | Trocar a chave · celular | [abrir](html/Chave-c.html) |
| [Chave-vencida](telas/Chave-vencida.png) | A chave venceu · computador | [abrir](html/Chave-vencida.html) |
| [Chave-vencida-c](telas/Chave-vencida-c.png) | A chave venceu · celular | [abrir](html/Chave-vencida-c.html) |
| [Codigo-parou](telas/Codigo-parou.png) | O código parou de rodar · computador | [abrir](html/Codigo-parou.html) |
| [Codigo-parou-c](telas/Codigo-parou-c.png) | O código parou · celular | [abrir](html/Codigo-parou-c.html) |

### Começo e ajuda
| Imagem | O que mostra | HTML |
|---|---|---|
| [Mais](telas/Mais.png) | Entrada pelo Mais · computador | [abrir](html/Mais.html) |
| [Mais-c](telas/Mais-c.png) | Mais · celular | [abrir](html/Mais-c.html) |
| [Vazio](telas/Vazio.png) | Sem nenhum alerta · computador | [abrir](html/Vazio.html) |
| [Vazio-c](telas/Vazio-c.png) | Sem nenhum alerta · celular | [abrir](html/Vazio-c.html) |
| [Ajuda](telas/Ajuda.png) | Como funciona · computador | [abrir](html/Ajuda.html) |
| [Ajuda-c](telas/Ajuda-c.png) | Como funciona · celular | [abrir](html/Ajuda-c.html) |

### Nas outras telas
| Imagem | O que mostra | HTML |
|---|---|---|
| [Novas](telas/Novas.png) | O aviso em Novas · computador | [abrir](html/Novas.html) |
| [Novas-c](telas/Novas-c.png) | O aviso em Novas · celular | [abrir](html/Novas-c.html) |
| [Novas-parou](telas/Novas-parou.png) | O código parou, em Novas · computador | [abrir](html/Novas-parou.html) |
| [Novas-parou-c](telas/Novas-parou-c.png) | O código parou, em Novas · celular | [abrir](html/Novas-parou-c.html) |
| [Acesso](telas/Acesso.png) | A chave em Acesso do Claude · computador | [abrir](html/Acesso.html) |
| [Acesso-c](telas/Acesso-c.png) | Acesso do Claude · celular | [abrir](html/Acesso-c.html) |
| [Buscas-alertas](telas/Buscas-alertas.png) | O alerta em Buscas · computador | [abrir](html/Buscas-alertas.html) |
| [Buscas-alertas-c](telas/Buscas-alertas-c.png) | O alerta em Buscas · celular | [abrir](html/Buscas-alertas-c.html) |
