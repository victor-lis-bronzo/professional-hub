## Base de conhecimento (RWS)
Este projeto é governado pela arquitetura **RWS (Raw Sources, Wiki & Schema)**.
- Antes de qualquer tarefa, leia sempre `schema/schema.md` e consulte `wiki/index.md`.
- Siga os comandos no formato `/<escopo>:<ação>` e consulte o router da skill (`/rws:summary`) para decidir ações.
- Toda alteração na wiki atualiza `wiki/index.md` e `wiki/log.md`.

## Repositório público: nada pode vazar
Tudo o que entra aqui é público e fica no histórico: código, testes, wiki, imagens, nomes de branch, commits, issues, PRs, comentários, releases e logs do Actions. Apagar depois não resolve.

- **Nunca publique:** senhas, tokens, chaves, conteúdo de `.env`; IDs de conta, instância, bucket ou user pool da AWS; e-mail, telefone ou endereço pessoal; currículo, vagas, candidaturas, salário ou entrevistas reais; nomes de empregadores, clientes ou empresas da busca de emprego; nada sob sigilo.
- **Exemplos, testes e capturas de tela** usam só dados inventados (`Maria Exemplo Silva`, `example.com`). Nunca capture o hub de produção.
- **`raw/` não existe neste repositório.** Não a recrie nem a envie; pedidos ditados ficam fora do git.
- **O arquivo privado do projeto** tem dados sensíveis no histórico. Nunca envie branches, commits ou tags dele para cá.
- **Antes de cada commit, push, issue, PR ou comentário,** leia o diff ou o texto inteiro procurando os itens acima. Commits usam o e-mail `noreply` do GitHub.
- **Na dúvida, não publique:** pare e pergunte ao usuário, sem repetir o dado em nenhum lugar público.
- **Se algo vazar,** avise o usuário na hora. Credencial exposta deve ser revogada, não só apagada.
