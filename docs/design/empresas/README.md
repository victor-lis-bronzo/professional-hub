# Design: empresas, watchlist e coletor

Desenho aprovado pelo usuário em 2026-12-30, depois de revisão de UI/UX. Segue o [Balcão](../../design.md): mesmo CSS, mesmos ícones e componentes. **Todos os dados das telas são inventados.**

> **Substituído em parte.** Decidir, Coletadas, Empresas, Watchlist, Reavaliar, Cobertura, Mais e Estados têm desenho novo em [busca](../busca/README.md). Este continua mostrando o hub como está até as telas novas ficarem prontas.

`telas/` tem as capturas; `html/` tem o HTML estático de cada tela, para copiar a marcação e as classes. O desenho manda na aparência; as issues mandam no comportamento. Se os dois discordarem, pare e pergunte.

## Telas

| Tela | Computador | Celular |
|---|---|---|
| Decidir | [Main](telas/Main.png) | [fila](telas/DecidirCelularLista.png), [vaga](telas/DecidirCelularItem.png), [exceção na vaga](telas/ExcecaoCelular.png) |
| Empresas | [Empresas](telas/Empresas.png) | [lista](telas/EmpresasCelularLista.png), [empresa](telas/EmpresasCelularItem.png), [filtro aberto](telas/FiltroCelular.png) |
| Watchlist | [Watchlist](telas/Watchlist.png) | [lista](telas/WatchlistCelularLista.png), [fonte](telas/WatchlistCelularItem.png) |
| Reavaliar | [Reavaliar](telas/Reavaliar.png) | [lista](telas/ReavaliarCelularLista.png), [vaga](telas/ReavaliarCelularItem.png), [motivo](telas/LiberarCelular.png) |
| Coletadas | [Coletadas](telas/Coletadas.png) | [lista](telas/ColetadasCelularLista.png), [vaga](telas/ColetadasCelularItem.png) |
| Cobertura | [Cobertura](telas/Cobertura.png) | [Cobertura](telas/CoberturaCelular.png) |
| Mais | | [Mais](telas/MaisCelular.png) |
| Estados | [Estados](telas/Estados.png) | [Estados](telas/EstadosCelular.png) |
| Credenciais (em estudo) | [Credenciais](telas/Credenciais.png) | [Credenciais](telas/CredenciaisCelular.png) |

## Regras de interface

- **Menu:** computador tem Decidir, Candidaturas, **Empresas**, Critérios, Perfil, Mais. Até 760 px, Critérios sai do rodapé e entra em "Mais".
- **Visões:** `nav.views` (o mesmo de Critérios). Em Empresas: "Empresas | Watchlist | Reavaliar N". Em Decidir: "Para decidir N | Coletadas N".
- **Filtro:** ação `.ghost` "Mostrar: …" com o ícone de filtro, que abre o `.menu` já usado no hub. Nada de botões-pílula.
- **Caramelo nas linhas:** só o que falta saber, está abaixo do mínimo ou com problema.
- **Credenciais:** só um esboço. Não construir.
