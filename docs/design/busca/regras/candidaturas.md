# Candidaturas: como funciona

A tela responde a uma pergunta: **o que falta para eu enviar?** O que foi aprovado e ainda não tem currículo também mora aqui.

## O número do topo

Conta só “Currículo pronto, falta enviar”. A frase embaixo diz o resto: “1 entrevista e 4 sem currículo”. Parte com zero não aparece.

## Grupos, nesta ordem

- **Currículo pronto, falta enviar:** A linha diz “Pronto para enviar” ou “Faltam 2 coisas”.
- **Aprovadas, sem currículo:** Vagas aprovadas sem candidatura. É a lista que o Claude recebe ao ouvir “Faz os currículos das aprovadas”, menos as que saíram do ar.
- **Entrevistas:** Com data, a mais próxima primeiro. Se há proposta, o grupo vira “Entrevistas e propostas”.
- **Enviadas e Encerradas:** Começam fechadas.

## Página do currículo, de cima para baixo

- **O que falta** vem primeiro, com um botão só: “Seguir sem os 2”. Depois dele, ou se nada falta, o topo vira a faixa “Pronto para enviar”, com os três passos.
- **O que mudou:** resumo, destaques e projetos, comparados com o currículo base daquele tipo de vaga. Sem mudança em uma parte, ela não aparece.
- **O que você tem:** cada exigência com o item do Perfil que prova. Sem prova, não entra nesta lista.
- **Leitura do PDF:** a nota de ATS que já existe. A conferência completa abre a revisão atual inteira.

## Aceitar o que falta

- “Seguir sem os 2” não envia nada. Um toque aceita todos os itens da lista à vista, sem outra pergunta, e tem Desfazer até marcar como enviada. Só o usuário aceita (BR-030).
- Se o currículo mudar depois, só um item novo volta a aparecer no topo.
- “Marcar como enviada” fica desligado até lá, com o motivo escrito ao lado.

## Enviar

- O hub não envia nada: a pessoa anexa o PDF no site da empresa.
- No Android, “Baixar PDF” salva o arquivo. O PDF não abre dentro da página.
- “Já enviei” muda a vaga para candidatada e guarda o currículo (`applications.go`).

## Situações do currículo e a frase para pedir ao Claude

- **Fazendo:** “O Claude está fazendo este currículo. Começou às 14h05”. Barra animada, sem porcentagem: o hub não sabe quanto falta.
- **Parou no meio:** Depois de 30 minutos sem novidade. Frase: “Faz os currículos das aprovadas”.
- **Não deu certo:** Fica em “Aprovadas, sem currículo”, com o motivo. Ex.: “O currículo passou de uma página”. Mesma frase.
- **Falta corrigir:** A linha diz “Falta corrigir 1 coisa”. No topo, o que corrigir e a frase: “Corrige o currículo da Oficina Lume”.
- **O anúncio saiu do ar:** Não entra no pedido ao Claude. Só oferece “Desistir desta vaga”.

## Desistir desta vaga

- Vai para Encerradas, com Desfazer no aviso e “Voltar para Candidaturas” dentro dela.

## Não faça

- Não escreva “lacuna”, “ATS”, “desatualizada” ou “pendente” na tela.
- Não mostre nota de leitura antes do que falta: ela não muda a decisão.

## Código que já existe

- `Applications.tsx`, `AtsReview.tsx`, migração 0015 (aceite por item).
- Falta criar: aceite de todos os itens, comparação com o currículo base, lista de aprovadas sem currículo, situação “fazendo”.
